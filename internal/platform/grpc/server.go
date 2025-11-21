package grpc

import (
	"context"
	"fmt"
	"log"
	"net"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/reflection"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"
)

// ServiceRegistrar allows modules to register their gRPC services
type ServiceRegistrar interface {
	RegisterServices(*grpc.Server)
}

// Server wraps the gRPC server
type Server struct {
	grpcServer *grpc.Server
	db         *gorm.DB
	port       int
	registrars []ServiceRegistrar
}

// Config holds the gRPC server configuration
type Config struct {
	Port              int
	EnableReflection  bool
	EnableLogging     bool
	EnableRecovery    bool
	EnableValidation  bool
}

// DefaultConfig returns the default configuration
func DefaultConfig() *Config {
	return &Config{
		Port:              50051,
		EnableReflection:  true,
		EnableLogging:     true,
		EnableRecovery:    true,
		EnableValidation:  true,
	}
}

// NewServer creates a new gRPC server with interceptors
func NewServer(db *gorm.DB, cfg *Config) *Server {
	if cfg == nil {
		cfg = DefaultConfig()
	}

	// Build interceptor chains
	var unaryInterceptors []grpc.UnaryServerInterceptor
	var streamInterceptors []grpc.StreamServerInterceptor

	if cfg.EnableLogging {
		unaryInterceptors = append(unaryInterceptors, loggingInterceptor())
		streamInterceptors = append(streamInterceptors, streamLoggingInterceptor())
	}

	if cfg.EnableRecovery {
		unaryInterceptors = append(unaryInterceptors, recoveryInterceptor())
		streamInterceptors = append(streamInterceptors, streamRecoveryInterceptor())
	}

	if cfg.EnableValidation {
		unaryInterceptors = append(unaryInterceptors, validationInterceptor())
	}

	// Create gRPC server with interceptors
	grpcServer := grpc.NewServer(
		grpc.ChainUnaryInterceptor(unaryInterceptors...),
		grpc.ChainStreamInterceptor(streamInterceptors...),
	)

	// Enable reflection if configured
	if cfg.EnableReflection {
		reflection.Register(grpcServer)
		log.Printf("gRPC reflection enabled")
	}

	return &Server{
		grpcServer: grpcServer,
		db:         db,
		port:       cfg.Port,
		registrars: []ServiceRegistrar{},
	}
}

// RegisterServiceHandler allows modules to register their services
func (s *Server) RegisterServiceHandler(registrar ServiceRegistrar) {
	s.registrars = append(s.registrars, registrar)
	registrar.RegisterServices(s.grpcServer)
	log.Printf("gRPC service registered")
}

// GetDB returns the database instance
func (s *Server) GetDB() *gorm.DB {
	return s.db
}

// Start starts the gRPC server
func (s *Server) Start() error {
	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", s.port))
	if err != nil {
		return fmt.Errorf("failed to listen on port %d: %w", s.port, err)
	}

	log.Printf("gRPC server starting on port %d", s.port)
	log.Printf("Test with:")
	log.Printf("grpcurl -plaintext localhost:%d list", s.port)
	log.Printf("grpcui -plaintext localhost:%d", s.port)

	return s.grpcServer.Serve(lis)
}

// Stop gracefully stops the server
func (s *Server) Stop() {
	log.Printf("Stopping gRPC server...")
	s.grpcServer.GracefulStop()
	log.Printf("gRPC server stopped")
}

// StartInBackground starts the server in a goroutine
func (s *Server) StartInBackground() {
	go func() {
		if err := s.Start(); err != nil {
			log.Fatalf("gRPC server failed: %v", err)
		}
	}()
}

// ============================================================================
// Interceptors
// ============================================================================

// loggingInterceptor logs all gRPC requests
func loggingInterceptor() grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req interface{},
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (interface{}, error) {
		start := time.Now()

		// Log request
		log.Printf("📥 gRPC Request: %s", info.FullMethod)

		// Call handler
		resp, err := handler(ctx, req)

		// Log response
		duration := time.Since(start)
		if err != nil {
			log.Printf("gRPC Error: %s - %v (took %v)", info.FullMethod, err, duration)
		} else {
			log.Printf("gRPC Success: %s (took %v)", info.FullMethod, duration)
		}

		return resp, err
	}
}

// recoveryInterceptor recovers from panics
func recoveryInterceptor() grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req interface{},
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (resp interface{}, err error) {
		defer func() {
			if r := recover(); r != nil {
				log.Printf("🚨 gRPC Panic recovered: %s - %v", info.FullMethod, r)
				err = status.Errorf(codes.Internal, "internal server error: %v", r)
			}
		}()

		return handler(ctx, req)
	}
}

// validationInterceptor adds request validation
func validationInterceptor() grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req interface{},
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (interface{}, error) {
		// Extract metadata for potential auth/validation
		md, ok := metadata.FromIncomingContext(ctx)
		if ok {
			// Log metadata (for debugging)
			if len(md) > 0 {
				log.Printf("📋 Metadata: %v", md)
			}
		}

		// Call handler
		return handler(ctx, req)
	}
}

// streamLoggingInterceptor logs stream requests
func streamLoggingInterceptor() grpc.StreamServerInterceptor {
	return func(
		srv interface{},
		ss grpc.ServerStream,
		info *grpc.StreamServerInfo,
		handler grpc.StreamHandler,
	) error {
		start := time.Now()
		log.Printf("📥 gRPC Stream: %s", info.FullMethod)

		err := handler(srv, ss)

		duration := time.Since(start)
		if err != nil {
			log.Printf("gRPC Stream Error: %s - %v (took %v)", info.FullMethod, err, duration)
		} else {
			log.Printf("gRPC Stream Success: %s (took %v)", info.FullMethod, duration)
		}

		return err
	}
}

// streamRecoveryInterceptor recovers from panics in streams
func streamRecoveryInterceptor() grpc.StreamServerInterceptor {
	return func(
		srv interface{},
		ss grpc.ServerStream,
		info *grpc.StreamServerInfo,
		handler grpc.StreamHandler,
	) (err error) {
		defer func() {
			if r := recover(); r != nil {
				log.Printf("🚨 gRPC Stream Panic recovered: %s - %v", info.FullMethod, r)
				err = status.Errorf(codes.Internal, "internal server error: %v", r)
			}
		}()

		return handler(srv, ss)
	}
}

// ============================================================================
// Client Helper
// ============================================================================

// NewClient creates a gRPC client connection
func NewClient(address string) (*grpc.ClientConn, error) {
	conn, err := grpc.Dial(
		address,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to gRPC server: %w", err)
	}

	log.Printf("Connected to gRPC server at %s", address)
	return conn, nil
}

// ============================================================================
// Health Check
// ============================================================================

// HealthCheck checks if the gRPC server is healthy
func (s *Server) HealthCheck() bool {
	// Simple health check - server is running if this method is called
	return s.grpcServer != nil
}