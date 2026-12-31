package routes

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/kgretzky/evilginx2/backend/internal/btcpay"
	"github.com/kgretzky/evilginx2/backend/internal/db"
	"github.com/kgretzky/evilginx2/backend/internal/middleware"
)

type SubscriptionHandler struct {
	store        *db.Store
	btcpaySecret string
}

type CreateSubscriptionRequest struct {
	CustomerID string  `json:"customer_id"`
	Plan       string  `json:"plan"`
	Amount     float64 `json:"amount"`
	Currency   string  `json:"currency"`
}

type SubscriptionResponse struct {
	SubscriptionID string    `json:"subscription_id"`
	Status         string    `json:"status"`
	ExpiresAt      *time.Time `json:"expires_at"`
}

func NewSubscriptionHandler(store *db.Store, btcpaySecret string) *SubscriptionHandler {
	return &SubscriptionHandler{store: store, btcpaySecret: btcpaySecret}
}

func (h *SubscriptionHandler) GetSubscription(w http.ResponseWriter, r *http.Request) {
	customerID, ok := middleware.CustomerIDFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	sub, err := h.store.GetActiveSubscription(customerID)
	if err != nil {
		http.Error(w, "no active subscription", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(SubscriptionResponse{
		SubscriptionID: sub.SubscriptionID,
		Status:         sub.Status,
		ExpiresAt:      sub.ExpiresAt,
	})
}

func (h *SubscriptionHandler) CreateSubscription(w http.ResponseWriter, r *http.Request) {
	var req CreateSubscriptionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	if req.CustomerID == "" || req.Plan == "" {
		http.Error(w, "customer_id and plan required", http.StatusBadRequest)
		return
	}
	if req.Currency == "" {
		req.Currency = "USD"
	}

	now := time.Now()
	expiresAt := now.AddDate(0, 1, 0) // 1 month

	sub, err := h.store.CreateSubscription(
		req.CustomerID, req.Plan, "pending_payment", req.Amount, req.Currency, "",
		&now, &expiresAt,
	)
	if err != nil {
		http.Error(w, "error creating subscription", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(SubscriptionResponse{
		SubscriptionID: sub.SubscriptionID,
		Status:         sub.Status,
		ExpiresAt:      sub.ExpiresAt,
	})
}

func (h *SubscriptionHandler) ConfirmPayment(w http.ResponseWriter, r *http.Request) {
	customerID, ok := middleware.CustomerIDFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	expiresAt := time.Now().AddDate(0, 1, 0)
	if err := h.store.UpdateSubscriptionStatus(customerID, "active", &expiresAt); err != nil {
		http.Error(w, "error updating subscription", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"status": "active",
	})
}

// BTCPayWebhook handles incoming BTCPay payment notifications
func (h *SubscriptionHandler) BTCPayWebhook(w http.ResponseWriter, r *http.Request) {
	signature := r.Header.Get("X-Signature")
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "error reading body", http.StatusBadRequest)
		return
	}

	// Verify webhook signature if secret is configured
	if h.btcpaySecret != "" {
		if !btcpay.VerifyWebhookSignature(body, signature, h.btcpaySecret) {
			http.Error(w, "invalid signature", http.StatusUnauthorized)
			return
		}
	}

	inv, err := btcpay.ParseWebhookInvoice(body)
	if err != nil {
		http.Error(w, "invalid webhook payload", http.StatusBadRequest)
		return
	}

	// Only process settled/paid invoices
	if inv.Status != "Settled" && inv.Status != "Paid" {
		w.WriteHeader(http.StatusOK)
		return
	}

	if inv.OrderId == "" {
		http.Error(w, "missing order id", http.StatusBadRequest)
		return
	}

	// Find subscription by BTCPay invoice ID
	sub, err := h.store.GetSubscriptionByInvoiceID(inv.ID)
	if err != nil {
		// Try by order ID as fallback
		sub, err = h.store.GetSubscriptionByInvoiceID(inv.OrderId)
		if err != nil {
			http.Error(w, "subscription not found", http.StatusNotFound)
			return
		}
	}

	// Update subscription to active
	expiresAt := time.Now().AddDate(0, 1, 0)
	if err := h.store.UpdateSubscriptionStatus(sub.CustomerID, "active", &expiresAt); err != nil {
		http.Error(w, "error updating subscription", http.StatusInternalServerError)
		return
	}

	// Assign an available server to this customer
	available, err := h.store.GetAvailableServer()
	if err != nil {
		// No server available - customer will be assigned manually by admin
		_ = h.store.CreateAuditLog(&sub.CustomerID, "server_assignment_pending", "subscription", sub.SubscriptionID,
			fmt.Sprintf("btcpay invoice %s settled but no server available", inv.ID), "")
		w.WriteHeader(http.StatusOK)
		return
	}

	if err := h.store.AssignServer(sub.CustomerID, available.ServerID, "system"); err != nil {
		_ = h.store.CreateAuditLog(&sub.CustomerID, "server_assignment_failed", "subscription", sub.SubscriptionID,
			fmt.Sprintf("btcpay invoice %s paid but server assignment failed: %v", inv.ID, err), "")
		w.WriteHeader(http.StatusOK)
		return
	}

	_ = h.store.CreateAuditLog(&sub.CustomerID, "server_assigned", "subscription", sub.SubscriptionID,
		fmt.Sprintf("btcpay invoice %s settled, server %s assigned", inv.ID, available.ServerID), "")

	_ = h.store.CreateAuditLog(&sub.CustomerID, "payment_confirmed", "subscription", sub.SubscriptionID,
		fmt.Sprintf("btcpay invoice %s settled", inv.ID), "")

	w.WriteHeader(http.StatusOK)
}

var _ = fmt.Sprintf
