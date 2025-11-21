package fakegrpc

import (
	"log"

	"google.golang.org/grpc"
	"gorm.io/gorm"
)

// GRPCRegistrar implements the platform grpc.ServiceRegistrar interface
type GRPCRegistrar struct {
	db *gorm.DB
}

// NewGRPCRegistrar creates a new registrar for fakegrpc services
func NewGRPCRegistrar(db *gorm.DB) *GRPCRegistrar {
	return &GRPCRegistrar{
		db: db,
	}
}

// RegisterServices registers all fakegrpc services
func (r *GRPCRegistrar) RegisterServices(grpcServer *grpc.Server) {
	// Create service implementation
	service := NewGRPCService(r.db)

	// Register services
	RegisterUserServiceServer(grpcServer, service)
	RegisterPostServiceServer(grpcServer, service)

	log.Printf("FakeGRPC services registered: UserService, PostService")
}