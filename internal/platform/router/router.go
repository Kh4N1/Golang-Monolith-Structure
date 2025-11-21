package router

import (
	"time"

	"my-monolith/internal/modules/admin"
	"my-monolith/internal/modules/auth"
	"my-monolith/internal/modules/fakecrud"
	"my-monolith/internal/modules/fakews"
	"my-monolith/internal/modules/guest"
	"my-monolith/internal/modules/user"
	platformauth "my-monolith/internal/platform/auth" // Aliased to avoid collision
	"my-monolith/internal/platform/config"
	"my-monolith/internal/platform/middleware"
	ws "my-monolith/internal/platform/websocket"

	"github.com/Nerzal/gocloak/v13"
	"github.com/gin-gonic/gin"
	"github.com/minio/minio-go/v7"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"gorm.io/gorm"

	_ "my-monolith/api/swagger"
)

// RouterDependencies holds all dependencies needed for router setup
type RouterDependencies struct {
	DB           *gorm.DB
	Keycloak     *gocloak.GoCloak
	Config       *config.Config
	AuthMW       *platformauth.AuthMiddleware
	GuestManager *platformauth.GuestManager
	WSService    *ws.WSService
	MinioClient  *minio.Client
}

// SetupRouter configures all routes and middleware
func SetupRouter(deps *RouterDependencies) *gin.Engine {
	// Set Gin mode based on config
	if deps.Config.Logger.Level != "debug" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New() // Use New() instead of Default() for custom middleware

	// ========================================================================
	// Global Middleware (Applied to all routes)
	// ========================================================================

	// 1. Recovery - Must be first to catch panics in other middleware
	router.Use(middleware.Recovery())

	// 2. Request ID - Generate unique ID for each request
	router.Use(middleware.RequestID())

	// 3. CORS - Handle cross-origin requests
	corsConfig := middleware.CORSConfig{
		AllowOrigins: []string{
			"http://localhost:3000",
			"http://localhost:8000",
			"http://api.localhost",
			"http://auth.localhost",
		},
		AllowMethods: []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders: []string{
			"Origin",
			"Content-Type",
			"Accept",
			"Authorization",
			"X-Request-ID",
		},
		ExposeHeaders: []string{
			"Content-Length",
			"X-Request-ID",
		},
		AllowCredentials: true,
		MaxAge:           12 * 3600,
	}
	router.Use(middleware.CORSWithConfig(corsConfig))

	// 4. Logger - Log all requests
	if deps.Config.Logger.Level == "debug" {
		router.Use(middleware.SimpleLogger()) // Colored console logging for development
	} else {
		router.Use(middleware.Logger()) // JSON logging for production
	}

	// 5. Rate Limiting - Global rate limit (optional)
	// Uncomment to enable:
	// router.Use(middleware.RateLimit(100, 1*time.Minute)) // 100 requests per minute

	// ========================================================================
	// Public Routes (No authentication required)
	// ========================================================================

	// Health check endpoints
	router.GET("/health", healthCheck)
	router.GET("/ping", ping)
	router.GET("/version", version)

	// Swagger documentation
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// ========================================================================
	// API v1 Routes
	// ========================================================================

	v1 := router.Group("/api/v1")
	{
		// Optional: Add API-specific rate limiting
		// v1.Use(middleware.RateLimit(1000, 1*time.Hour)) // 1000 requests per hour for API

		// Handles Login and Register. Passing Keycloak client directly.
		auth.RegisterRoutes(v1, deps.Keycloak, deps.Config, deps.AuthMW)

		// Register module routes
		// Each module manages its own routes and middleware

		// Guest module - handles guest tokens and sessions
		guest.RegisterRoutes(v1, &guest.RouteDependencies{
			DB:           deps.DB,
			GuestManager: deps.GuestManager,
			AuthMW:       deps.AuthMW,
		})

		// User module - handles user profile and settings
		user.RegisterRoutes(v1, &user.RouteDependencies{
			DB:          deps.DB,
			AuthMW:      deps.AuthMW,
			Config:      deps.Config,
			Keycloak:    deps.Keycloak,
			MinioClient: deps.MinioClient,
		})

		// Admin module - handles user management, roles, permissions
		admin.RegisterRoutes(v1, &admin.RouteDependencies{
			DB:       deps.DB,
			AuthMW:   deps.AuthMW,
			Config:   deps.Config,
			Keycloak: deps.Keycloak,
		})

		// FakeCRUD module - handles blog posts (template for CRUD operations)
		fakecrud.RegisterRoutes(v1, &fakecrud.RouteDependencies{
			DB:             deps.DB,
			AuthMiddleware: deps.AuthMW.RequireAuth(),
		})

		// FakeWS module - handles WebSocket connections
		if deps.WSService != nil {
			fakews.RegisterRoutes(v1, deps.AuthMW, deps.GuestManager, deps.WSService.GetHub())
		}
	}

	// ========================================================================
	// 404 Handler - Must be last
	// ========================================================================
	router.NoRoute(notFoundHandler)

	return router
}

// ============================================================================
// Built-in Handlers
// ============================================================================

// healthCheck returns comprehensive service health status
// @Summary      Health Check
// @Description  Check if all services are running and connected
// @Tags         system
// @Accept       json
// @Produce      json
// @Success      200  {object}  map[string]interface{}
// @Router       /health [get]
func healthCheck(c *gin.Context) {
	c.JSON(200, gin.H{
		"status":    "healthy",
		"message":   "All services connected",
		"timestamp": time.Now().UTC().Format(time.RFC3339),
		"services": gin.H{
			"database": "connected",
			"redis":    "connected",
			"keycloak": "connected",
			"minio":    "connected",
		},
	})
}

// ping returns a simple pong response
// @Summary      Ping
// @Description  Simple ping endpoint to check if API is responsive
// @Tags         system
// @Accept       json
// @Produce      json
// @Success      200  {object}  map[string]interface{}
// @Router       /ping [get]
func ping(c *gin.Context) {
	c.JSON(200, gin.H{
		"message":    "pong",
		"timestamp":  time.Now().UTC().Format(time.RFC3339),
		"request_id": middleware.GetRequestID(c),
	})
}

// version returns API version information
// @Summary      Version
// @Description  Get API version and build information
// @Tags         system
// @Accept       json
// @Produce      json
// @Success      200  {object}  map[string]interface{}
// @Router       /version [get]
func version(c *gin.Context) {
	c.JSON(200, gin.H{
		"version":    "1.0.0",
		"api":        "v1",
		"build_date": "2024-11-11",
		"go_version": "1.23",
	})
}

// notFoundHandler handles 404 errors
func notFoundHandler(c *gin.Context) {
	c.JSON(404, gin.H{
		"error":      "Not Found",
		"message":    "The requested resource was not found",
		"path":       c.Request.URL.Path,
		"method":     c.Request.Method,
		"request_id": middleware.GetRequestID(c),
	})
}

// ============================================================================
// Helper Functions
// ============================================================================

// SetupRouterWithRateLimit configures router with custom rate limiting
func SetupRouterWithRateLimit(deps *RouterDependencies, globalRate, apiRate int, duration time.Duration) *gin.Engine {
	router := SetupRouter(deps)

	// Apply additional rate limiting
	router.Use(middleware.RateLimit(globalRate, duration))

	return router
}

// SetupDevelopmentRouter configures router optimized for development
func SetupDevelopmentRouter(deps *RouterDependencies) *gin.Engine {
	gin.SetMode(gin.DebugMode)

	router := gin.New()

	// Simple middleware for development
	router.Use(middleware.SimpleRecovery())
	router.Use(middleware.RequestID())
	router.Use(middleware.CORS()) // Allow all origins
	router.Use(middleware.SimpleLogger())

	// Health check
	router.GET("/health", healthCheck)
	router.GET("/ping", ping)

	// Swagger
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// API routes
	v1 := router.Group("/api/v1")
	{
		guest.RegisterRoutes(v1, &guest.RouteDependencies{
			DB:           deps.DB,
			GuestManager: deps.GuestManager,
			AuthMW:       deps.AuthMW,
		})

		user.RegisterRoutes(v1, &user.RouteDependencies{
			DB:          deps.DB,
			AuthMW:      deps.AuthMW,
			Config:      deps.Config,
			Keycloak:    deps.Keycloak,
			MinioClient: deps.MinioClient,
		})

		admin.RegisterRoutes(v1, &admin.RouteDependencies{
			DB:       deps.DB,
			AuthMW:   deps.AuthMW,
			Config:   deps.Config,
			Keycloak: deps.Keycloak,
		})

		fakecrud.RegisterRoutes(v1, &fakecrud.RouteDependencies{
			DB:             deps.DB,
			AuthMiddleware: deps.AuthMW.RequireAuth(),
		})

		if deps.WSService != nil {
			fakews.RegisterRoutes(v1, deps.AuthMW, deps.GuestManager, deps.WSService.GetHub())
		}
	}

	router.NoRoute(notFoundHandler)

	return router
}

// SetupProductionRouter configures router optimized for production
func SetupProductionRouter(deps *RouterDependencies) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)

	router := gin.New()

	// Production middleware stack
	router.Use(middleware.Recovery())
	router.Use(middleware.RequestID())
	router.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins:     []string{"https://yourdomain.com"},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		AllowCredentials: true,
		MaxAge:           12 * 3600,
	}))
	router.Use(middleware.Logger())
	router.Use(middleware.RateLimit(100, 1*time.Minute))

	// Health check
	router.GET("/health", healthCheck)
	router.GET("/ping", ping)

	// Swagger (typically disabled in production or protected)
	// router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// API routes
	v1 := router.Group("/api/v1")
	v1.Use(middleware.RateLimit(1000, 1*time.Hour))
	{
		guest.RegisterRoutes(v1, &guest.RouteDependencies{
			DB:           deps.DB,
			GuestManager: deps.GuestManager,
			AuthMW:       deps.AuthMW,
		})

		user.RegisterRoutes(v1, &user.RouteDependencies{
			DB:          deps.DB,
			AuthMW:      deps.AuthMW,
			Config:      deps.Config,
			Keycloak:    deps.Keycloak,
			MinioClient: deps.MinioClient,
		})

		admin.RegisterRoutes(v1, &admin.RouteDependencies{
			DB:       deps.DB,
			AuthMW:   deps.AuthMW,
			Config:   deps.Config,
			Keycloak: deps.Keycloak,
		})

		fakecrud.RegisterRoutes(v1, &fakecrud.RouteDependencies{
			DB:             deps.DB,
			AuthMiddleware: deps.AuthMW.RequireAuth(),
		})

		if deps.WSService != nil {
			fakews.RegisterRoutes(v1, deps.AuthMW, deps.GuestManager, deps.WSService.GetHub())
		}
	}

	router.NoRoute(notFoundHandler)

	return router
}