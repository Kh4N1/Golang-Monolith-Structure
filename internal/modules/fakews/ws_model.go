package fakews

import (
	"time"

	ws "my-monolith/internal/platform/websocket"
)

// ============================================================================
// Client & Connection Models
// ============================================================================

type (
	ClientInfo    = ws.ClientInfo
	OnlineUser    = ws.OnlineUser
	Message       = ws.Message
	RoomInfo      = ws.RoomInfo
	StoredMessage = ws.StoredMessage
	ConnectionLog = ws.ConnectionLog
	PubSubMessage = ws.PubSubMessage
	Config        = ws.Config
)

// ============================================================================
// Message Models
// ============================================================================

type MessageType = ws.MessageType

const (
	MessageTypeConnect     = ws.MessageTypeConnect
	MessageTypeDisconnect  = ws.MessageTypeDisconnect
	MessageTypePing        = ws.MessageTypePing
	MessageTypePong        = ws.MessageTypePong
	MessageTypeJoinRoom    = ws.MessageTypeJoinRoom
	MessageTypeLeaveRoom   = ws.MessageTypeLeaveRoom
	MessageTypeRoomList    = ws.MessageTypeRoomList
	MessageTypeBroadcast   = ws.MessageTypeBroadcast
	MessageTypePrivate     = ws.MessageTypePrivate
	MessageTypeRoom        = ws.MessageTypeRoom
	MessageTypeUserOnline  = ws.MessageTypeUserOnline
	MessageTypeUserOffline = ws.MessageTypeUserOffline
	MessageTypeOnlineUsers = ws.MessageTypeOnlineUsers
	MessageTypeHistory     = ws.MessageTypeHistory
	MessageTypeError       = ws.MessageTypeError
)

// ============================================================================
// Request Models
// ============================================================================

// JoinRoomRequest represents a request to join a room
type JoinRoomRequest struct {
	Room string `json:"room" binding:"required"`
}

// LeaveRoomRequest represents a request to leave a room
type LeaveRoomRequest struct {
	Room string `json:"room" binding:"required"`
}

// SendMessageRequest represents a message send request
type SendMessageRequest struct {
	Type    MessageType `json:"type" binding:"required"`
	To      *string     `json:"to,omitempty"`   // For private messages
	Room    *string     `json:"room,omitempty"` // For room messages
	Content string      `json:"content" binding:"required"`
}

// GetHistoryRequest represents a history request
type GetHistoryRequest struct {
	Room  *string `json:"room,omitempty"`
	Limit int     `json:"limit"`
}

// ============================================================================
// Response Models
// ============================================================================

// ConnectResponse represents connection success response
type ConnectResponse struct {
	Success   bool        `json:"success"`
	ClientID  string      `json:"client_id"`
	UserInfo  *ClientInfo `json:"user_info"`
	Timestamp time.Time   `json:"timestamp"`
}

// RoomListResponse represents list of available rooms
type RoomListResponse struct {
	Rooms []RoomInfo `json:"rooms"`
}

// OnlineUsersResponse represents list of online users
type OnlineUsersResponse struct {
	Users []OnlineUser `json:"users"`
	Count int          `json:"count"`
}

// HistoryResponse represents message history
type HistoryResponse struct {
	Messages []*StoredMessage `json:"messages"`
	Count    int              `json:"count"`
}

// ErrorResponse represents an error response
type ErrorResponse struct {
	Error   string    `json:"error"`
	Message string    `json:"message"`
	Time    time.Time `json:"time"`
}

// ============================================================================
// Storage Models
// ============================================================================

// DefaultConfig returns default WebSocket configuration
func DefaultConfig() *Config {
	return ws.DefaultConfig()
}
