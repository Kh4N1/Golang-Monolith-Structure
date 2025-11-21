package guest

// ============================================================================
// Request DTOs
// ============================================================================

// ConvertGuestRequest is the request body for converting guest to user
type ConvertGuestRequest struct {
	SessionID string `json:"session_id" binding:"required"`
}

// ============================================================================
// Response DTOs
// ============================================================================

// GuestTokenResponse is returned when creating a new guest token
type GuestTokenResponse struct {
	Token     string `json:"token"`
	SessionID string `json:"session_id"`
	ExpiresAt string `json:"expires_at"`
	Message   string `json:"message"`
}

// GuestSessionResponse represents guest session info
type GuestSessionResponse struct {
	ID           string `json:"id"`
	SessionID    string `json:"session_id"`
	IPAddress    string `json:"ip_address"`
	UserAgent    string `json:"user_agent"`
	PageViews    int    `json:"page_views"`
	LastActivity string `json:"last_activity"`
	ExpiresAt    string `json:"expires_at"`
}

// Note: The actual GuestSession model is in internal/models/guest.go
// This file only contains DTOs for API requests/responses