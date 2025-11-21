package fakews

import (
	"time"

	"my-monolith/internal/platform/auth"
	"my-monolith/internal/platform/websocket"
	"my-monolith/pkg/httperr"
	"my-monolith/pkg/jsonutil"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// WSHandler handles WebSocket HTTP endpoints
type WSHandler struct {
	hub *websocket.Hub
}

// NewWSHandler creates a new WebSocket handler
func NewWSHandler(hub *websocket.Hub) *WSHandler {
	return &WSHandler{
		hub: hub,
	}
}

// ============================================================================
// WebSocket Connection Endpoint
// ============================================================================

// HandleWebSocket upgrades HTTP connection to WebSocket
// @Summary      WebSocket connection
// @Description  Establish WebSocket connection (supports both authenticated and guest users)
// @Tags         websocket
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Security     GuestAuth
// @Success      101  {string}  string  "Switching Protocols"
// @Failure      401  {object}  httperr.ErrorResponse
// @Failure      500  {object}  httperr.ErrorResponse
// @Router       /api/v1/ws [get]
func (h *WSHandler) HandleWebSocket(c *gin.Context) {
	// Get user info from context (set by OptionalAuthWithGuest middleware)
	var clientInfo websocket.ClientInfo

	if auth.IsAuthenticated(c) {
		// Regular authenticated user
		user := auth.MustGetUser(c)
		clientInfo = websocket.ClientInfo{
			UserID:   user.ID,
			Username: user.FirstName + " " + user.LastName,
			Email:    user.Email,
			IsGuest:  false,
		}
	} else if auth.IsGuest(c) {
		// Guest user
		guestSession := auth.GetGuestSession(c)
		if guestSession == nil {
			httperr.Unauthorized(c, "Invalid guest session")
			return
		}
		clientInfo = websocket.ClientInfo{
			UserID:    guestSession.ID,
			Username:  "Guest",
			Email:     "",
			IsGuest:   true,
			SessionID: guestSession.SessionID,
		}
	} else {
		httperr.Unauthorized(c, "Authentication required")
		return
	}

	// Upgrade connection and register client
	if err := h.hub.HandleConnection(c.Writer, c.Request, clientInfo); err != nil {
		httperr.InternalServerError(c, "Failed to establish WebSocket connection")
		return
	}
}

// ============================================================================
// HTTP REST Endpoints (for querying WebSocket state)
// ============================================================================

// GetOnlineUsers returns list of online users
// @Summary      Get online users
// @Description  Get list of currently online users
// @Tags         websocket
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Success      200  {object}  jsonutil.SuccessResponse{data=OnlineUsersResponse}
// @Failure      401  {object}  httperr.ErrorResponse
// @Router       /api/v1/ws/online [get]
func (h *WSHandler) GetOnlineUsers(c *gin.Context) {
	users := h.hub.GetOnlineUsers()

	response := OnlineUsersResponse{
		Users: users,
		Count: len(users),
	}

	jsonutil.Success(c, response)
}

// GetRooms returns list of active rooms
// @Summary      Get rooms
// @Description  Get list of active chat rooms
// @Tags         websocket
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Success      200  {object}  jsonutil.SuccessResponse{data=RoomListResponse}
// @Failure      401  {object}  httperr.ErrorResponse
// @Router       /api/v1/ws/rooms [get]
func (h *WSHandler) GetRooms(c *gin.Context) {
	rooms := h.hub.GetRoomList()

	response := RoomListResponse{
		Rooms: rooms,
	}

	jsonutil.Success(c, response)
}

// GetRoomHistory returns message history for a room
// @Summary      Get room history
// @Description  Get message history for a specific room
// @Tags         websocket
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        room   path      string  true  "Room name"
// @Param        limit  query     int     false "Number of messages" default(50)
// @Success      200    {object}  jsonutil.SuccessResponse{data=HistoryResponse}
// @Failure      401    {object}  httperr.ErrorResponse
// @Failure      500    {object}  httperr.ErrorResponse
// @Router       /api/v1/ws/rooms/{room}/history [get]
func (h *WSHandler) GetRoomHistory(c *gin.Context) {
	room := c.Param("room")
	limit := jsonutil.GetQueryInt(c, "limit", 50)

	messages, err := h.hub.GetStore().GetRoomHistory(room, limit)
	if err != nil {
		httperr.InternalServerError(c, "Failed to get history")
		return
	}

	// Type assert the messages
	storedMessages, ok := messages.([]*StoredMessage)
	if !ok {
		httperr.InternalServerError(c, "Failed to parse message history")
		return
	}

	response := HistoryResponse{
		Messages: storedMessages,
		Count:    len(storedMessages),
	}

	jsonutil.Success(c, response)
}

// GetPrivateHistory returns private message history between two users
// @Summary      Get private message history
// @Description  Get private message history between current user and another user
// @Tags         websocket
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        user_id  path      string  true  "Other user ID (UUID)"
// @Param        limit    query     int     false "Number of messages" default(50)
// @Success      200      {object}  jsonutil.SuccessResponse{data=HistoryResponse}
// @Failure      400      {object}  httperr.ErrorResponse
// @Failure      401      {object}  httperr.ErrorResponse
// @Failure      500      {object}  httperr.ErrorResponse
// @Router       /api/v1/ws/private/{user_id}/history [get]
func (h *WSHandler) GetPrivateHistory(c *gin.Context) {
	// Get current user
	currentUser := auth.MustGetUser(c)

	// Get other user ID
	otherUserIDStr := c.Param("user_id")
	otherUserID, err := uuid.Parse(otherUserIDStr)
	if err != nil {
		httperr.BadRequest(c, "Invalid user ID")
		return
	}

	limit := jsonutil.GetQueryInt(c, "limit", 50)

	messages, err := h.hub.GetStore().GetPrivateHistory(currentUser.ID, otherUserID, limit)
	if err != nil {
		httperr.InternalServerError(c, "Failed to get history")
		return
	}

	// Type assert the messages
	storedMessages, ok := messages.([]*StoredMessage)
	if !ok {
		httperr.InternalServerError(c, "Failed to parse message history")
		return
	}

	response := HistoryResponse{
		Messages: storedMessages,
		Count:    len(storedMessages),
	}

	jsonutil.Success(c, response)
}

// GetStats returns WebSocket statistics
// @Summary      Get WebSocket statistics
// @Description  Get statistics about WebSocket connections and activity
// @Tags         websocket
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Success      200  {object}  jsonutil.SuccessResponse{data=map[string]interface{}}
// @Failure      401  {object}  httperr.ErrorResponse
// @Router       /api/v1/ws/stats [get]
func (h *WSHandler) GetStats(c *gin.Context) {
	stats := map[string]interface{}{
		"online_users":  len(h.hub.GetOnlineUsers()),
		"active_rooms":  len(h.hub.GetRoomList()),
		"total_clients": h.hub.ClientCount(),
	}

	jsonutil.Success(c, stats)
}

// ============================================================================
// Admin Endpoints (for broadcasting messages)
// ============================================================================

// BroadcastMessage broadcasts a message to all connected clients
// @Summary      Broadcast message
// @Description  Broadcast a message to all connected WebSocket clients (admin only)
// @Tags         websocket,admin
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        request  body      SendMessageRequest  true  "Message content"
// @Success      200      {object}  jsonutil.SuccessResponse
// @Failure      400      {object}  httperr.ErrorResponse
// @Failure      401      {object}  httperr.ErrorResponse
// @Failure      403      {object}  httperr.ErrorResponse
// @Router       /api/v1/ws/broadcast [post]
func (h *WSHandler) BroadcastMessage(c *gin.Context) {
	var req SendMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httperr.BadRequest(c, "Invalid request")
		return
	}

	// Get admin user info
	user := auth.MustGetUser(c)
	clientInfo := websocket.ClientInfo{
		UserID:   user.ID,
		Username: user.FirstName + " " + user.LastName,
		Email:    user.Email,
		IsGuest:  false,
	}

	// Create and broadcast message
	message := &websocket.Message{
		ID:        uuid.New().String(),
		Type:      req.Type,
		From:      &clientInfo,
		Content:   req.Content,
		Timestamp: time.Now(),
	}
	h.hub.Broadcast(message)

	jsonutil.SuccessWithMessage(c, "Message broadcasted successfully", nil)
}

// SendToRoom sends a message to a specific room
// @Summary      Send message to room
// @Description  Send a message to a specific room (admin only)
// @Tags         websocket,admin
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        room     path      string              true  "Room name"
// @Param        request  body      SendMessageRequest  true  "Message content"
// @Success      200      {object}  jsonutil.SuccessResponse
// @Failure      400      {object}  httperr.ErrorResponse
// @Failure      401      {object}  httperr.ErrorResponse
// @Failure      403      {object}  httperr.ErrorResponse
// @Router       /api/v1/ws/rooms/{room}/send [post]
func (h *WSHandler) SendToRoom(c *gin.Context) {
	room := c.Param("room")

	var req SendMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httperr.BadRequest(c, "Invalid request")
		return
	}

	// Get admin user info
	user := auth.MustGetUser(c)
	clientInfo := websocket.ClientInfo{
		UserID:   user.ID,
		Username: user.FirstName + " " + user.LastName,
		Email:    user.Email,
		IsGuest:  false,
	}

	// Create and send message to room
	message := &websocket.Message{
		ID:        uuid.New().String(),
		Type:      req.Type,
		From:      &clientInfo,
		Room:      &room,
		Content:   req.Content,
		Timestamp: time.Now(),
	}
	h.hub.BroadcastToRoom(room, message)

	jsonutil.SuccessWithMessage(c, "Message sent to room successfully", nil)
}
