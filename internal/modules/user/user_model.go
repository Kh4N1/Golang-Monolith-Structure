package user

import (
	"mime/multipart"
	"time"

	"github.com/google/uuid"
)

// ============================================================================
// Request DTOs
// ============================================================================

// UpdateProfileRequest is the request body for updating user profile
type UpdateProfileRequest struct {
	FirstName *string `json:"first_name,omitempty" binding:"omitempty,min=1,max=100"`
	LastName  *string `json:"last_name,omitempty" binding:"omitempty,min=1,max=100"`
	AvatarURL *string `json:"avatar_url,omitempty" binding:"omitempty,url"`
}

// ============================================================================
// Response DTOs
// ============================================================================

// UserProfileResponse represents user profile information
type UserProfileResponse struct {
	ID        uuid.UUID `json:"id"`
	Email     string    `json:"email"`
	FirstName string    `json:"first_name"`
	LastName  string    `json:"last_name"`
	AvatarURL string    `json:"avatar_url,omitempty"`
	Roles     []string  `json:"roles"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// AvatarUploadResponse is returned after successful avatar upload
type AvatarUploadResponse struct {
	Message   string `json:"message"`
	AvatarURL string `json:"avatar_url"`
}

// ============================================================================
// Helper Functions
// ============================================================================

// validateAvatarFile validates the uploaded avatar file
func validateAvatarFile(file *multipart.FileHeader) error {
	// Max file size: 5MB
	const maxFileSize = 5 * 1024 * 1024
	if file.Size > maxFileSize {
		return ErrAvatarTooLarge
	}

	// Check file type by extension
	allowedTypes := map[string]bool{
		"image/jpeg": true,
		"image/jpg":  true,
		"image/png":  true,
		"image/gif":  true,
		"image/webp": true,
	}

	contentType := file.Header.Get("Content-Type")
	if !allowedTypes[contentType] {
		return ErrInvalidAvatarType
	}

	return nil
}

// ============================================================================
// Custom Errors
// ============================================================================

var (
	ErrAvatarTooLarge    = newUserError("Avatar file must be less than 5MB")
	ErrInvalidAvatarType = newUserError("Avatar must be JPEG, PNG, GIF, or WebP")
	ErrUserNotFound      = newUserError("User not found")
	ErrProfileUpdate     = newUserError("Failed to update profile")
)

// userError is a custom error type for user module
type userError struct {
	message string
}

func (e *userError) Error() string {
	return e.message
}

func newUserError(message string) *userError {
	return &userError{message: message}
}