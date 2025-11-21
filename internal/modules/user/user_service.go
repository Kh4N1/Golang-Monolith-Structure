package user

import (
	"context"
	"fmt"
	"mime/multipart"
	"my-monolith/internal/models"
	"my-monolith/internal/platform/config"
	"path/filepath"
	"strings"

	"github.com/Nerzal/gocloak/v13"
	"github.com/google/uuid"
	"github.com/minio/minio-go/v7"
)

// UserService handles user business logic
type UserService struct {
	store     *UserStore
	config    *config.Config
	keycloak  *gocloak.GoCloak
	minioClient *minio.Client
}

// NewUserService creates a new user service
func NewUserService(store *UserStore, config *config.Config, keycloak *gocloak.GoCloak, minioClient *minio.Client) *UserService {
	return &UserService{
		store:       store,
		config:      config,
		keycloak:    keycloak,
		minioClient: minioClient,
	}
}

// ============================================================================
// Profile Management
// ============================================================================

// GetProfile retrieves user profile with roles
func (s *UserService) GetProfile(userID uuid.UUID) (*UserProfileResponse, error) {
	// Get user with roles
	user, err := s.store.FindByIDWithRoles(userID)
	if err != nil {
		return nil, err
	}

	// Extract role names
	roleNames := make([]string, len(user.Roles))
	for i, role := range user.Roles {
		roleNames[i] = role.Name
	}

	return &UserProfileResponse{
		ID:        user.ID,
		Email:     user.Email,
		FirstName: user.FirstName,
		LastName:  user.LastName,
		AvatarURL: user.AvatarURL,
		Roles:     roleNames,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}, nil
}

// UpdateProfile updates user profile information
func (s *UserService) UpdateProfile(userID uuid.UUID, req *UpdateProfileRequest) (*UserProfileResponse, error) {
	// Get existing user
	user, err := s.store.FindByID(userID)
	if err != nil {
		return nil, err
	}

	// Update fields if provided
	updated := false
	if req.FirstName != nil && *req.FirstName != user.FirstName {
		user.FirstName = *req.FirstName
		updated = true
	}
	if req.LastName != nil && *req.LastName != user.LastName {
		user.LastName = *req.LastName
		updated = true
	}
	if req.AvatarURL != nil && *req.AvatarURL != user.AvatarURL {
		user.AvatarURL = *req.AvatarURL
		updated = true
	}

	// Save if any changes
	if updated {
		if err := s.store.Update(user); err != nil {
			return nil, err
		}
	}

	// Return updated profile
	return s.GetProfile(userID)
}

// UploadAvatar uploads user avatar to MinIO
func (s *UserService) UploadAvatar(userID uuid.UUID, file *multipart.FileHeader) (string, error) {
	src, err := file.Open()
	if err != nil {
		return "", fmt.Errorf("failed to open file: %w", err)
	}
	defer src.Close()

	ext := strings.ToLower(filepath.Ext(file.Filename))
	objectName := fmt.Sprintf("avatars/%s%s", userID.String(), ext)

	contentType := file.Header.Get("Content-Type")
	if contentType == "" {
		contentType = "application/octet-stream"
	}

	bucketName := "avatars"
	if s.config.MinIO.BucketName != "" {
		bucketName = s.config.MinIO.BucketName
	}

	ctx := context.Background()
	
	// 1. Check/Create Bucket
	exists, err := s.minioClient.BucketExists(ctx, bucketName)
	if err != nil {
		return "", fmt.Errorf("failed to check bucket: %w", err)
	}
	if !exists {
		err = s.minioClient.MakeBucket(ctx, bucketName, minio.MakeBucketOptions{})
		if err != nil {
			return "", fmt.Errorf("failed to create bucket: %w", err)
		}
	}

	// 2. AUTOMATICALLY SET PUBLIC POLICY (Solves AccessDenied)
	// This allows anonymous read access to files
	policy := fmt.Sprintf(`{
		"Version": "2012-10-17",
		"Statement": [
			{
				"Effect": "Allow",
				"Principal": {"AWS": ["*"]},
				"Action": ["s3:GetObject"],
				"Resource": ["arn:aws:s3:::%s/*"]
			}
		]
	}`, bucketName)
	
	// We ignore the error here to prevent crashing if policy is already set, 
	// but in a real app you might want to handle it.
	_ = s.minioClient.SetBucketPolicy(ctx, bucketName, policy)

	// 3. Upload File
	_, err = s.minioClient.PutObject(ctx, bucketName, objectName, src, file.Size, minio.PutObjectOptions{ContentType: contentType})
	if err != nil {
		return "", fmt.Errorf("failed to upload to MinIO: %w", err)
	}

	// 4. Generate Correct URL (Solves minio:9000 issue)
	baseURL := s.config.MinIO.PublicURL
	if baseURL == "" {
		baseURL = s.config.MinIO.Endpoint 
	}
	if !strings.HasSuffix(baseURL, "/") {
		baseURL += "/"
	}

	// Format: http://localhost:9000/bucket-name/avatars/uuid.png
	avatarURL := fmt.Sprintf("%s%s/%s", baseURL, bucketName, objectName)

	user, err := s.store.FindByID(userID)
	if err != nil { return "", err }

	user.AvatarURL = avatarURL
	if err := s.store.Update(user); err != nil { return "", err }

	return avatarURL, nil
}

// ============================================================================
// User Queries (for admin use)
// ============================================================================

// ListUsers retrieves paginated list of users
func (s *UserService) ListUsers(page, pageSize int) ([]*models.User, int64, error) {
	return s.store.List(page, pageSize)
}

// SearchUsers searches for users by email or name
func (s *UserService) SearchUsers(query string) ([]*models.User, error) {
	return s.store.Search(query)
}