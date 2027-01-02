package main

import (
	"log"
	"net/http"
	"time"

	"github.com/kgretzky/evilginx2/backend/internal/auth"
	"github.com/kgretzky/evilginx2/backend/internal/btcpay"
	"github.com/kgretzky/evilginx2/backend/internal/config"
	"github.com/kgretzky/evilginx2/backend/internal/db"
	"github.com/kgretzky/evilginx2/backend/internal/middleware"
	"github.com/kgretzky/evilginx2/backend/internal/routes"
	"github.com/kgretzky/evilginx2/backend/internal/server"
)

func main() {
	cfg := config.Load()

	store, err := db.NewStore(
		cfg.Database.Host, cfg.Database.Port,
		cfg.Database.User, cfg.Database.Password,
		cfg.Database.Name, cfg.Database.SSLMode,
	)
	if err != nil {
		log.Fatalf("database connection failed: %v", err)
	}
	defer store.Close()

	if err := store.Migrate(); err != nil {
		log.Fatalf("migration failed: %v", err)
	}

	jwtMgr := auth.NewManager(cfg.Auth.AccessTokenSecret, cfg.Auth.RefreshTokenSecret)

	// BTCPay client (optional)
	var btcpayClient *btcpay.Client
	if cfg.BTCPay.APIKey != "" && cfg.BTCPay.Host != "" {
		btcpayClient = btcpay.NewClient(cfg.BTCPay.Host, cfg.BTCPay.APIKey, "virtualtech")
	}

	agentManager := server.NewManager()

	// Rate limiters
	authLimiter := middleware.NewRateLimiter(10, time.Minute)      // 10 req/min per IP for auth
	webhookLimiter := middleware.NewRateLimiter(100, time.Minute)  // 100 req/min for webhooks
	apiLimiter := middleware.NewRateLimiter(60, time.Minute)       // 60 req/min for API

	authHandler := routes.NewAuthHandler(store, jwtMgr, btcpayClient, cfg.Server.Port)
	serverHandler := routes.NewServerHandler(store, agentManager)
	subHandler := routes.NewSubscriptionHandler(store, cfg.BTCPay.WebhookSecret)

	mux := http.NewServeMux()

	// Auth routes (public, rate limited)
	mux.Handle("POST /api/auth/register", middleware.RateLimit(authLimiter)(http.HandlerFunc(authHandler.Register)))
	mux.Handle("POST /api/auth/login", middleware.RateLimit(authLimiter)(http.HandlerFunc(authHandler.Login)))
	mux.Handle("POST /api/auth/refresh", middleware.RateLimit(authLimiter)(http.HandlerFunc(authHandler.Refresh)))

	// Protected routes (rate limited)
	mux.Handle("GET /api/auth/me", middleware.Auth(jwtMgr)(middleware.RateLimit(apiLimiter)(http.HandlerFunc(authHandler.Me))))
	mux.Handle("GET /api/servers", middleware.Auth(jwtMgr)(middleware.RateLimit(apiLimiter)(http.HandlerFunc(serverHandler.ListServers))))
	mux.Handle("GET /api/servers/{id}", middleware.Auth(jwtMgr)(middleware.RateLimit(apiLimiter)(http.HandlerFunc(serverHandler.GetServer))))
	mux.Handle("GET /api/billing/subscription", middleware.Auth(jwtMgr)(middleware.RateLimit(apiLimiter)(http.HandlerFunc(subHandler.GetSubscription))))

	// Command endpoint (rate limited stricter)
	mux.Handle("POST /api/servers/{id}/command", middleware.Auth(jwtMgr)(middleware.RateLimit(apiLimiter)(http.HandlerFunc(serverHandler.SendCommand))))

	// Agent data endpoints (real-time from evilginx2 via agent)
	mux.Handle("GET /api/servers/{id}/phishlets", middleware.Auth(jwtMgr)(middleware.RateLimit(apiLimiter)(http.HandlerFunc(serverHandler.GetServerPhishlets))))
	mux.Handle("GET /api/servers/{id}/lures", middleware.Auth(jwtMgr)(middleware.RateLimit(apiLimiter)(http.HandlerFunc(serverHandler.GetServerLures))))
	mux.Handle("GET /api/servers/{id}/sessions", middleware.Auth(jwtMgr)(middleware.RateLimit(apiLimiter)(http.HandlerFunc(serverHandler.GetServerSessions))))

	// Admin/internal server onboarding (operator only — manual server provisioning)
	mux.Handle("POST /api/internal/servers", middleware.RateLimit(authLimiter)(http.HandlerFunc(serverHandler.InsertServer)))
	mux.Handle("POST /api/internal/servers/assign", middleware.RateLimit(authLimiter)(http.HandlerFunc(serverHandler.AssignServer)))

	// Agent WebSocket connection (agent auth via token)
	mux.HandleFunc("GET /api/agent/connect", agentManager.HandleAgentConnect)

	// BTCPay webhook (public, rate limited)
	mux.Handle("POST /api/billing/webhook/btcpay", middleware.RateLimit(webhookLimiter)(http.HandlerFunc(subHandler.BTCPayWebhook)))

	httpServer := &http.Server{
		Addr:         ":" + cfg.Server.Port,
		Handler:      withCORS(middleware.SecurityHeaders(mux)),
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
	}

	log.Printf("virtualtech backend starting on :%s", cfg.Server.Port)
	if err := httpServer.ListenAndServe(); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}

func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin == "" {
			origin = "https://panel.virtualtech.dev"
		}

		w.Header().Set("Access-Control-Allow-Origin", origin)
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		w.Header().Set("Access-Control-Allow-Credentials", "true")
		w.Header().Set("Access-Control-Max-Age", "86400")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

var _ = time.Now
