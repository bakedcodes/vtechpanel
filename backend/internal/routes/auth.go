package routes

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/kgretzky/evilginx2/backend/internal/auth"
	"github.com/kgretzky/evilginx2/backend/internal/btcpay"
	"github.com/kgretzky/evilginx2/backend/internal/db"
	"github.com/kgretzky/evilginx2/backend/internal/middleware"
	"golang.org/x/crypto/bcrypt"
)

type AuthHandler struct {
	store    *db.Store
	jwtMgr   *auth.Manager
	btcpay   *btcpay.Client
	btcpayHost string
}

type RegisterRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type TokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

type RegisterResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	InvoiceID    string `json:"invoice_id,omitempty"`
	InvoiceURL   string `json:"invoice_url,omitempty"`
}

type MeResponse struct {
	CustomerID         string    `json:"customer_id"`
	Email              string    `json:"email"`
	SubscriptionStatus string    `json:"subscription_status"`
}

func NewAuthHandler(store *db.Store, jwtMgr *auth.Manager, btcpayClient *btcpay.Client, btcpayHost string) *AuthHandler {
	return &AuthHandler{store: store, jwtMgr: jwtMgr, btcpay: btcpayClient, btcpayHost: btcpayHost}
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	if req.Email == "" || req.Password == "" {
		http.Error(w, "email and password required", http.StatusBadRequest)
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		http.Error(w, "error hashing password", http.StatusInternalServerError)
		return
	}

	customer, err := h.store.CreateCustomer(req.Email, string(hash))
	if err != nil {
		http.Error(w, "email already registered", http.StatusConflict)
		return
	}

	// Create pending subscription (1-month plan)
	now := time.Now()
	expiresAt := now.AddDate(0, 1, 0)
	sub, err := h.store.CreateSubscription(
		customer.CustomerID, "monthly", "pending_payment", 49.99, "USD",
		"", &now, &expiresAt,
	)
	if err != nil {
		http.Error(w, "error creating subscription", http.StatusInternalServerError)
		return
	}

	// Create BTCPay invoice
	var invoiceURL, invoiceID string
	if h.btcpay != nil && h.btcpay.APIKey != "" {
		inv, err := h.btcpay.CreateInvoice(btcpay.CreateInvoiceRequest{
			Amount:       49.99,
			Currency:     "USD",
			OrderId:      sub.SubscriptionID,
			Checkout: &btcpay.Checkout{
				SpeedPolicy:        "HighSpeed",
				ExpirationMinutes: 60,
			},
			Buyer: &btcpay.Buyer{
				Email: req.Email,
			},
			RedirectURL:   fmt.Sprintf("%s/dashboard?invoice=%s", h.btcpayHost, sub.SubscriptionID),
			NotificationURL: fmt.Sprintf("%s/api/billing/webhook/btcpay", h.btcpayHost),
		})
		if err != nil {
			// Log but don't fail registration - admin can create invoice manually
			invoiceURL = ""
			invoiceID = ""
		} else {
			invoiceURL = inv.InvoiceURL
			invoiceID = inv.ID
			// Update subscription with BTCPay invoice ID
			if err := h.store.UpdateSubscriptionBTCPayInvoiceID(sub.SubscriptionID, inv.ID); err != nil {
				http.Error(w, "error linking invoice", http.StatusInternalServerError)
				return
			}
		}
	}

	accessToken, err := h.jwtMgr.GenerateAccessToken(customer.CustomerID, customer.Email, h.expiryAccess())
	if err != nil {
		http.Error(w, "error generating token", http.StatusInternalServerError)
		return
	}
	refreshToken, err := h.jwtMgr.GenerateRefreshToken(customer.CustomerID, h.expiryRefresh())
	if err != nil {
		http.Error(w, "error generating token", http.StatusInternalServerError)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "vt_access_token",
		Value:    accessToken,
		Path:     "/",
		Domain:   ".virtualtech.dev",
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteNoneMode,
		MaxAge:   int(h.expiryAccess().Seconds()),
	})
	http.SetCookie(w, &http.Cookie{
		Name:     "vt_refresh_token",
		Value:    refreshToken,
		Path:     "/",
		Domain:   ".virtualtech.dev",
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteNoneMode,
		MaxAge:   int(h.expiryRefresh().Seconds()),
	})

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(RegisterResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		InvoiceID:    invoiceID,
		InvoiceURL:   invoiceURL,
	})
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	customer, err := h.store.GetCustomerByEmail(req.Email)
	if err != nil {
		http.Error(w, "invalid credentials", http.StatusUnauthorized)
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(customer.PasswordHash), []byte(req.Password)); err != nil {
		http.Error(w, "invalid credentials", http.StatusUnauthorized)
		return
	}

	accessToken, err := h.jwtMgr.GenerateAccessToken(customer.CustomerID, customer.Email, h.expiryAccess())
	if err != nil {
		http.Error(w, "error generating token", http.StatusInternalServerError)
		return
	}
	refreshToken, err := h.jwtMgr.GenerateRefreshToken(customer.CustomerID, h.expiryRefresh())
	if err != nil {
		http.Error(w, "error generating token", http.StatusInternalServerError)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "vt_access_token",
		Value:    accessToken,
		Path:     "/",
		Domain:   ".virtualtech.dev",
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteNoneMode,
		MaxAge:   int(h.expiryAccess().Seconds()),
	})
	http.SetCookie(w, &http.Cookie{
		Name:     "vt_refresh_token",
		Value:    refreshToken,
		Path:     "/",
		Domain:   ".virtualtech.dev",
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteNoneMode,
		MaxAge:   int(h.expiryRefresh().Seconds()),
	})

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(TokenResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	})
}

func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	customerID, ok := middleware.CustomerIDFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	customer, err := h.store.GetCustomerByID(customerID)
	if err != nil {
		http.Error(w, "customer not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(MeResponse{
		CustomerID:         customer.CustomerID,
		Email:              customer.Email,
		SubscriptionStatus: customer.SubscriptionStatus,
	})
}

func (h *AuthHandler) Refresh(w http.ResponseWriter, r *http.Request) {
	var req struct {
		RefreshToken string `json:"refresh_token"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	claims, err := h.jwtMgr.ValidateRefreshToken(req.RefreshToken)
	if err != nil {
		http.Error(w, "invalid or expired refresh token", http.StatusUnauthorized)
		return
	}

	accessToken, err := h.jwtMgr.GenerateAccessToken(claims.Subject, "", h.expiryAccess())
	if err != nil {
		http.Error(w, "error generating token", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(TokenResponse{
		AccessToken:  accessToken,
		RefreshToken: req.RefreshToken,
	})
}

var errEmailRequired = errors.New("email required")

func (h *AuthHandler) expiryAccess() time.Duration {
	return 15 * time.Minute
}

func (h *AuthHandler) expiryRefresh() time.Duration {
	return 7 * 24 * time.Hour
}
