package admin

import (
	"time"

	"github.com/google/uuid"
)

// ============================================================================
// Dashboard DTOs
// ============================================================================

// DashboardResponse represents the admin dashboard statistics
type DashboardResponse struct {
	TotalUsers       int64              `json:"total_users"`
	TotalRoles       int64              `json:"total_roles"`
	TotalPermissions int64              `json:"total_permissions"`
	RecentUsers      []UserSummary      `json:"recent_users"`
	SystemStats      map[string]int64   `json:"system_stats"`
}

// UserSummary is a minimal user representation for dashboard
type UserSummary struct {
	ID        uuid.UUID `json:"id"`
	Email     string    `json:"email"`
	FirstName string    `json:"first_name"`
	LastName  string    `json:"last_name"`
	CreatedAt time.Time `json:"created_at"`
}

// ============================================================================
// User Management DTOs
// ============================================================================

// UserListResponse represents a user in the list view
type UserListResponse struct {
	ID        uuid.UUID `json:"id"`
	Email     string    `json:"email"`
	FirstName string    `json:"first_name"`
	LastName  string    `json:"last_name"`
	AvatarURL string    `json:"avatar_url,omitempty"`
	Roles     []string  `json:"roles"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// UserDetailResponse represents detailed user information
type UserDetailResponse struct {
	ID          uuid.UUID          `json:"id"`
	KeycloakID  string             `json:"keycloak_id"`
	Email       string             `json:"email"`
	FirstName   string             `json:"first_name"`
	LastName    string             `json:"last_name"`
	AvatarURL   string             `json:"avatar_url,omitempty"`
	Roles       []RoleResponse     `json:"roles"`
	Permissions []PermissionSummary `json:"permissions"`
	CreatedAt   time.Time          `json:"created_at"`
	UpdatedAt   time.Time          `json:"updated_at"`
}

// UpdateUserRequest is the request body for updating a user
type UpdateUserRequest struct {
	Email     *string `json:"email,omitempty" binding:"omitempty,email"`
	FirstName *string `json:"first_name,omitempty" binding:"omitempty,min=1,max=100"`
	LastName  *string `json:"last_name,omitempty" binding:"omitempty,min=1,max=100"`
	AvatarURL *string `json:"avatar_url,omitempty" binding:"omitempty,url"`
}

// AssignRolesRequest is the request body for assigning roles to a user
type AssignRolesRequest struct {
	RoleIDs []uuid.UUID `json:"role_ids" binding:"required,min=1"`
}

// ============================================================================
// Role Management DTOs
// ============================================================================

// RoleResponse represents a role
type RoleResponse struct {
	ID          uuid.UUID          `json:"id"`
	Name        string             `json:"name"`
	Description string             `json:"description"`
	Permissions []PermissionSummary `json:"permissions,omitempty"`
	UserCount   int                `json:"user_count,omitempty"`
	CreatedAt   time.Time          `json:"created_at"`
	UpdatedAt   time.Time          `json:"updated_at"`
}

// RoleListResponse represents a role in list view
type RoleListResponse struct {
	ID          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	UserCount   int       `json:"user_count"`
	PermCount   int       `json:"permission_count"`
	CreatedAt   time.Time `json:"created_at"`
}

// CreateRoleRequest is the request body for creating a role
type CreateRoleRequest struct {
	Name        string `json:"name" binding:"required,min=2,max=50"`
	Description string `json:"description" binding:"omitempty,max=255"`
}

// UpdateRoleRequest is the request body for updating a role
type UpdateRoleRequest struct {
	Name        *string `json:"name,omitempty" binding:"omitempty,min=2,max=50"`
	Description *string `json:"description,omitempty" binding:"omitempty,max=255"`
}

// AssignPermissionsRequest is the request body for assigning permissions to a role
type AssignPermissionsRequest struct {
	PermissionIDs []uuid.UUID `json:"permission_ids" binding:"required,min=1"`
}

// ============================================================================
// Permission Management DTOs
// ============================================================================

// PermissionResponse represents a permission
type PermissionResponse struct {
	ID          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	RoleCount   int       `json:"role_count,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// PermissionSummary is a minimal permission representation
type PermissionSummary struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}

// PermissionListResponse represents a permission in list view
type PermissionListResponse struct {
	ID          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	RoleCount   int       `json:"role_count"`
	CreatedAt   time.Time `json:"created_at"`
}

// CreatePermissionRequest is the request body for creating a permission
type CreatePermissionRequest struct {
	Name        string `json:"name" binding:"required,min=3,max=100"`
	Description string `json:"description" binding:"omitempty,max=255"`
}

// UpdatePermissionRequest is the request body for updating a permission
type UpdatePermissionRequest struct {
	Name        *string `json:"name,omitempty" binding:"omitempty,min=3,max=100"`
	Description *string `json:"description,omitempty" binding:"omitempty,max=255"`
}

// ============================================================================
// Common DTOs
// ============================================================================

// PaginationQuery represents common pagination parameters
type PaginationQuery struct {
	Page     int `form:"page" binding:"omitempty,min=1"`
	PageSize int `form:"page_size" binding:"omitempty,min=1,max=100"`
}

// SearchQuery represents common search parameters
type SearchQuery struct {
	Query string `form:"q" binding:"omitempty,min=1"`
}

// ============================================================================
// Custom Errors
// ============================================================================

var (
	ErrUserNotFound       = newAdminError("User not found")
	ErrRoleNotFound       = newAdminError("Role not found")
	ErrPermissionNotFound = newAdminError("Permission not found")
	ErrRoleInUse          = newAdminError("Role is currently assigned to users and cannot be deleted")
	ErrPermissionInUse    = newAdminError("Permission is currently assigned to roles and cannot be deleted")
	ErrDuplicateRole      = newAdminError("A role with this name already exists")
	ErrDuplicatePermission = newAdminError("A permission with this name already exists")
	ErrCannotDeleteSelf   = newAdminError("You cannot delete your own user account")
)

// adminError is a custom error type for admin module
type adminError struct {
	message string
}

func (e *adminError) Error() string {
	return e.message
}

func newAdminError(message string) *adminError {
	return &adminError{message: message}
}