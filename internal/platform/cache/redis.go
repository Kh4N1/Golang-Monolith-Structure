package cache

import (
	"context"
	"log"
	"my-monolith/internal/platform/config"

	"github.com/redis/go-redis/v9"
)

// NewRedisClient creates and returns a new Redis client
func NewRedisClient(cfg *config.Config) (*redis.Client, error) {
	// Create a new client instance
	rdb := redis.NewClient(&redis.Options{
		Addr:     cfg.Redis.Addr,
		Password: cfg.Redis.Password, // no-op if empty
		DB:       0,                  // use default DB
	})

	// Ping the server to check the connection
	ctx := context.Background()
	if _, err := rdb.Ping(ctx).Result(); err != nil {
		return nil, err
	}

	log.Println("Redis connection established successfully.")
	return rdb, nil
}