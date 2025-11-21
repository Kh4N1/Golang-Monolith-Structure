package admin

import (
	"my-monolith/internal/platform/auth"
	"my-monolith/internal/platform/config"

	"github.com/Nerzal/gocloak/v13"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// RouteDependencies holds dependencies needed for admin routes
type RouteDependencies struct {
	DB       *gorm.DB
	AuthMW   *auth.AuthMiddleware
	Config   *config.Config
	Keycloak *gocloak.GoCloak
}

// RegisterRoutes registers all admin-related routes
func RegisterRoutes(rg *gin.RouterGroup, deps *RouteDependencies) {
	// Initialize services
	store := NewAdminStore(deps.DB)
	service := NewAdminService(store, deps.Config)
	handler := NewAdminHandler(service)

	// Admin group: /api/v1/admin
	adminGroup := rg.Group("/admin")
	adminGroup.Use(deps.AuthMW.RequireAuth())           // Require authentication
	adminGroup.Use(deps.AuthMW.RequireRole("admin"))    // Require admin role
	{
		// Dashboard
		adminGroup.GET("/dashboard", handler.GetDashboard)
		// adminGroup.GET("/test-reload", handler.TestAutoReload)


		// User Management
		users := adminGroup.Group("/users")
		{
			users.GET("", handler.ListUsers)              // GET /api/v1/admin/users
			users.GET("/:id", handler.GetUser)            // GET /api/v1/admin/users/:id
			users.PUT("/:id", handler.UpdateUser)         // PUT /api/v1/admin/users/:id
			users.DELETE("/:id", handler.DeleteUser)      // DELETE /api/v1/admin/users/:id
			users.GET("/search", handler.SearchUsers)     // GET /api/v1/admin/users/search?q=query

			// User role management
			users.GET("/:id/roles", handler.GetUserRoles)         // GET user's roles
			users.POST("/:id/roles", handler.AssignUserRoles)     // ASSIGN roles to user
			users.DELETE("/:id/roles/:roleId", handler.RemoveUserRole) // REMOVE role from user
		}

		// Role Management
		roles := adminGroup.Group("/roles")
		{
			roles.GET("", handler.ListRoles)              // GET /api/v1/admin/roles
			roles.POST("", handler.CreateRole)            // POST /api/v1/admin/roles
			roles.GET("/:id", handler.GetRole)            // GET /api/v1/admin/roles/:id
			roles.PUT("/:id", handler.UpdateRole)         // PUT /api/v1/admin/roles/:id
			roles.DELETE("/:id", handler.DeleteRole)      // DELETE /api/v1/admin/roles/:id

			// Role permission management
			roles.GET("/:id/permissions", handler.GetRolePermissions)      // GET role's permissions
			roles.POST("/:id/permissions", handler.AssignRolePermissions)  // ASSIGN permissions to role
			roles.DELETE("/:id/permissions/:permId", handler.RemoveRolePermission) // REMOVE permission from role
		}

		// Permission Management
		permissions := adminGroup.Group("/permissions")
		{
			permissions.GET("", handler.ListPermissions)            // GET /api/v1/admin/permissions
			permissions.POST("", handler.CreatePermission)          // POST /api/v1/admin/permissions
			permissions.GET("/:id", handler.GetPermission)          // GET /api/v1/admin/permissions/:id
			permissions.PUT("/:id", handler.UpdatePermission)       // PUT /api/v1/admin/permissions/:id
			permissions.DELETE("/:id", handler.DeletePermission)    // DELETE /api/v1/admin/permissions/:id
		}

		// System Statistics (future feature)
		// adminGroup.GET("/stats", handler.GetSystemStats)
	}
}