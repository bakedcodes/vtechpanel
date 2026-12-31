package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/kgretzky/evilginx2/agent/internal/agent"
	"github.com/kgretzky/evilginx2/agent/internal/config"
)

func main() {
	cfg := config.Load()

	if cfg.AgentToken == "" {
		log.Fatal("AGENT_TOKEN is required")
	}
	if cfg.ServerID == "" {
		log.Fatal("AGENT_SERVER_ID is required")
	}

	a := agent.New(cfg)

	// Start heartbeat in background
	stop := make(chan struct{})
	go a.StartHeartbeat(stop)

	// Handle shutdown signals
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-sigCh
		log.Println("shutting down...")
		close(stop)
		os.Exit(0)
	}()

	log.Printf("virtualtech agent starting for server %s", cfg.ServerID)
	if err := a.Run(); err != nil {
		log.Fatalf("agent failed: %v", err)
	}
}
