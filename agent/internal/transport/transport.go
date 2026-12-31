package transport

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/gorilla/websocket"

	"github.com/kgretzky/evilginx2/agent/internal/command"
)

type Client struct {
	conn      *websocket.Conn
	serverURL string
	token     string
	serverID  string
	dialer    *websocket.Dialer
}

type message struct {
	Type string `json:"type"`
	Payload json.RawMessage `json:"payload,omitempty"`
}

type authPayload struct {
	Token   string `json:"token"`
	ServerID string `json:"server_id"`
}

type heartbeatPayload struct {
	ServerID string `json:"server_id"`
	Timestamp int64  `json:"timestamp"`
}

func NewClient(serverURL, token, serverID string) *Client {
	return &Client{
		serverURL: serverURL,
		token:     token,
		serverID:  serverID,
		dialer: &websocket.Dialer{
			HandshakeTimeout: 10 * time.Second,
		},
	}
}

func (c *Client) Connect() error {
	header := http.Header{}
	header.Set("Authorization", "Bearer "+c.token)
	header.Set("X-Server-ID", c.serverID)

	conn, resp, err := c.dialer.Dial(c.serverURL, header)
	if err != nil {
		if resp != nil {
			return fmt.Errorf("websocket dial failed: %d %s", resp.StatusCode, resp.Status)
		}
		return fmt.Errorf("websocket dial failed: %w", err)
	}

	c.conn = conn
	log.Printf("agent connected to %s (server: %s)", c.serverURL, c.serverID)
	return nil
}

func (c *Client) Close() error {
	if c.conn != nil {
		return c.conn.Close()
	}
	return nil
}

func (c *Client) SendJSON(v interface{}) error {
	if c.conn == nil {
		return fmt.Errorf("not connected")
	}
	return c.conn.WriteJSON(v)
}

func (c *Client) ReadJSON(v interface{}) error {
	if c.conn == nil {
		return fmt.Errorf("not connected")
	}
	return c.conn.ReadJSON(v)
}

func (c *Client) SendHeartbeat() error {
	payload := heartbeatPayload{
		ServerID:  c.serverID,
		Timestamp: time.Now().Unix(),
	}
	return c.SendJSON(message{
		Type:    "heartbeat",
		Payload: encodePayload(payload),
	})
}

// CommandHandler is called when a command is received from the backend
type CommandHandler func(cmd command.Command) command.Result

func (c *Client) Listen(handler CommandHandler) error {
	for {
		var msg message
		if err := c.ReadJSON(&msg); err != nil {
			return fmt.Errorf("read error: %w", err)
		}

		switch msg.Type {
		case "command":
			var cmd command.Command
			if err := json.Unmarshal(msg.Payload, &cmd); err != nil {
				log.Printf("error unmarshaling command: %v", err)
				continue
			}
			result := handler(cmd)
			c.SendJSON(message{
				Type: "command_result",
				Payload: encodePayload(result),
			})

		case "ping":
			c.SendJSON(message{Type: "pong"})

		case "disconnect":
			return nil

		default:
			log.Printf("unknown message type: %s", msg.Type)
		}
	}
}

func encodePayload(v interface{}) json.RawMessage {
	data, _ := json.Marshal(v)
	return json.RawMessage(data)
}
