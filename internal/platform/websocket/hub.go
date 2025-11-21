package websocket

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

// Hub maintains the set of active clients and broadcasts messages
type Hub struct {
	// Client management
	clients   map[*Client]bool
	clientsMu sync.RWMutex

	// User tracking (userID -> clients)
	userClients map[uuid.UUID][]*Client
	userMu      sync.RWMutex

	// Room management
	rooms   map[string]map[*Client]bool
	roomsMu sync.RWMutex

	// Channels
	register   chan *Client
	unregister chan *Client
	broadcast  chan *Message

	// Dependencies
	store  WSStoreInterface
	redis  *redis.Client
	config *Config

	// Server ID for multi-instance support
	serverID string

	// Redis pub/sub
	pubsub *redis.PubSub
	ctx    context.Context
	cancel context.CancelFunc
}

// WSStoreInterface defines methods the Hub needs from the store
type WSStoreInterface interface {
	LogConnection(client *Client, action string) error
	SaveMessage(msg *Message, room *string) error
	GetRoomHistory(room string, limit int) (interface{}, error)
	GetPrivateHistory(userID1, userID2 uuid.UUID, limit int) (interface{}, error)
	GetMessageStats() (map[string]interface{}, error)
	GetConnectionStats() (map[string]interface{}, error)
}

// NewHub creates a new WebSocket hub
func NewHub(store WSStoreInterface, redisClient *redis.Client, config *Config) *Hub {
	ctx, cancel := context.WithCancel(context.Background())

	hub := &Hub{
		clients:     make(map[*Client]bool),
		userClients: make(map[uuid.UUID][]*Client),
		rooms:       make(map[string]map[*Client]bool),
		register:    make(chan *Client),
		unregister:  make(chan *Client),
		broadcast:   make(chan *Message, 256),
		store:       store,
		redis:       redisClient,
		config:      config,
		serverID:    uuid.New().String(),
		ctx:         ctx,
		cancel:      cancel,
	}

	// Initialize Redis pub/sub if enabled
	if config.EnableRedis && redisClient != nil {
		hub.initRedisPubSub()
	}

	return hub
}

// Run starts the hub
func (h *Hub) Run() {
	// Start Redis subscriber
	if h.pubsub != nil {
		go h.subscribeRedis()
	}

	// Start hub event loop
	for {
		select {
		case client := <-h.register:
			h.registerClient(client)

		case client := <-h.unregister:
			h.unregisterClient(client)

		case message := <-h.broadcast:
			h.broadcastMessage(message)
		}
	}
}

// Stop stops the hub
func (h *Hub) Stop() {
	h.cancel()
	if h.pubsub != nil {
		h.pubsub.Close()
	}
}

// Register registers a client (public method)
func (h *Hub) Register(client *Client) {
	h.register <- client
}

// GetStore returns the store interface
func (h *Hub) GetStore() WSStoreInterface {
	return h.store
}

// ClientCount returns number of active client connections
func (h *Hub) ClientCount() int {
	h.clientsMu.RLock()
	defer h.clientsMu.RUnlock()
	return len(h.clients)
}

// ============================================================================
// Client Management
// ============================================================================

// registerClient registers a new client
func (h *Hub) registerClient(client *Client) {
	h.clientsMu.Lock()
	h.clients[client] = true
	h.clientsMu.Unlock()

	// Track by user ID
	h.userMu.Lock()
	h.userClients[client.UserID] = append(h.userClients[client.UserID], client)
	h.userMu.Unlock()

	// Log connection
	h.store.LogConnection(client, "connect")

	// Notify others about new user
	h.notifyUserOnline(client)

	// Send welcome message
	welcomeMsg := &Message{
		ID:   uuid.New().String(),
		Type: MessageTypeConnect,
		Data: map[string]interface{}{
			"client_id": client.ID,
			"user_info": client.GetClientInfo(),
			"message":   "Connected successfully",
		},
		Timestamp: time.Now(),
	}
	client.SendMessage(welcomeMsg)

	log.Printf("Client connected: %s (user: %s)", client.ID, client.Username)
}

// unregisterClient unregisters a client
func (h *Hub) unregisterClient(client *Client) {
	h.clientsMu.Lock()
	if _, ok := h.clients[client]; ok {
		delete(h.clients, client)
		close(client.send)
	}
	h.clientsMu.Unlock()

	// Remove from user tracking
	h.userMu.Lock()
	userClients := h.userClients[client.UserID]
	for i, c := range userClients {
		if c == client {
			h.userClients[client.UserID] = append(userClients[:i], userClients[i+1:]...)
			break
		}
	}
	// Remove user entry if no more clients
	if len(h.userClients[client.UserID]) == 0 {
		delete(h.userClients, client.UserID)
	}
	h.userMu.Unlock()

	// Remove from all rooms
	rooms := client.GetRooms()
	for _, room := range rooms {
		h.LeaveRoom(client, room)
	}

	// Log disconnection
	h.store.LogConnection(client, "disconnect")

	// Notify others about user offline
	h.notifyUserOffline(client)

	log.Printf("Client disconnected: %s (user: %s)", client.ID, client.Username)
}

// GetClient returns a client by ID
func (h *Hub) GetClient(clientID string) *Client {
	h.clientsMu.RLock()
	defer h.clientsMu.RUnlock()

	for client := range h.clients {
		if client.ID == clientID {
			return client
		}
	}
	return nil
}

// GetClientsByUserID returns all clients for a user
func (h *Hub) GetClientsByUserID(userID uuid.UUID) []*Client {
	h.userMu.RLock()
	defer h.userMu.RUnlock()

	clients := h.userClients[userID]
	result := make([]*Client, len(clients))
	copy(result, clients)
	return result
}

// ============================================================================
// Room Management
// ============================================================================

// JoinRoom adds a client to a room
func (h *Hub) JoinRoom(client *Client, room string) {
	h.roomsMu.Lock()
	if h.rooms[room] == nil {
		h.rooms[room] = make(map[*Client]bool)
	}
	h.rooms[room][client] = true
	h.roomsMu.Unlock()

	client.AddRoom(room)

	// Notify room members
	joinMsg := &Message{
		ID:   uuid.New().String(),
		Type: MessageTypeJoinRoom,
		From: client.GetClientInfo(),
		Room: &room,
		Data: map[string]interface{}{
			"message": fmt.Sprintf("%s joined the room", client.Username),
		},
		Timestamp: time.Now(),
	}
	h.SendToRoom(room, joinMsg)

	log.Printf("🚪 Client %s joined room: %s", client.Username, room)
}

// LeaveRoom removes a client from a room
func (h *Hub) LeaveRoom(client *Client, room string) {
	h.roomsMu.Lock()
	if clients, ok := h.rooms[room]; ok {
		delete(clients, client)
		// Remove room if empty
		if len(clients) == 0 {
			delete(h.rooms, room)
		}
	}
	h.roomsMu.Unlock()

	client.RemoveRoom(room)

	// Notify room members
	leaveMsg := &Message{
		ID:   uuid.New().String(),
		Type: MessageTypeLeaveRoom,
		From: client.GetClientInfo(),
		Room: &room,
		Data: map[string]interface{}{
			"message": fmt.Sprintf("%s left the room", client.Username),
		},
		Timestamp: time.Now(),
	}
	h.SendToRoom(room, leaveMsg)

	log.Printf("🚪 Client %s left room: %s", client.Username, room)
}

// GetRoomList returns list of all rooms with info
func (h *Hub) GetRoomList() []RoomInfo {
	h.roomsMu.RLock()
	defer h.roomsMu.RUnlock()

	rooms := make([]RoomInfo, 0, len(h.rooms))
	for name, clients := range h.rooms {
		usernames := make([]string, 0, len(clients))
		for client := range clients {
			usernames = append(usernames, client.Username)
		}

		rooms = append(rooms, RoomInfo{
			Name:      name,
			UserCount: len(clients),
			Users:     usernames,
			CreatedAt: time.Now(), // TODO: track actual creation time
		})
	}

	return rooms
}

// ============================================================================
// Message Broadcasting
// ============================================================================

// Broadcast sends a message to all connected clients
func (h *Hub) Broadcast(msg *Message) {
	// Store message
	h.store.SaveMessage(msg, nil)

	// Publish to Redis for multi-instance support
	if h.config.EnableRedis && h.redis != nil {
		h.publishToRedis(msg, nil)
	}

	// Send to local clients
	h.broadcast <- msg
}

// broadcastMessage sends message to all local clients
func (h *Hub) broadcastMessage(msg *Message) {
	h.clientsMu.RLock()
	defer h.clientsMu.RUnlock()

	for client := range h.clients {
		client.SendMessage(msg)
	}

	log.Printf("📢 Broadcast: %s", msg.Content)
}

// SendToRoom sends a message to all clients in a room
func (h *Hub) SendToRoom(room string, msg *Message) {
	// Store message
	h.store.SaveMessage(msg, &room)

	// Publish to Redis
	if h.config.EnableRedis && h.redis != nil {
		h.publishToRedis(msg, &room)
	}

	// Send to local room clients
	h.roomsMu.RLock()
	clients := h.rooms[room]
	h.roomsMu.RUnlock()

	if clients != nil {
		for client := range clients {
			client.SendMessage(msg)
		}
		log.Printf("📢 Room [%s]: %s", room, msg.Content)
	}
}

// BroadcastToRoom is a helper that mirrors SendToRoom for readability
func (h *Hub) BroadcastToRoom(room string, msg *Message) {
	h.SendToRoom(room, msg)
}

// SendPrivate sends a private message to a specific user
func (h *Hub) SendPrivate(msg *Message) {
	if msg.To == nil {
		return
	}

	toUserID, err := uuid.Parse(*msg.To)
	if err != nil {
		return
	}

	// Store message
	h.store.SaveMessage(msg, nil)

	// Get recipient clients
	clients := h.GetClientsByUserID(toUserID)

	// Send to all recipient's connections
	for _, client := range clients {
		client.SendMessage(msg)
	}

	// Also send to sender's other connections
	if msg.From != nil {
		senderClients := h.GetClientsByUserID(msg.From.UserID)
		for _, client := range senderClients {
			client.SendMessage(msg)
		}
	}

	log.Printf("💌 Private message: %s -> %s", msg.From.Username, *msg.To)
}

// ============================================================================
// User Tracking
// ============================================================================

// GetOnlineUsers returns list of all online users
func (h *Hub) GetOnlineUsers() []OnlineUser {
	h.clientsMu.RLock()
	defer h.clientsMu.RUnlock()

	// Use map to deduplicate users (same user can have multiple connections)
	userMap := make(map[uuid.UUID]*Client)
	for client := range h.clients {
		if _, exists := userMap[client.UserID]; !exists {
			userMap[client.UserID] = client
		}
	}

	users := make([]OnlineUser, 0, len(userMap))
	for _, client := range userMap {
		users = append(users, OnlineUser{
			UserID:       client.UserID,
			Username:     client.Username,
			Email:        client.Email,
			IsGuest:      client.IsGuest,
			ConnectedAt:  client.ConnectedAt,
			LastActivity: client.LastActivity,
			Rooms:        client.GetRooms(),
		})
	}

	return users
}

// IsUserOnline checks if a user is online
func (h *Hub) IsUserOnline(userID uuid.UUID) bool {
	h.userMu.RLock()
	defer h.userMu.RUnlock()
	return len(h.userClients[userID]) > 0
}

// notifyUserOnline notifies all clients about a user coming online
func (h *Hub) notifyUserOnline(client *Client) {
	msg := &Message{
		ID:   uuid.New().String(),
		Type: MessageTypeUserOnline,
		From: client.GetClientInfo(),
		Data: map[string]interface{}{
			"user": client.GetClientInfo(),
		},
		Timestamp: time.Now(),
	}
	h.Broadcast(msg)
}

// notifyUserOffline notifies all clients about a user going offline
func (h *Hub) notifyUserOffline(client *Client) {
	// Only notify if user has no other connections
	if !h.IsUserOnline(client.UserID) {
		msg := &Message{
			ID:   uuid.New().String(),
			Type: MessageTypeUserOffline,
			From: client.GetClientInfo(),
			Data: map[string]interface{}{
				"user": client.GetClientInfo(),
			},
			Timestamp: time.Now(),
		}
		h.Broadcast(msg)
	}
}

// ============================================================================
// Redis Pub/Sub (Multi-Instance Support)
// ============================================================================

// initRedisPubSub initializes Redis pub/sub
func (h *Hub) initRedisPubSub() {
	h.pubsub = h.redis.Subscribe(h.ctx, h.config.RedisChannel)
	log.Printf("Redis pub/sub initialized on channel: %s", h.config.RedisChannel)
}

// publishToRedis publishes a message to Redis
func (h *Hub) publishToRedis(msg *Message, room *string) {
	if h.redis == nil {
		return
	}

	pubSubMsg := PubSubMessage{
		ServerID:  h.serverID,
		Type:      msg.Type,
		Message:   msg,
		Room:      room,
		Timestamp: time.Now(),
	}

	data, err := json.Marshal(pubSubMsg)
	if err != nil {
		log.Printf("Error marshaling pubsub message: %v", err)
		return
	}

	if err := h.redis.Publish(h.ctx, h.config.RedisChannel, data).Err(); err != nil {
		log.Printf("Error publishing to Redis: %v", err)
	}
}

// subscribeRedis listens to Redis pub/sub
func (h *Hub) subscribeRedis() {
	ch := h.pubsub.Channel()

	for {
		select {
		case msg := <-ch:
			var pubSubMsg PubSubMessage
			if err := json.Unmarshal([]byte(msg.Payload), &pubSubMsg); err != nil {
				log.Printf("Error unmarshaling pubsub message: %v", err)
				continue
			}

			// Ignore messages from same server
			if pubSubMsg.ServerID == h.serverID {
				continue
			}

			// Handle message from other server instance
			if pubSubMsg.Room != nil {
				// Room message
				h.roomsMu.RLock()
				clients := h.rooms[*pubSubMsg.Room]
				h.roomsMu.RUnlock()

				for client := range clients {
					client.SendMessage(pubSubMsg.Message)
				}
			} else {
				// Broadcast message
				h.clientsMu.RLock()
				for client := range h.clients {
					client.SendMessage(pubSubMsg.Message)
				}
				h.clientsMu.RUnlock()
			}

		case <-h.ctx.Done():
			return
		}
	}
}
