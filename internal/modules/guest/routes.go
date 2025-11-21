package guest

import (
	"my-monolith/internal/platform/auth"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// RouteDependencies holds dependencies needed for guest routes
type RouteDependencies struct {
	DB           *gorm.DB
	GuestManager *auth.GuestManager
	AuthMW       *auth.AuthMiddleware
}

// RegisterRoutes registers all guest-related routes
func RegisterRoutes(rg *gin.RouterGroup, deps *RouteDependencies) {
	// Initialize handler with dependencies
	handler := NewGuestHandler(deps.DB, deps.GuestManager)

	// Guest group: /api/v1/guest
	guestGroup := rg.Group("/guest")
	{
		// Public endpoints - no auth required
		guestGroup.POST("/token", handler.CreateToken)

		// Protected endpoints - requires guest token or auth
		guestGroup.GET("/session", deps.AuthMW.RequireAuthOrGuest(deps.GuestManager), handler.GetSession)
		guestGroup.POST("/convert", deps.AuthMW.RequireAuth(), handler.ConvertToUser)
	}

	// Public content routes that support guest tracking
	publicGroup := rg.Group("/public")
	publicGroup.Use(deps.AuthMW.OptionalAuthWithGuest(deps.GuestManager))
	{
		publicGroup.GET("/content", handler.GetPublicContent)
		publicGroup.GET("/tracked", handler.GetTrackedContent)
	}
}