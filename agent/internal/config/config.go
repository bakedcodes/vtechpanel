package config

import (
	"os"
	"time"
)

type Config struct {
	ServerURL   string
	AgentToken  string
	ServerID    string
	EvilginxBin string
	ConfigDir   string
	HeartbeatInterval time.Duration
	ReconnectInterval time.Duration
}

func Load() *Config {
	return &Config{
		ServerURL:         getEnv("AGENT_SERVER_URL", "wss://api.virtualtech-saas.com/agent/connect"),
		AgentToken:        getEnv("AGENT_TOKEN", ""),
		ServerID:          getEnv("AGENT_SERVER_ID", ""),
		EvilginxBin:       getEnv("EVILGINX_BIN", "evilginx"),
		ConfigDir:         getEnv("EVILGINX_CONFIG_DIR", "/etc/evilginx"),
		HeartbeatInterval: 30 * time.Second,
		ReconnectInterval: 5 * time.Second,
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
