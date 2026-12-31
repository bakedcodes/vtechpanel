package server

import (
	"log"
	"net/http"
	"sync"

	"github.com/gorilla/websocket"
)

// AgentConn represents an active agent WebSocket connection
type AgentConn struct {
	ServerID string
	Conn     *websocket.Conn
	Send     chan []byte
}

// Manager tracks active agent connections
type Manager struct {
	conns map[string]*AgentConn
	mu    sync.RWMutex
}

func NewManager() *Manager {
	return &Manager{
		conns: make(map[string]*AgentConn),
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

	_ = m.Add(serverID, conn)
	defer m.Remove(serverID)

	// Read loop - handle heartbeats and pongs from agent
	for {
		_, msg, err := conn.ReadMessage()
		if err != nil {
			return
		}
		_ = msg
		// Agent heartbeats are handled here - could update DB last_heartbeat
	}
}
