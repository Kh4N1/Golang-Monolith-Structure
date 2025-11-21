package fakews

import (
	"my-monolith/internal/platform/auth"
	"my-monolith/internal/platform/websocket"

	"github.com/gin-gonic/gin"
)

// RegisterRoutes registers WebSocket routes
func RegisterRoutes(router *gin.RouterGroup, authMW *auth.AuthMiddleware, guestManager *auth.GuestManager, hub *websocket.Hub) {
	handler := NewWSHandler(hub)

	// WebSocket connection endpoint (supports both auth and guest)
	router.GET("/ws", authMW.OptionalAuthWithGuest(guestManager), handler.HandleWebSocket)

	// HTTP REST endpoints (require authentication)
	authenticated := router.Group("")
	authenticated.Use(authMW.RequireAuth())
	{
		// Query endpoints
		authenticated.GET("/ws/online", handler.GetOnlineUsers)
		authenticated.GET("/ws/rooms", handler.GetRooms)
		authenticated.GET("/ws/rooms/:room/history", handler.GetRoomHistory)
		authenticated.GET("/ws/private/:user_id/history", handler.GetPrivateHistory)
		authenticated.GET("/ws/stats", handler.GetStats)
	}

	// Admin endpoints (require admin role)
	admin := router.Group("")
	admin.Use(authMW.RequireAuth(), authMW.RequireRole("admin"))
	{
		admin.POST("/ws/broadcast", handler.BroadcastMessage)
		admin.POST("/ws/rooms/:room/send", handler.SendToRoom)
	}
}