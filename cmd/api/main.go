package main

import (
	"fmt"
	"log"
	"os"
	"os/exec"

	docs "my-monolith/api/swagger"
	"my-monolith/internal/modules/fakegrpc"
	"my-monolith/internal/platform/auth"
	"my-monolith/internal/platform/cache"
	"my-monolith/internal/platform/config"
	"my-monolith/internal/platform/database"
	"my-monolith/internal/platform/filestore"
	platformgrpc "my-monolith/internal/platform/grpc"
	"my-monolith/internal/platform/router"
	"my-monolith/internal/platform/websocket"
	"my-monolith/migrations"

	"github.com/gin-gonic/gin"
)

// @title           My Monolith API
// @version         1.0
// @description     A comprehensive monolithic API with user management, RBAC, guest sessions, and more.
// @termsOfService  http://swagger.io/terms/

// @contact.name   API Support
// @contact.url    http://www.example.com/support
// @contact.email  support@example.com

// @license.name  MIT
// @license.url   https://opensource.org/licenses/MIT

// @host      api.localhost
// @BasePath  /

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and JWT token from Keycloak.

// @securityDefinitions.apikey GuestAuth
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and guest token (get from POST /guest/token).

func init() {
	// Generate proto files if they don't exist (for development with volume mounts)
	if _, err := os.Stat("internal/modules/fakegrpc/service.pb.go"); os.IsNotExist(err) {
		log.Println("🔧 Generating proto files...")
		cmd := exec.Command("sh", "-c",
			"cd api/proto/fakegrpc && protoc --go_out=../../../internal/modules/fakegrpc --go_opt=paths=source_relative --go-grpc_out=../../../internal/modules/fakegrpc --go-grpc_opt=paths=source_relative service.proto")
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			log.Printf("Proto generation failed: %v", err)
		} else {
			log.Println("Proto files generated")
		}
	}
}

func main() {
	// 1. Load Configuration
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Ensure Swagger reflects actual public base path
	docs.SwaggerInfo.BasePath = "/"

	log.Printf("Configuration loaded successfully. Server starting on port %d...", cfg.Server.Port)

	// 2. Initialize Dependencies
	db, err := database.NewGormDB(cfg)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// Run migrations
	if err := migrations.RunMigrations(db); err != nil {
		log.Fatalf("Failed to run database migrations: %v", err)
	}

	// Run WebSocket migrations
	if err := websocket.Migrate(db); err != nil {
		log.Fatalf("Failed to run WebSocket migrations: %v", err)
	}

	// 3. Initialize gRPC Server (Platform Layer)
	grpcConfig := platformgrpc.DefaultConfig()
	grpcServer := platformgrpc.NewServer(db, grpcConfig)

	// Register module services
	fakegrpcRegistrar := fakegrpc.NewGRPCRegistrar(db)
	grpcServer.RegisterServiceHandler(fakegrpcRegistrar)

	// Start gRPC server in background
	grpcServer.StartInBackground()
	defer grpcServer.Stop()

	// 4. Initialize other dependencies
	rdb, err := cache.NewRedisClient(cfg)
	if err != nil {
		log.Fatalf("Failed to connect to Redis: %v", err)
	}

	// Check Redis connectivity for WebSocket
	websocket.CheckRedisConnection(rdb)

	minioClient, err := filestore.NewMinIOClient(cfg)
	if err != nil {
		log.Fatalf("Failed to connect to MinIO: %v", err)
	}

	kcClient, _, err := auth.NewKeycloakClient(cfg)
	if err != nil {
		log.Fatalf("Failed to connect to Keycloak: %v", err)
	}

	// 5. Initialize Auth Systems
	authMiddleware := auth.NewAuthMiddleware(db, kcClient, cfg)
	guestManager := auth.NewGuestManager(db, cfg)

	// 6. Initialize WebSocket Service
	wsConfig := websocket.DefaultConfig()
	wsService := websocket.NewWSService(db, rdb, wsConfig)
	wsService.Start()
	defer wsService.Stop()

	// 7. Set up Gin Router
	if cfg.Logger.Level != "debug" {
		gin.SetMode(gin.ReleaseMode)
	}

	// Use the centralized router setup
	routerDeps := &router.RouterDependencies{
		DB:           db,
		Keycloak:     kcClient,
		Config:       cfg,
		AuthMW:       authMiddleware,
		GuestManager: guestManager,
		WSService:    wsService,
		MinioClient:  minioClient.Client,
	}

	r := router.SetupRouter(routerDeps)

	// 8. Start the HTTP Server
	serverAddr := fmt.Sprintf(":%d", cfg.Server.Port)
	log.Printf("HTTP Server starting on %s", serverAddr)
	log.Printf("Swagger documentation: http://localhost%s/swagger/index.html", serverAddr)
	log.Printf("Health check: http://localhost%s/health", serverAddr)
	log.Printf("Get a guest token: POST http://localhost%s/api/v1/guest/token", serverAddr)
	log.Printf("MinIO Console: http://localhost:9001")
	log.Printf("WebSocket endpoint: ws://localhost%s/api/v1/ws", serverAddr)
	log.Printf("gRPC endpoint: localhost:50051")

	if err := r.Run(serverAddr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}

	// Suppress unused variable warnings
	_ = rdb
}
