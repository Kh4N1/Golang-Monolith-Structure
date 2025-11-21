package user

import (
	"my-monolith/internal/platform/auth"
	"my-monolith/internal/platform/config"

	"github.com/Nerzal/gocloak/v13"
	"github.com/gin-gonic/gin"
	"github.com/minio/minio-go/v7"
	"gorm.io/gorm"
)

// RouteDependencies holds dependencies for user routes
type RouteDependencies struct {
	DB          *gorm.DB
	AuthMW      *auth.AuthMiddleware
	Config      *config.Config
	Keycloak    *gocloak.GoCloak
	MinioClient *minio.Client
}

// RegisterRoutes registers all user routes
func RegisterRoutes(router *gin.RouterGroup, deps *RouteDependencies) {
	// Initialize layers
	store := NewUserStore(deps.DB)
	service := NewUserService(store, deps.Config, deps.Keycloak, deps.MinioClient)
	handler := NewUserHandler(service)

	// User routes - all require authentication
	users := router.Group("/users")
	users.Use(deps.AuthMW.RequireAuth())
	{
		// Profile management
		users.GET("/me", handler.GetProfile)
		users.PUT("/me", handler.UpdateProfile)
		users.POST("/me/avatar", handler.UploadAvatar)
	}
}