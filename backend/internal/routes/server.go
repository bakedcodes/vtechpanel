package routes

import (
	"encoding/json"
	"fmt"
	"net/http"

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
	CommandID string `json:"command_id"`
	Status    string `json:"status"` // sent, queued, failed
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

// SendCommand sends a command to the customer's assigned server agent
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

	ac, found := h.agentManager.Get(serverID)
	if !found {
		// Agent not connected - command will be delivered when agent reconnects
		// For now, return queued status
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(SendCommandResponse{
			CommandID: commandID,
			Status:    "queued",
		})
		return
	}

	select {
	case ac.Send <- data:
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(SendCommandResponse{
			CommandID: commandID,
			Status:    "sent",
		})
	default:
		http.Error(w, "agent connection busy", http.StatusServiceUnavailable)
	}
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
