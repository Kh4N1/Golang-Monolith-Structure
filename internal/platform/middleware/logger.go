package middleware

import (
	"fmt"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

// Logger returns a middleware that logs HTTP requests
func Logger() gin.HandlerFunc {
	// Create a new logger instance
	log := logrus.New()
	log.SetFormatter(&logrus.JSONFormatter{
		TimestampFormat: time.RFC3339,
	})

	return func(c *gin.Context) {
		// Start timer
		start := time.Now()
		path := c.Request.URL.Path
		raw := c.Request.URL.RawQuery

		// Process request
		c.Next()

		// Calculate latency
		latency := time.Since(start)

		// Get status code
		statusCode := c.Writer.Status()

		// Get client IP
		clientIP := c.ClientIP()

		// Get request ID
		requestID := GetRequestID(c)

		// Build log fields
		fields := logrus.Fields{
			"status_code": statusCode,
			"latency":     latency.String(),
			"latency_ms":  latency.Milliseconds(),
			"client_ip":   clientIP,
			"method":      c.Request.Method,
			"path":        path,
			"request_id":  requestID,
		}

		// Add query string if present
		if raw != "" {
			fields["query"] = raw
		}

		// Add error if present
		if len(c.Errors) > 0 {
			fields["error"] = c.Errors.String()
		}

		// Add user agent
		if userAgent := c.Request.UserAgent(); userAgent != "" {
			fields["user_agent"] = userAgent
		}

		// Log with appropriate level based on status code
		message := fmt.Sprintf("%s %s", c.Request.Method, path)

		switch {
		case statusCode >= 500:
			log.WithFields(fields).Error(message)
		case statusCode >= 400:
			log.WithFields(fields).Warn(message)
		default:
			log.WithFields(fields).Info(message)
		}
	}
}

// LoggerWithConfig returns a middleware with custom logger
func LoggerWithConfig(logger *logrus.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Start timer
		start := time.Now()
		path := c.Request.URL.Path
		raw := c.Request.URL.RawQuery

		// Process request
		c.Next()

		// Calculate latency
		latency := time.Since(start)

		// Get status code
		statusCode := c.Writer.Status()

		// Get client IP
		clientIP := c.ClientIP()

		// Get request ID
		requestID := GetRequestID(c)

		// Build log fields
		fields := logrus.Fields{
			"status_code": statusCode,
			"latency":     latency.String(),
			"latency_ms":  latency.Milliseconds(),
			"client_ip":   clientIP,
			"method":      c.Request.Method,
			"path":        path,
			"request_id":  requestID,
		}

		// Add query string if present
		if raw != "" {
			fields["query"] = raw
		}

		// Add error if present
		if len(c.Errors) > 0 {
			fields["error"] = c.Errors.String()
		}

		// Add user agent
		if userAgent := c.Request.UserAgent(); userAgent != "" {
			fields["user_agent"] = userAgent
		}

		// Log with appropriate level based on status code
		message := fmt.Sprintf("%s %s", c.Request.Method, path)

		switch {
		case statusCode >= 500:
			logger.WithFields(fields).Error(message)
		case statusCode >= 400:
			logger.WithFields(fields).Warn(message)
		default:
			logger.WithFields(fields).Info(message)
		}
	}
}

// SimpleLogger returns a simple colored console logger (for development)
func SimpleLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Start timer
		start := time.Now()
		path := c.Request.URL.Path

		// Process request
		c.Next()

		// Calculate latency
		latency := time.Since(start)

		// Get status code
		statusCode := c.Writer.Status()

		// Get request ID
		requestID := GetRequestID(c)

		// Color based on status code
		statusColor := getStatusColor(statusCode)
		methodColor := getMethodColor(c.Request.Method)
		resetColor := "\033[0m"

		// Print log
		fmt.Printf("[GIN] %v | %s %3d %s | %13v | %15s | %s %-7s %s %s | %s\n",
			start.Format("2006/01/02 - 15:04:05"),
			statusColor, statusCode, resetColor,
			latency,
			c.ClientIP(),
			methodColor, c.Request.Method, resetColor,
			path,
			requestID,
		)
	}
}

// Helper functions for colors
func getStatusColor(code int) string {
	switch {
	case code >= 500:
		return "\033[97;41m" // white on red
	case code >= 400:
		return "\033[90;43m" // black on yellow
	case code >= 300:
		return "\033[90;46m" // black on cyan
	case code >= 200:
		return "\033[97;42m" // white on green
	default:
		return "\033[90;47m" // black on white
	}
}

func getMethodColor(method string) string {
	switch method {
	case "GET":
		return "\033[94m" // blue
	case "POST":
		return "\033[92m" // green
	case "PUT":
		return "\033[93m" // yellow
	case "DELETE":
		return "\033[91m" // red
	case "PATCH":
		return "\033[95m" // magenta
	case "HEAD":
		return "\033[96m" // cyan
	case "OPTIONS":
		return "\033[90m" // gray
	default:
		return "\033[97m" // white
	}
}