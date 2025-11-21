package auth

import (
	"log"

	"my-monolith/internal/models"
	"my-monolith/pkg/httperr"

	"github.com/gin-gonic/gin"
)

const (
	// GuestContextKey stores guest session in context
	GuestContextKey contextKey = "guest_session"
	// IsGuestContextKey indicates if current request is from guest
	IsGuestContextKey contextKey = "is_guest"
)

// OptionalAuthWithGuest allows both authenticated users and guests.
// This extends the standard OptionalAuth behaviour by attempting guest token validation.
func (m *AuthMiddleware) OptionalAuthWithGuest(guestManager *GuestManager) gin.HandlerFunc {
	return m.optionalAuth(guestManager)
}

// RequireAuthOrGuest ensures either authenticated user or valid guest session
// Returns 401 only if token is provided but invalid
func (m *AuthMiddleware) RequireAuthOrGuest(guestManager *GuestManager) gin.HandlerFunc {
	return func(c *gin.Context) {
		token := extractBearerToken(c)

		if token == "" {
			// No token - require guest token
			httperr.Unauthorized(c, "Missing authorization token. Use POST /api/v1/guest/token to get a guest token.")
			return
		}

		// Try authenticated user first
		claims, err := m.validateToken(token)
		if err == nil {
			// Valid authenticated user
			c.Set(string(TokenContextKey), claims)
			c.Set(string(KeycloakIDContextKey), claims.Subject)
			c.Set(string(IsGuestContextKey), false)

			if !m.skipUserLookup {
				user, err := m.getOrCreateUser(claims)
				if err != nil {
					httperr.InternalServerError(c, "Failed to load user profile")
					return
				}
				c.Set(string(UserContextKey), user)
			}

			c.Next()
			return
		}

		// Try guest token
		guestClaims, err := guestManager.ValidateGuestToken(token)
		if err != nil {
			httperr.UnauthorizedWithCode(c, "Invalid token", "INVALID_TOKEN")
			return
		}

		// Valid guest token
		session, err := guestManager.GetOrCreateGuestSession(guestClaims)
		if err != nil {
			httperr.InternalServerError(c, "Failed to load guest session")
			return
		}

		if session.IsExpired() {
			httperr.UnauthorizedWithCode(c, "Guest session expired", "SESSION_EXPIRED")
			return
		}

		c.Set(string(GuestContextKey), session)
		c.Set(string(IsGuestContextKey), true)
		c.Next()
	}
}

// ============================================================================
// Guest Context Helpers
// ============================================================================

// GetGuestSession retrieves the guest session from context
func GetGuestSession(c *gin.Context) *models.GuestSession {
	if session, exists := c.Get(string(GuestContextKey)); exists {
		if s, ok := session.(*models.GuestSession); ok {
			return s
		}
	}
	return nil
}

// IsGuest checks if the current request is from a guest user
func IsGuest(c *gin.Context) bool {
	if isGuest, exists := c.Get(string(IsGuestContextKey)); exists {
		if b, ok := isGuest.(bool); ok {
			return b
		}
	}
	return false
}

// GetUserOrGuest returns either authenticated user or guest identifier
func GetUserOrGuest(c *gin.Context) interface{} {
	if IsGuest(c) {
		return GetGuestSession(c)
	}
	return GetUser(c)
}

// GetUserID returns user ID (authenticated) or empty string (guest)
func GetUserID(c *gin.Context) string {
	user := GetUser(c)
	if user != nil {
		return user.ID.String()
	}
	return ""
}

// GetSessionID returns session ID (works for both auth and guest)
func GetSessionID(c *gin.Context) string {
	if IsGuest(c) {
		if session := GetGuestSession(c); session != nil {
			return session.SessionID
		}
		return ""
	}

	// For authenticated users, use Keycloak session ID or JWT ID
	if claims := GetClaims(c); claims != nil {
		return claims.ID // JWT ID claim (jti)
	}
	return ""
}

// optionalAuth is the shared implementation for OptionalAuth variants.
// When guestManager is nil, it behaves like the standard OptionalAuth.
// When guestManager is provided, it will attempt to authenticate guests as well.
func (m *AuthMiddleware) optionalAuth(guestManager *GuestManager) gin.HandlerFunc {
	return func(c *gin.Context) {
		token := extractBearerToken(c)

		if token == "" {
			if guestManager != nil {
				c.Set(string(IsGuestContextKey), true)
			}
			c.Next()
			return
		}

		// Try to validate as authenticated user first
		claims, err := m.validateToken(token)
		if err == nil {
			c.Set(string(TokenContextKey), claims)
			c.Set(string(KeycloakIDContextKey), claims.Subject)

			if guestManager != nil {
				c.Set(string(IsGuestContextKey), false)
			}

			if !m.skipUserLookup {
				user, err := m.getOrCreateUser(claims)
				if err != nil {
					log.Printf("Warning: failed to load user: %v", err)
				} else {
					c.Set(string(UserContextKey), user)
				}
			}

			c.Next()
			return
		}

		// If guest support is not enabled, allow request to continue
		if guestManager == nil {
			c.Next()
			return
		}

		// Try to validate as guest token
		guestClaims, err := guestManager.ValidateGuestToken(token)
		if err == nil {
			session, err := guestManager.GetOrCreateGuestSession(guestClaims)
			if err != nil {
				log.Printf("Warning: failed to load guest session: %v", err)
			} else {
				c.Set(string(GuestContextKey), session)
				c.Set(string(IsGuestContextKey), true)
			}

			c.Next()
			return
		}

		// Invalid token of any type - treat as anonymous guest
		c.Set(string(IsGuestContextKey), true)
		c.Next()
	}
}
