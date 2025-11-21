package models

import (
	"time"

	"github.com/google/uuid"
)

// GuestSession represents a temporary session for unauthenticated users
type GuestSession struct {
	Base
	SessionID string    `gorm:"type:varchar(100);uniqueIndex;not null" json:"session_id"`
	IPAddress string    `gorm:"type:varchar(45);not null" json:"ip_address"` // Supports IPv6
	UserAgent string    `gorm:"type:varchar(512)" json:"user_agent"`
	ExpiresAt time.Time `gorm:"not null" json:"expires_at"`

	// Optional: Track what the guest did
	LastActivity time.Time `gorm:"not null" json:"last_activity"`
	PageViews    int       `gorm:"default:0" json:"page_views"`

	// If guest converts to user
	ConvertedUserID *uuid.UUID `gorm:"type:uuid" json:"converted_user_id,omitempty"`
}

// IsExpired checks if the guest session has expired
func (g *GuestSession) IsExpired() bool {
	return time.Now().After(g.ExpiresAt)
}

// UpdateActivity updates the last activity timestamp
func (g *GuestSession) UpdateActivity() {
	g.LastActivity = time.Now()
	g.PageViews++
}
