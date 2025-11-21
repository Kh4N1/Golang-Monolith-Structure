package websocket

import (
	"encoding/json"
	"log"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
)

// Client represents a WebSocket client connection
type Client struct {
	// Connection
	ID   string
	conn *websocket.Conn
	hub  *Hub

	// User information
	UserID    uuid.UUID
	Username  string
	Email     string
	IsGuest   bool
	SessionID string

	// Channels
	send chan *Message

	// Rooms
	rooms map[string]bool
	mu    sync.RWMutex

	// Connection tracking
	ConnectedAt  time.Time
	LastActivity time.Time
	IPAddress    string
	UserAgent    string
}

// NewClient creates a new WebSocket client
func NewClient(hub *Hub, conn *websocket.Conn, userID uuid.UUID, username, email string, isGuest bool, sessionID string) *Client {
	return &Client{
		ID:           uuid.New().String(),
		conn:         conn,
		hub:          hub,
		UserID:       userID,
		Username:     username,
		Email:        email,
		IsGuest:      isGuest,
		SessionID:    sessionID,
		send:         make(chan *Message, 256),
		rooms:        make(map[string]bool),
		ConnectedAt:  time.Now(),
		LastActivity: time.Now(),
	}
}

// GetClientInfo returns client information
func (c *Client) GetClientInfo() *ClientInfo {
	return &ClientInfo{
		UserID:    c.UserID,
		Username:  c.Username,
		Email:     c.Email,
		IsGuest:   c.IsGuest,
		SessionID: c.SessionID,
	}
}

// GetRooms returns list of rooms client is in
func (c *Client) GetRooms() []string {
	c.mu.RLock()
	defer c.mu.RUnlock()

	rooms := make([]string, 0, len(c.rooms))
	for room := range c.rooms {
		rooms = append(rooms, room)
	}
	return rooms
}

// IsInRoom checks if client is in a room
func (c *Client) IsInRoom(room string) bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.rooms[room]
}

// AddRoom adds client to a room
func (c *Client) AddRoom(room string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.rooms[room] = true
}

// RemoveRoom removes client from a room
func (c *Client) RemoveRoom(room string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.rooms, room)
}

// UpdateActivity updates last activity timestamp
func (c *Client) UpdateActivity() {
	c.LastActivity = time.Now()
}

// ReadPump pumps messages from the WebSocket connection to the hub
func (c *Client) ReadPump() {
	defer func() {
		c.hub.unregister <- c
		c.conn.Close()
	}()

	c.conn.SetReadDeadline(time.Now().Add(c.hub.config.PongWait))
	c.conn.SetPongHandler(func(string) error {
		c.conn.SetReadDeadline(time.Now().Add(c.hub.config.PongWait))
		c.UpdateActivity()
		return nil
	})

	c.conn.SetReadLimit(c.hub.config.MaxMessageSize)

	for {
		_, messageData, err := c.conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("WebSocket error: %v", err)
			}
			break
		}

		c.UpdateActivity()

		// Parse incoming message
		var msg Message
		if err := json.Unmarshal(messageData, &msg); err != nil {
			log.Printf("Error parsing message: %v", err)
			c.SendError("Invalid message format", err.Error())
			continue
		}

		// Set message metadata
		msg.ID = uuid.New().String()
		msg.From = c.GetClientInfo()
		msg.Timestamp = time.Now()

		// Handle different message types
		c.handleMessage(&msg)
	}
}

// WritePump pumps messages from the hub to the WebSocket connection
func (c *Client) WritePump() {
	ticker := time.NewTicker(c.hub.config.PingPeriod)
	defer func() {
		ticker.Stop()
		c.conn.Close()
	}()

	for {
		select {
		case message, ok := <-c.send:
			c.conn.SetWriteDeadline(time.Now().Add(c.hub.config.WriteWait))
			if !ok {
				// Hub closed the channel
				c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			// Send message as JSON
			if err := c.conn.WriteJSON(message); err != nil {
				log.Printf("Error writing message: %v", err)
				return
			}

		case <-ticker.C:
			c.conn.SetWriteDeadline(time.Now().Add(c.hub.config.WriteWait))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

// handleMessage routes messages based on type
func (c *Client) handleMessage(msg *Message) {
	switch msg.Type {
	case MessageTypeJoinRoom:
		if msg.Room != nil {
			c.hub.JoinRoom(c, *msg.Room)
		}

	case MessageTypeLeaveRoom:
		if msg.Room != nil {
			c.hub.LeaveRoom(c, *msg.Room)
		}

	case MessageTypeBroadcast:
		c.hub.Broadcast(msg)

	case MessageTypePrivate:
		if msg.To != nil {
			c.hub.SendPrivate(msg)
		}

	case MessageTypeRoom:
		if msg.Room != nil {
			c.hub.SendToRoom(*msg.Room, msg)
		}

	case MessageTypeRoomList:
		c.SendRoomList()

	case MessageTypeOnlineUsers:
		c.SendOnlineUsers()

	case MessageTypeHistory:
		if msg.Room != nil {
			c.SendHistory(*msg.Room, c.hub.config.MessageHistoryLimit)
		}

	case MessageTypePing:
		c.SendPong()

	default:
		c.SendError("Unknown message type", string(msg.Type))
	}
}

// SendMessage sends a message to the client
func (c *Client) SendMessage(msg *Message) {
	select {
	case c.send <- msg:
	default:
		// Channel full, close connection
		close(c.send)
	}
}

// SendError sends an error message to the client
func (c *Client) SendError(title, message string) {
	errorMsg := &Message{
		ID:      uuid.New().String(),
		Type:    MessageTypeError,
		Content: title,
		Data: map[string]interface{}{
			"error":   title,
			"message": message,
		},
		Timestamp: time.Now(),
	}
	c.SendMessage(errorMsg)
}

// SendPong sends a pong response
func (c *Client) SendPong() {
	pongMsg := &Message{
		ID:        uuid.New().String(),
		Type:      MessageTypePong,
		Timestamp: time.Now(),
	}
	c.SendMessage(pongMsg)
}

// SendRoomList sends list of rooms to client
func (c *Client) SendRoomList() {
	rooms := c.hub.GetRoomList()
	roomsMsg := &Message{
		ID:   uuid.New().String(),
		Type: MessageTypeRoomList,
		Data: map[string]interface{}{
			"rooms": rooms,
		},
		Timestamp: time.Now(),
	}
	c.SendMessage(roomsMsg)
}

// SendOnlineUsers sends list of online users to client
func (c *Client) SendOnlineUsers() {
	users := c.hub.GetOnlineUsers()
	usersMsg := &Message{
		ID:   uuid.New().String(),
		Type: MessageTypeOnlineUsers,
		Data: map[string]interface{}{
			"users": users,
			"count": len(users),
		},
		Timestamp: time.Now(),
	}
	c.SendMessage(usersMsg)
}

// SendHistory sends message history to client
func (c *Client) SendHistory(room string, limit int) {
	messages, err := c.hub.store.GetRoomHistory(room, limit)
	if err != nil {
		c.SendError("Failed to get history", err.Error())
		return
	}

	storedMessages, ok := messages.([]*StoredMessage)
	if !ok {
		c.SendError("Failed to get history", "invalid message history format")
		return
	}

	historyMsg := &Message{
		ID:   uuid.New().String(),
		Type: MessageTypeHistory,
		Room: &room,
		Data: map[string]interface{}{
			"messages": storedMessages,
			"count":    len(storedMessages),
		},
		Timestamp: time.Now(),
	}
	c.SendMessage(historyMsg)
}

// Close closes the client connection
func (c *Client) Close() {
	close(c.send)
}
