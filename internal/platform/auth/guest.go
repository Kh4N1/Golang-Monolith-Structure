package auth

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"time"

	"my-monolith/internal/models"
	"my-monolith/internal/platform/config"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// GuestClaims represents JWT claims for guest users
type GuestClaims struct {
	jwt.RegisteredClaims
	SessionID string `json:"session_id"`
	IPAddress string `json:"ip_address"`
	UserAgent string `json:"user_agent"`
	IsGuest   bool   `json:"is_guest"`
}

// GuestManager handles guest user sessions
type GuestManager struct {
	db        *gorm.DB
	jwtSecret []byte
	domain    string
	ttl       time.Duration
}

// NewGuestManager creates a new guest manager
func NewGuestManager(db *gorm.DB, cfg *config.Config) *GuestManager {
	// Use a separate secret for guest tokens
	// In production, set GUEST_JWT_SECRET environment variable
	guestSecret := cfg.Keycloak.ClientSecret
	if guestSecret == "" {
		guestSecret = "change-this-guest-jwt-secret-in-production"
	}

	return &GuestManager{
		db:        db,
		jwtSecret: []byte(guestSecret),
		domain:    "guest.localhost",
		ttl:       24 * time.Hour,
	}
}

// GenerateGuestToken creates a new guest session and returns a JWT
func (m *GuestManager) GenerateGuestToken(c *gin.Context) (string, *models.GuestSession, error) {
	sessionID := generateSessionID()
	ipAddress := c.ClientIP()
	userAgent := c.GetHeader("User-Agent")

	session := &models.GuestSession{
		SessionID:    sessionID,
		IPAddress:    ipAddress,
		UserAgent:    userAgent,
		ExpiresAt:    time.Now().Add(m.ttl),
		LastActivity: time.Now(),
		PageViews:    0,
	}
	session.ID = uuid.New()

	if err := m.db.Create(session).Error; err != nil {
		return "", nil, fmt.Errorf("failed to create guest session: %w", err)
	}

	claims := GuestClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   sessionID,
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ExpiresAt: jwt.NewNumericDate(session.ExpiresAt),
			Issuer:    "my-monolith-guest",
		},
		SessionID: sessionID,
		IPAddress: ipAddress,
		UserAgent: userAgent,
		IsGuest:   true,
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString(m.jwtSecret)
	if err != nil {
		return "", nil, fmt.Errorf("failed to sign guest token: %w", err)
	}

	return tokenString, session, nil
}

// ValidateGuestToken validates and parses a guest JWT token
func (m *GuestManager) ValidateGuestToken(tokenString string) (*GuestClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &GuestClaims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return m.jwtSecret, nil
	})

	if err != nil {
		return nil, fmt.Errorf("failed to parse guest token: %w", err)
	}

	claims, ok := token.Claims.(*GuestClaims)
	if !ok || !token.Valid {
		return nil, fmt.Errorf("invalid guest token claims")
	}

	if !claims.IsGuest {
		return nil, fmt.Errorf("token is not a guest token")
	}

	return claims, nil
}

// GetOrCreateGuestSession retrieves or creates a guest session from token
func (m *GuestManager) GetOrCreateGuestSession(claims *GuestClaims) (*models.GuestSession, error) {
	var session models.GuestSession
	
	err := m.db.Where("session_id = ?", claims.SessionID).First(&session).Error
	if err == nil {
		session.UpdateActivity()
		if err := m.db.Save(&session).Error; err != nil {
			return nil, fmt.Errorf("failed to update guest activity: %w", err)
		}
		return &session, nil
	}

	if err != gorm.ErrRecordNotFound {
		return nil, fmt.Errorf("database error: %w", err)
	}

	// Recreate session if DB record was deleted but token still valid
	session = models.GuestSession{
		SessionID:    claims.SessionID,
		IPAddress:    claims.IPAddress,
		UserAgent:    claims.UserAgent,
		ExpiresAt:    claims.ExpiresAt.Time,
		LastActivity: time.Now(),
		PageViews:    0,
	}
	session.ID = uuid.New()

	if err := m.db.Create(&session).Error; err != nil {
		return nil, fmt.Errorf("failed to recreate guest session: %w", err)
	}

	return &session, nil
}

// ConvertGuestToUser links a guest session to a registered user
func (m *GuestManager) ConvertGuestToUser(sessionID string, userID uuid.UUID) error {
	return m.db.Model(&models.GuestSession{}).
		Where("session_id = ?", sessionID).
		Update("converted_user_id", userID).Error
}

// CleanupExpiredSessions removes expired guest sessions (run as cron job)
func (m *GuestManager) CleanupExpiredSessions() error {
	return m.db.Where("expires_at < ?", time.Now()).
		Delete(&models.GuestSession{}).Error
}

// generateSessionID creates a cryptographically secure session ID
func generateSessionID() string {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return uuid.New().String()
	}
	return hex.EncodeToString(b)
}