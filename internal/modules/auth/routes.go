package auth

import (
	"github.com/Nerzal/gocloak/v13"
	"github.com/gin-gonic/gin"

	// Alias the platform auth package to avoid name collision with current package
	platformauth "my-monolith/internal/platform/auth"
	"my-monolith/internal/platform/config"
)

// RegisterRoutes registers the authentication routes
func RegisterRoutes(rg *gin.RouterGroup, kc *gocloak.GoCloak, cfg *config.Config, authMW *platformauth.AuthMiddleware) {
	service := NewAuthService(kc, cfg)
	handler := NewAuthHandler(service)

	authGroup := rg.Group("/auth")
	{
		// Public endpoints
		authGroup.POST("/login", handler.Login)
		authGroup.POST("/register", handler.Register)
		authGroup.POST("/refresh", handler.RefreshToken)

		// Protected endpoints
		// authMW is now available via function argument
		authGroup.GET("/me", authMW.RequireAuth(), handler.GetUserInfo)
	}
}