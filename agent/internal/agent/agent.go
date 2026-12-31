package agent

import (
	"log"
	"time"

	"github.com/kgretzky/evilginx2/agent/internal/command"
	"github.com/kgretzky/evilginx2/agent/internal/config"
	"github.com/kgretzky/evilginx2/agent/internal/transport"
)

// Agent runs the server agent that bridges evilginx2 with the central backend
type Agent struct {
	cfg      *config.Config
	evilginx *command.Evilginx
	client   *transport.Client
}

func New(cfg *config.Config) *Agent {
	return &Agent{
		cfg:      cfg,
		evilginx: command.NewEvilginx(cfg.EvilginxBin, cfg.ConfigDir),
		client:   transport.NewClient(cfg.ServerURL, cfg.AgentToken, cfg.ServerID),
	}
}

func (a *Agent) Run() error {
	for {
		if err := a.client.Connect(); err != nil {
			log.Printf("connection failed: %v, retrying in %s", err, a.cfg.ReconnectInterval)
			time.Sleep(a.cfg.ReconnectInterval)
			continue
		}

		log.Printf("agent running for server %s", a.cfg.ServerID)

		err := a.client.Listen(func(cmd command.Command) command.Result {
			return command.ProcessCommand(cmd, a.evilginx)
		})

		log.Printf("connection lost: %v, reconnecting in %s", err, a.cfg.ReconnectInterval)
		a.client.Close()
		time.Sleep(a.cfg.ReconnectInterval)
	}
}

// StartHeartbeat sends periodic heartbeats to the backend
func (a *Agent) StartHeartbeat(stop chan struct{}) {
	ticker := time.NewTicker(a.cfg.HeartbeatInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			if err := a.client.SendHeartbeat(); err != nil {
				log.Printf("heartbeat failed: %v", err)
			}
		case <-stop:
			return
		}
	}
}
