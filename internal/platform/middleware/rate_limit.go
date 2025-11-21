package middleware

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

// RateLimiter implements a simple in-memory rate limiter
type RateLimiter struct {
	clients map[string]*clientInfo
	mutex   sync.RWMutex
	rate    int           // requests per duration
	duration time.Duration
}

type clientInfo struct {
	tokens    int
	lastReset time.Time
}

// NewRateLimiter creates a new rate limiter
// rate: number of requests allowed
// duration: time window for the rate (e.g., 1*time.Minute)
func NewRateLimiter(rate int, duration time.Duration) *RateLimiter {
	rl := &RateLimiter{
		clients:  make(map[string]*clientInfo),
		rate:     rate,
		duration: duration,
	}

	// Start cleanup goroutine
	go rl.cleanup()

	return rl
}

// RateLimit returns a rate limiting middleware
func RateLimit(rate int, duration time.Duration) gin.HandlerFunc {
	limiter := NewRateLimiter(rate, duration)
	return limiter.Middleware()
}

// Middleware returns the rate limiting middleware function
func (rl *RateLimiter) Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get client identifier (IP address)
		clientID := c.ClientIP()

		// Check rate limit
		allowed := rl.allow(clientID)

		if !allowed {
			c.JSON(http.StatusTooManyRequests, gin.H{
				"error":   "Too Many Requests",
				"message": "Rate limit exceeded. Please try again later.",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

// allow checks if a client is allowed to make a request
func (rl *RateLimiter) allow(clientID string) bool {
	rl.mutex.Lock()
	defer rl.mutex.Unlock()

	now := time.Now()

	// Get or create client info
	client, exists := rl.clients[clientID]
	if !exists {
		client = &clientInfo{
			tokens:    rl.rate - 1,
			lastReset: now,
		}
		rl.clients[clientID] = client
		return true
	}

	// Check if we need to reset tokens
	if now.Sub(client.lastReset) >= rl.duration {
		client.tokens = rl.rate - 1
		client.lastReset = now
		return true
	}

	// Check if client has tokens
	if client.tokens > 0 {
		client.tokens--
		return true
	}

	return false
}

// cleanup removes old client entries periodically
func (rl *RateLimiter) cleanup() {
	ticker := time.NewTicker(rl.duration)
	defer ticker.Stop()

	for range ticker.C {
		rl.mutex.Lock()
		now := time.Now()
		
		for clientID, client := range rl.clients {
			// Remove clients that haven't made requests in 2x duration
			if now.Sub(client.lastReset) >= 2*rl.duration {
				delete(rl.clients, clientID)
			}
		}
		
		rl.mutex.Unlock()
	}
}

// PerUserRateLimit returns a rate limiter based on authenticated user ID
func PerUserRateLimit(rate int, duration time.Duration) gin.HandlerFunc {
	limiter := NewRateLimiter(rate, duration)
	
	return func(c *gin.Context) {
		// Try to get user ID from context (set by auth middleware)
		var clientID string
		
		if userID, exists := c.Get("user_id"); exists {
			clientID = userID.(string)
		} else if keycloakID, exists := c.Get("keycloak_id"); exists {
			clientID = keycloakID.(string)
		} else {
			// Fall back to IP if no user ID
			clientID = c.ClientIP()
		}

		// Check rate limit
		allowed := limiter.allow(clientID)

		if !allowed {
			c.JSON(http.StatusTooManyRequests, gin.H{
				"error":   "Too Many Requests",
				"message": "Rate limit exceeded. Please try again later.",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}