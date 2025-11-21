package middleware

import (
	"fmt"
	"net/http"
	"runtime/debug"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

// Recovery returns a middleware that recovers from panics
func Recovery() gin.HandlerFunc {
	return RecoveryWithLogger(logrus.StandardLogger())
}

// RecoveryWithLogger returns a middleware with custom logger
func RecoveryWithLogger(logger *logrus.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				// Get request ID
				requestID := GetRequestID(c)

				// Get stack trace
				stack := string(debug.Stack())

				// Log the panic
				logger.WithFields(logrus.Fields{
					"error":      err,
					"stack":      stack,
					"request_id": requestID,
					"path":       c.Request.URL.Path,
					"method":     c.Request.Method,
					"ip":         c.ClientIP(),
				}).Error("Panic recovered")

				// Return error response
				c.JSON(http.StatusInternalServerError, gin.H{
					"error":      "Internal Server Error",
					"message":    "An unexpected error occurred",
					"request_id": requestID,
				})

				c.Abort()
			}
		}()

		c.Next()
	}
}

// CustomRecovery returns a middleware with custom error handler
func CustomRecovery(handler func(*gin.Context, interface{})) gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				handler(c, err)
			}
		}()

		c.Next()
	}
}

// SimpleRecovery returns a simple recovery middleware for development
func SimpleRecovery() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				// Get request ID
				requestID := GetRequestID(c)

				// Print to console
				fmt.Printf("\n[PANIC RECOVERED] Request ID: %s\n", requestID)
				fmt.Printf("Error: %v\n", err)
				fmt.Printf("Stack Trace:\n%s\n", string(debug.Stack()))

				// Return error response
				c.JSON(http.StatusInternalServerError, gin.H{
					"error":      "Internal Server Error",
					"message":    "An unexpected error occurred",
					"request_id": requestID,
				})

				c.Abort()
			}
		}()

		c.Next()
	}
}