package api

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
)

const (
	writeWait    = 10 * time.Second
	pongWait     = 60 * time.Second
	pingPeriod   = (pongWait * 9) / 10
	maxMessageSize = 4096
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true // Allow all origins for localhost usage
	},
}

// WSClient represents a connected WebSocket client
type WSClient struct {
	id       string
	hub      *WebSocketHub
	conn     *websocket.Conn
	send     chan []byte
	writeMu  sync.Mutex // protects conn writes
	sessMu   sync.RWMutex
	sessions map[string]bool // subscribed session IDs (protected by sessMu)
}

// WebSocketHub maintains the set of active clients and broadcasts messages
type WebSocketHub struct {
	clients    map[*WSClient]bool
	register   chan *WSClient
	unregister chan *WSClient
	broadcast  chan []byte
	mu         sync.RWMutex
	done       chan struct{} // signals Run() to stop
}

// NewWebSocketHub creates a new WebSocketHub
func NewWebSocketHub() *WebSocketHub {
	return &WebSocketHub{
		clients:    make(map[*WSClient]bool),
		register:   make(chan *WSClient),
		unregister: make(chan *WSClient),
		broadcast:  make(chan []byte, 256),
		done:       make(chan struct{}),
	}
}

// Run starts the hub's main loop. Blocks until Shutdown() is called.
func (h *WebSocketHub) Run() {
	for {
		select {
		case <-h.done:
			// Drain remaining broadcast messages
			h.mu.RLock()
			for client := range h.clients {
				close(client.send)
			}
			h.mu.RUnlock()
			return

		case client := <-h.register:
			h.mu.Lock()
			h.clients[client] = true
			h.mu.Unlock()
			slog.Info("WebSocket client connected", "client_id", client.id, "total", len(h.clients))

		case client := <-h.unregister:
			h.mu.Lock()
			if _, ok := h.clients[client]; ok {
				delete(h.clients, client)
				close(client.send)
			}
			h.mu.Unlock()
			slog.Info("WebSocket client disconnected", "client_id", client.id, "total", len(h.clients))

		case message := <-h.broadcast:
			h.mu.RLock()
			for client := range h.clients {
				select {
				case client.send <- message:
				default:
					// Slow client, skip
				}
			}
			h.mu.RUnlock()
		}
	}
}

// Shutdown stops the hub goroutine
func (h *WebSocketHub) Shutdown() {
	select {
	case <-h.done:
		// Already closed
	default:
		close(h.done)
	}
}

// Broadcast sends a message to all connected clients (non-blocking)
func (h *WebSocketHub) Broadcast(event WSEvent) {
	data, err := json.Marshal(event)
	if err != nil {
		slog.Error("Failed to marshal WebSocket event", "error", err)
		return
	}
	select {
	case h.broadcast <- data:
	default:
		slog.Warn("Broadcast channel full, dropping event")
	}
}

// BroadcastToSession sends a message to clients subscribed to a specific session
func (h *WebSocketHub) BroadcastToSession(sessionID string, event WSEvent) {
	data, err := json.Marshal(event)
	if err != nil {
		slog.Error("Failed to marshal WebSocket event", "error", err)
		return
	}

	h.mu.RLock()
	defer h.mu.RUnlock()
	for client := range h.clients {
		client.sessMu.RLock()
		subscribed := client.sessions[sessionID] || len(client.sessions) == 0
		client.sessMu.RUnlock()
		if subscribed {
			select {
			case client.send <- data:
			default:
				// Slow client, skip
			}
		}
	}
}

// ClientCount returns the number of connected clients
func (h *WebSocketHub) ClientCount() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.clients)
}

// ServeWS handles WebSocket upgrade requests
func ServeWS(hub *WebSocketHub, w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		slog.Error("WebSocket upgrade failed", "error", err)
		return
	}

	client := &WSClient{
		id:       uuid.New().String(),
		hub:      hub,
		conn:     conn,
		send:     make(chan []byte, 256),
		sessions: make(map[string]bool),
	}

	hub.register <- client

	// Send welcome event
	welcome := WSEvent{
		Type:    "event",
		Channel: "system",
		Action:  "connected",
		Payload: map[string]any{
			"client_id": client.id,
		},
	}
	data, _ := json.Marshal(welcome)
	client.send <- data

	go client.writePump()
	go client.readPump()
}

// readPump pumps messages from the WebSocket connection to the hub
func (c *WSClient) readPump() {
	defer func() {
		c.hub.unregister <- c
		c.conn.Close()
	}()

	c.conn.SetReadLimit(maxMessageSize)
	c.conn.SetReadDeadline(time.Now().Add(pongWait))
	c.conn.SetPongHandler(func(string) error {
		c.conn.SetReadDeadline(time.Now().Add(pongWait))
		return nil
	})

	for {
		_, message, err := c.conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				slog.Error("WebSocket read error", "error", err)
			}
			break
		}

		// Parse client messages for session subscriptions
		var msg struct {
			Type      string `json:"type"`
			Channel   string `json:"channel"`
			SessionID string `json:"session_id,omitempty"`
		}
		if err := json.Unmarshal(message, &msg); err == nil {
			c.sessMu.Lock()
			if msg.Type == "subscribe" && msg.SessionID != "" {
				c.sessions[msg.SessionID] = true
			} else if msg.Type == "unsubscribe" && msg.SessionID != "" {
				delete(c.sessions, msg.SessionID)
			}
			c.sessMu.Unlock()
		}
	}
}

// writePump pumps messages from the hub to the WebSocket connection
func (c *WSClient) writePump() {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		c.conn.Close()
	}()

	for {
		select {
		case message, ok := <-c.send:
			c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			c.writeMu.Lock()
			err := c.conn.WriteMessage(websocket.TextMessage, message)
			c.writeMu.Unlock()
			if err != nil {
				return
			}

		case <-ticker.C:
			c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}
