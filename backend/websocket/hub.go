package websocket

import (
	"encoding/json"
	"sync"

	"real-time-communication-analytics-platform/models"

	"github.com/gofiber/websocket/v2"
	"github.com/google/uuid"
)

// Client represents a connected WebSocket client
type Client struct {
	ID   string
	Conn *websocket.Conn
	Send chan []byte
	Hub  *Hub
}

// Hub manages all WebSocket connections
type Hub struct {
	clients    map[*Client]bool
	broadcast  chan []byte
	register   chan *Client
	unregister chan *Client
	mutex      sync.RWMutex
}

// NewHub creates a new WebSocket hub
func NewHub() *Hub {
	return &Hub{
		clients:    make(map[*Client]bool),
		broadcast:  make(chan []byte),
		register:   make(chan *Client),
		unregister: make(chan *Client),
	}
}

// Run starts the WebSocket hub
func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			h.mutex.Lock()
			h.clients[client] = true
			h.mutex.Unlock()

		case client := <-h.unregister:
			h.mutex.Lock()
			if _, ok := h.clients[client]; ok {
				delete(h.clients, client)
				close(client.Send)
			}
			h.mutex.Unlock()

		case message := <-h.broadcast:
			h.mutex.RLock()
			for client := range h.clients {
				select {
				case client.Send <- message:
				default:
					close(client.Send)
					delete(h.clients, client)
				}
			}
			h.mutex.RUnlock()
		}
	}
}

// BroadcastAnalytics sends analytics data to all connected clients
func (h *Hub) BroadcastAnalytics(analytics models.AnalyticsData) error {
	data, err := json.Marshal(analytics)
	if err != nil {
		return err
	}
	h.broadcast <- data
	return nil
}

// BroadcastAlert sends an alert to all connected clients
func (h *Hub) BroadcastAlert(alert models.Alert) error {
	data, err := json.Marshal(alert)
	if err != nil {
		return err
	}
	h.broadcast <- data
	return nil
}

// GetClientCount returns the number of connected clients
func (h *Hub) GetClientCount() int {
	h.mutex.RLock()
	defer h.mutex.RUnlock()
	return len(h.clients)
}

// HandleWebSocketConnection handles a new WebSocket connection
func (h *Hub) HandleWebSocketConnection(conn *websocket.Conn, initialData interface{}) {
	client := &Client{
		ID:   uuid.New().String(),
		Conn: conn,
		Send: make(chan []byte, 256),
		Hub:  h,
	}

	h.register <- client

	// Send initial data if provided
	if initialData != nil {
		if data, err := json.Marshal(initialData); err == nil {
			client.Send <- data
		}
	}

	// Start goroutine to send messages to client
	go func() {
		defer func() {
			h.unregister <- client
			client.Conn.Close()
		}()

		for {
			select {
			case message, ok := <-client.Send:
				if !ok {
					return
				}
				if err := client.Conn.WriteMessage(websocket.TextMessage, message); err != nil {
					return
				}
			}
		}
	}()

	// Handle incoming messages (if any)
	for {
		_, _, err := client.Conn.ReadMessage()
		if err != nil {
			break
		}
	}
}
