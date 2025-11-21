package websocket

import (
	"time"

	"github.com/google/uuid"
)

// ============================================================================
// Client & Connection Models
// ============================================================================

// ClientInfo represents basic client information
type ClientInfo struct {
	UserID    uuid.UUID `json:"user_id"`
	Username  string    `json:"username"`
	Email     string    `json:"email"`
	IsGuest   bool      `json:"is_guest"`
	SessionID string    `json:"session_id,omitempty"`
}

// OnlineUser represents an online user for tracking
type OnlineUser struct {
	UserID       uuid.UUID `json:"user_id"`
	Username     string    `json:"username"`
	Email        string    `json:"email"`
	IsGuest      bool      `json:"is_guest"`
	ConnectedAt  time.Time `json:"connected_at"`
	LastActivity time.Time `json:"last_activity"`
	Rooms        []string  `json:"rooms"`
}

// ============================================================================
// Message Models
// ============================================================================

// MessageType defines the type of WebSocket message
type MessageType string

const (
	// Connection management
	MessageTypeConnect    MessageType = "connect"
	MessageTypeDisconnect MessageType = "disconnect"
	MessageTypePing       MessageType = "ping"
	MessageTypePong       MessageType = "pong"

	// Room management
	MessageTypeJoinRoom  MessageType = "join_room"
	MessageTypeLeaveRoom MessageType = "leave_room"
	MessageTypeRoomList  MessageType = "room_list"

	// Messaging
	MessageTypeBroadcast MessageType = "broadcast"
	MessageTypePrivate   MessageType = "private"
	MessageTypeRoom      MessageType = "room"

	// User tracking
	MessageTypeUserOnline  MessageType = "user_online"
	MessageTypeUserOffline MessageType = "user_offline"
	MessageTypeOnlineUsers MessageType = "online_users"

	// History
	MessageTypeHistory MessageType = "history"

	// Errors
	MessageTypeError MessageType = "error"
)

// Message represents a WebSocket message
type Message struct {
	ID        string                 `json:"id"`
	Type      MessageType            `json:"type"`
	From      *ClientInfo            `json:"from,omitempty"`
	To        *string                `json:"to,omitempty"` // UserID for private messages
	Room      *string                `json:"room,omitempty"`
	Content   string                 `json:"content"`
	Data      map[string]interface{} `json:"data,omitempty"`
	Timestamp time.Time              `json:"timestamp"`
}

// ============================================================================
// Room Models
// ============================================================================

// RoomInfo represents room information
type RoomInfo struct {
	Name      string    `json:"name"`
	UserCount int       `json:"user_count"`
	Users     []string  `json:"users,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

// ============================================================================
// Storage Models
// ============================================================================

// StoredMessage represents a message stored in database/cache
type StoredMessage struct {
	ID        uuid.UUID   `json:"id" gorm:"type:uuid;primary_key"`
	Type      MessageType `json:"type" gorm:"type:varchar(50)"`
	FromID    uuid.UUID   `json:"from_id" gorm:"type:uuid;index"`
	ToID      *uuid.UUID  `json:"to_id,omitempty" gorm:"type:uuid;index"`
	Room      *string     `json:"room,omitempty" gorm:"type:varchar(100);index"`
	Content   string      `json:"content" gorm:"type:text"`
	CreatedAt time.Time   `json:"created_at" gorm:"index"`
}

// TableName specifies the table name for StoredMessage
func (StoredMessage) TableName() string {
	return "ws_messages"
}

// ConnectionLog represents a connection log entry
type ConnectionLog struct {
	ID           uuid.UUID  `gorm:"type:uuid;primary_key"`
	UserID       uuid.UUID  `gorm:"type:uuid;index"`
	SessionID    string     `gorm:"type:varchar(100)"`
	Action       string     `gorm:"type:varchar(50)"` // connect, disconnect
	IPAddress    string     `gorm:"type:varchar(45)"`
	UserAgent    string     `gorm:"type:text"`
	DisconnectAt *time.Time `gorm:"column:disconnect_at"`
	CreatedAt    time.Time  `gorm:"index"`
}

// TableName specifies the table name for ConnectionLog
func (ConnectionLog) TableName() string {
	return "ws_connection_logs"
}

// ============================================================================
// Redis Pub/Sub Models
// ============================================================================

// PubSubMessage represents a message published to Redis
type PubSubMessage struct {
	ServerID  string      `json:"server_id"`
	Type      MessageType `json:"type"`
	Message   *Message    `json:"message"`
	Room      *string     `json:"room,omitempty"`
	UserID    *uuid.UUID  `json:"user_id,omitempty"`
	Timestamp time.Time   `json:"timestamp"`
}

// ============================================================================
// Configuration
// ============================================================================

// Config represents WebSocket configuration
type Config struct {
	// Connection settings
	ReadBufferSize  int
	WriteBufferSize int
	MaxMessageSize  int64
	PingPeriod      time.Duration
	PongWait        time.Duration
	WriteWait       time.Duration

	// History settings
	MessageHistoryLimit int
	MessageRetention    time.Duration

	// Redis settings
	EnableRedis  bool
	RedisChannel string
}

// DefaultConfig returns default WebSocket configuration
func DefaultConfig() *Config {
	return &Config{
		ReadBufferSize:      1024,
		WriteBufferSize:     1024,
		MaxMessageSize:      512 * 1024, // 512KB
		PingPeriod:          54 * time.Second,
		PongWait:            60 * time.Second,
		WriteWait:           10 * time.Second,
		MessageHistoryLimit: 100,
		MessageRetention:    7 * 24 * time.Hour, // 7 days
		EnableRedis:         true,
		RedisChannel:        "websocket:messages",
	}
}