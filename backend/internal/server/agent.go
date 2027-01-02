package server

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

// AgentConn represents an active agent WebSocket connection
type AgentConn struct {
	ServerID string
	Conn     *websocket.Conn
	Send     chan []byte
}

// commandResult holds the result of a command sent to an agent
type commandResult struct {
	Result map[string]interface{}
	Err    error
}

// Manager tracks active agent connections and pending commands
type Manager struct {
	conns           map[string]*AgentConn
	mu              sync.RWMutex
	pendingCommands map[string]chan commandResult
	pendingMu       sync.Mutex
}

// ErrCommandTimeout is returned when a command result is not received in time
var ErrCommandTimeout = &commandTimeoutError{}

type commandTimeoutError struct{}

func (e *commandTimeoutError) Error() string {
	return "command timeout: agent did not respond"
}

func NewManager() *Manager {
	return &Manager{
		conns:           make(map[string]*AgentConn),
		pendingCommands: make(map[string]chan commandResult),
	}
}

func (m *Manager) Add(serverID string, conn *websocket.Conn) *AgentConn {
	ac := &AgentConn{
		ServerID: serverID,
		Conn:     conn,
		Send:     make(chan []byte, 256),
	}

	m.mu.Lock()
	m.conns[serverID] = ac
	m.mu.Unlock()

	go ac.writePump()

	return ac
}

func (m *Manager) Remove(serverID string) {
	m.mu.Lock()
	if ac, ok := m.conns[serverID]; ok {
		close(ac.Send)
		conn := ac.Conn
		delete(m.conns, serverID)
		_ = conn.Close()
	}
	m.mu.Unlock()

	// Cancel any pending commands by closing their channels
	m.pendingMu.Lock()
	for _, ch := range m.pendingCommands {
		close(ch)
	}
	m.pendingCommands = make(map[string]chan commandResult)
	m.pendingMu.Unlock()
}

func (m *Manager) Get(serverID string) (*AgentConn, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	ac, ok := m.conns[serverID]
	return ac, ok
}

func (m *Manager) List() []string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	ids := make([]string, 0, len(m.conns))
	for id := range m.conns {
		ids = append(ids, id)
	}
	return ids
}

// RegisterPending registers a command ID and returns a channel to receive its result
func (m *Manager) RegisterPending(commandID string) chan commandResult {
	m.pendingMu.Lock()
	defer m.pendingMu.Unlock()
	ch := make(chan commandResult, 1)
	m.pendingCommands[commandID] = ch
	return ch
}

// ResolvePending resolves a pending command with its result
func (m *Manager) ResolvePending(commandID string, result map[string]interface{}, err error) {
	m.pendingMu.Lock()
	ch, ok := m.pendingCommands[commandID]
	if ok {
		delete(m.pendingCommands, commandID)
	}
	m.pendingMu.Unlock()

	if ok {
		select {
		case ch <- commandResult{Result: result, Err: err}:
		default:
		}
	}
}

// WaitForResult waits for a command result with timeout
func (m *Manager) WaitForResult(ch chan commandResult, timeout time.Duration) (map[string]interface{}, error) {
	select {
	case cr := <-ch:
		return cr.Result, cr.Err
	case <-time.After(timeout):
		return nil, ErrCommandTimeout
	}
}

func (ac *AgentConn) writePump() {
	defer func() {
		ac.Conn.Close()
	}()

	for msg := range ac.Send {
		if err := ac.Conn.WriteMessage(websocket.BinaryMessage, msg); err != nil {
			return
		}
	}
}

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true // allow all origins for agent connections
	},
}

// HandleAgentConnect handles agent WebSocket connections
func (m *Manager) HandleAgentConnect(w http.ResponseWriter, r *http.Request) {
	serverID := r.Header.Get("X-Server-ID")
	if serverID == "" {
		http.Error(w, "missing X-Server-ID header", http.StatusBadRequest)
		return
	}

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("websocket upgrade failed: %v", err)
		return
	}

	m.Add(serverID, conn)
	defer m.Remove(serverID)

	// Read loop - handle heartbeats, pongs, and command results from agent
	for {
		_, msg, err := conn.ReadMessage()
		if err != nil {
			return
		}

		// Try to parse as a generic message first
		var raw struct {
			Type     string          `json:"type"`
			Payload  json.RawMessage `json:"payload,omitempty"`
		}
		if err := json.Unmarshal(msg, &raw); err != nil {
			log.Printf("error parsing agent message: %v", err)
			continue
		}

		switch raw.Type {
		case "heartbeat":
			log.Printf("heartbeat from server %s", serverID)

		case "pong":
			log.Printf("pong from server %s", serverID)

		case "command_result":
			var result struct {
				CommandID string `json:"command_id"`
				Success   bool   `json:"success"`
				Output    string `json:"output"`
				Error     string `json:"error,omitempty"`
			}
			if err := json.Unmarshal(raw.Payload, &result); err != nil {
				log.Printf("error parsing command_result: %v", err)
				continue
			}

			// Parse output as JSON if possible
			var outputMap map[string]interface{}
			if result.Output != "" {
				if err := json.Unmarshal([]byte(result.Output), &outputMap); err != nil {
					// Output is not JSON, store as string
					outputMap = map[string]interface{}{
						"output": result.Output,
					}
				}
			}

			if result.Error != "" {
				outputMap["error"] = result.Error
			}
			outputMap["success"] = result.Success

			m.ResolvePending(result.CommandID, outputMap, nil)
			log.Printf("command_result for %s from server %s: success=%v", result.CommandID, serverID, result.Success)

		default:
			log.Printf("unknown message type from agent: %s", raw.Type)
		}
	}
}

// SendCommandWithResult sends a command to an agent and waits for the result
func (m *Manager) SendCommandWithResult(serverID string, data []byte, timeout time.Duration) (map[string]interface{}, error) {
	ac, found := m.Get(serverID)
	if !found {
		return nil, ErrCommandTimeout
	}

	// Parse command ID from the data
	var cmd struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(data, &cmd); err != nil {
		return nil, err
	}

	// Register pending command
	ch := m.RegisterPending(cmd.ID)

	// Send command
	select {
	case ac.Send <- data:
	default:
		m.pendingMu.Lock()
		delete(m.pendingCommands, cmd.ID)
		m.pendingMu.Unlock()
		return nil, ErrCommandTimeout
	}

	// Wait for result
	return m.WaitForResult(ch, timeout)
}
