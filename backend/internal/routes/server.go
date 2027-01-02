package routes

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/kgretzky/evilginx2/backend/internal/db"
	"github.com/kgretzky/evilginx2/backend/internal/middleware"
	"github.com/kgretzky/evilginx2/backend/internal/server"
	"github.com/google/uuid"
)

type ServerHandler struct {
	store        *db.Store
	agentManager *server.Manager
}

func NewServerHandler(store *db.Store, agentManager *server.Manager) *ServerHandler {
	return &ServerHandler{store: store, agentManager: agentManager}
}

type AssignServerRequest struct {
	CustomerID string `json:"customer_id"`
	ServerID   string `json:"server_id"`
}

type InsertServerRequest struct {
	ServerID    string `json:"server_id"`
	PublicIP    string `json:"public_ip"`
	Domain      string `json:"domain"`
	AgentToken  string `json:"agent_token"`
}

type SendCommandRequest struct {
	Type string `json:"type"`   // exec, read_file, write_file, get_status
	Args string `json:"args"`   // JSON-encoded arguments
}

type SendCommandResponse struct {
	CommandID string                 `json:"command_id"`
	Status    string                 `json:"status"` // sent, queued, failed
	Result    map[string]interface{} `json:"result,omitempty"`
}

func (h *ServerHandler) ListServers(w http.ResponseWriter, r *http.Request) {
	customerID, ok := middleware.CustomerIDFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	servers, err := h.store.ListServersByCustomer(customerID)
	if err != nil {
		http.Error(w, "error fetching servers", http.StatusInternalServerError)
		return
	}
	if servers == nil {
		servers = []*db.Server{}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(servers)
}

func (h *ServerHandler) GetServer(w http.ResponseWriter, r *http.Request) {
	serverID := r.PathValue("id")
	if serverID == "" {
		http.Error(w, "server id required", http.StatusBadRequest)
		return
	}

	customerID, ok := middleware.CustomerIDFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	if !h.store.VerifyServerOwnership(serverID, customerID) {
		http.Error(w, "server not found or access denied", http.StatusNotFound)
		return
	}

	srv, err := h.store.GetServerByID(serverID)
	if err != nil {
		http.Error(w, "server not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(srv)
}

// SendCommand sends a command to the customer's assigned server agent and waits for the result
func (h *ServerHandler) SendCommand(w http.ResponseWriter, r *http.Request) {
	serverID := r.PathValue("id")
	if serverID == "" {
		http.Error(w, "server id required", http.StatusBadRequest)
		return
	}

	customerID, ok := middleware.CustomerIDFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	if !h.store.VerifyServerOwnership(serverID, customerID) {
		http.Error(w, "server not found or access denied", http.StatusNotFound)
		return
	}

	var req SendCommandRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	commandID := uuid.New().String()

	cmd := map[string]interface{}{
		"id":       commandID,
		"type":     req.Type,
		"args":     req.Args,
	}

	data, err := json.Marshal(cmd)
	if err != nil {
		http.Error(w, "error encoding command", http.StatusInternalServerError)
		return
	}

	_, found := h.agentManager.Get(serverID)
	if !found {
		// Agent not connected - command cannot be delivered
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(SendCommandResponse{
			CommandID: commandID,
			Status:    "failed",
		})
		return
	}

	// Send command and wait for result (up to 30 seconds)
	result, err := h.agentManager.SendCommandWithResult(serverID, data, 30*time.Second)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(SendCommandResponse{
			CommandID: commandID,
			Status:    "failed",
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(SendCommandResponse{
		CommandID: commandID,
		Status:    "sent",
		Result:    result,
	})
}

// GetServerPhishlets fetches phishlets from the customer's server agent
func (h *ServerHandler) GetServerPhishlets(w http.ResponseWriter, r *http.Request) {
	serverID := r.PathValue("id")
	if serverID == "" {
		http.Error(w, "server id required", http.StatusBadRequest)
		return
	}

	customerID, ok := middleware.CustomerIDFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	if !h.store.VerifyServerOwnership(serverID, customerID) {
		http.Error(w, "server not found or access denied", http.StatusNotFound)
		return
	}

	// Send get_status command to agent to retrieve phishlets
	cmd := map[string]interface{}{
		"id":  uuid.New().String(),
		"type": "get_status",
		"args": "{}",
	}
	data, err := json.Marshal(cmd)
	if err != nil {
		http.Error(w, "error encoding command", http.StatusInternalServerError)
		return
	}

	result, err := h.agentManager.SendCommandWithResult(serverID, data, 30*time.Second)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"error":   err.Error(),
			"phishlets": []interface{}{},
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

// GetServerLures fetches lures from the customer's server agent
func (h *ServerHandler) GetServerLures(w http.ResponseWriter, r *http.Request) {
	serverID := r.PathValue("id")
	if serverID == "" {
		http.Error(w, "server id required", http.StatusBadRequest)
		return
	}

	customerID, ok := middleware.CustomerIDFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	if !h.store.VerifyServerOwnership(serverID, customerID) {
		http.Error(w, "server not found or access denied", http.StatusNotFound)
		return
	}

	// Send exec lures list command to agent
	args, _ := json.Marshal(map[string]interface{}{
		"command": "lures",
		"args":    []string{"list"},
	})
	cmd := map[string]interface{}{
		"id":  uuid.New().String(),
		"type": "exec",
		"args": string(args),
	}
	data, err := json.Marshal(cmd)
	if err != nil {
		http.Error(w, "error encoding command", http.StatusInternalServerError)
		return
	}

	result, err := h.agentManager.SendCommandWithResult(serverID, data, 30*time.Second)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"error":  err.Error(),
			"lures":  []interface{}{},
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

// GetServerSessions fetches captured sessions from the customer's server agent
func (h *ServerHandler) GetServerSessions(w http.ResponseWriter, r *http.Request) {
	serverID := r.PathValue("id")
	if serverID == "" {
		http.Error(w, "server id required", http.StatusBadRequest)
		return
	}

	customerID, ok := middleware.CustomerIDFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	if !h.store.VerifyServerOwnership(serverID, customerID) {
		http.Error(w, "server not found or access denied", http.StatusNotFound)
		return
	}

	// Send exec sessions list command to agent
	args, _ := json.Marshal(map[string]interface{}{
		"command": "sessions",
		"args":    []string{"list"},
	})
	cmd := map[string]interface{}{
		"id":  uuid.New().String(),
		"type": "exec",
		"args": string(args),
	}
	data, err := json.Marshal(cmd)
	if err != nil {
		http.Error(w, "error encoding command", http.StatusInternalServerError)
		return
	}

	result, err := h.agentManager.SendCommandWithResult(serverID, data, 30*time.Second)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"error":    err.Error(),
			"sessions": []interface{}{},
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

func (h *ServerHandler) InsertServer(w http.ResponseWriter, r *http.Request) {
	var req InsertServerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	if req.ServerID == "" || req.PublicIP == "" || req.Domain == "" || req.AgentToken == "" {
		http.Error(w, "server_id, public_ip, domain, agent_token required", http.StatusBadRequest)
		return
	}

	if _, err := uuid.Parse(req.ServerID); err != nil {
		req.ServerID = uuid.New().String()
	}

	if err := h.store.InsertServer(req.ServerID, req.PublicIP, req.Domain, req.AgentToken); err != nil {
		http.Error(w, "error inserting server", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"server_id": req.ServerID,
		"status":    "provisioning",
	})
}

func (h *ServerHandler) AssignServer(w http.ResponseWriter, r *http.Request) {
	var req AssignServerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if err := h.store.AssignServer(req.CustomerID, req.ServerID, "system"); err != nil {
		http.Error(w, "error assigning server", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"status": "assigned",
	})
}

var _ = fmt.Sprintf
