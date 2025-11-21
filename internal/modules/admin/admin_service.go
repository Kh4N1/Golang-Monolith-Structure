package admin

import (
	"errors"
	"fmt"
	"my-monolith/internal/models"
	"my-monolith/internal/platform/config"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// AdminService handles admin business logic
type AdminService struct {
	store  *AdminStore
	config *config.Config
}

// NewAdminService creates a new admin service
func NewAdminService(store *AdminStore, config *config.Config) *AdminService {
	return &AdminService{
		store:  store,
		config: config,
	}
}

// ============================================================================
// Dashboard
// ============================================================================

// GetDashboard retrieves dashboard statistics and recent data
func (s *AdminService) GetDashboard() (*DashboardResponse, error) {
	// Get counts
	totalUsers, totalRoles, totalPermissions, err := s.store.GetDashboardStats()
	if err != nil {
		return nil, fmt.Errorf("failed to get dashboard stats: %w", err)
	}

	// Get recent users
	recentUsersModels, err := s.store.GetRecentUsers(5)
	if err != nil {
		return nil, fmt.Errorf("failed to get recent users: %w", err)
	}

	// Convert to summary
	recentUsers := make([]UserSummary, len(recentUsersModels))
	for i, user := range recentUsersModels {
		recentUsers[i] = UserSummary{
			ID:        user.ID,
			Email:     user.Email,
			FirstName: user.FirstName,
			LastName:  user.LastName,
			CreatedAt: user.CreatedAt,
		}
	}

	return &DashboardResponse{
		TotalUsers:       totalUsers,
		TotalRoles:       totalRoles,
		TotalPermissions: totalPermissions,
		RecentUsers:      recentUsers,
		SystemStats: map[string]int64{
			"total_users":       totalUsers,
			"total_roles":       totalRoles,
			"total_permissions": totalPermissions,
		},
	}, nil
}

// ============================================================================
// User Management
// ============================================================================

// ListUsers retrieves a paginated list of users
func (s *AdminService) ListUsers(page, pageSize int) ([]*UserListResponse, int64, error) {
	// Set defaults
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	users, total, err := s.store.ListUsers(page, pageSize)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list users: %w", err)
	}

	// Convert to response DTOs
	response := make([]*UserListResponse, len(users))
	for i, user := range users {
		roleNames := make([]string, len(user.Roles))
		for j, role := range user.Roles {
			roleNames[j] = role.Name
		}

		response[i] = &UserListResponse{
			ID:        user.ID,
			Email:     user.Email,
			FirstName: user.FirstName,
			LastName:  user.LastName,
			AvatarURL: user.AvatarURL,
			Roles:     roleNames,
			CreatedAt: user.CreatedAt,
			UpdatedAt: user.UpdatedAt,
		}
	}

	return response, total, nil
}

// GetUser retrieves detailed user information
func (s *AdminService) GetUser(id uuid.UUID) (*UserDetailResponse, error) {
	user, err := s.store.GetUserByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	// Convert roles
	roles := make([]RoleResponse, len(user.Roles))
	permissionMap := make(map[uuid.UUID]models.Permission)

	for i, role := range user.Roles {
		roles[i] = RoleResponse{
			ID:          role.ID,
			Name:        role.Name,
			Description: role.Description,
			CreatedAt:   role.CreatedAt,
			UpdatedAt:   role.UpdatedAt,
		}

		// Collect unique permissions
		for _, perm := range role.Permissions {
			permissionMap[perm.ID] = perm
		}
	}

	// Convert permissions
	permissions := make([]PermissionSummary, 0, len(permissionMap))
	for _, perm := range permissionMap {
		permissions = append(permissions, PermissionSummary{
			ID:   perm.ID,
			Name: perm.Name,
		})
	}

	return &UserDetailResponse{
		ID:          user.ID,
		KeycloakID:  user.KeycloakID,
		Email:       user.Email,
		FirstName:   user.FirstName,
		LastName:    user.LastName,
		AvatarURL:   user.AvatarURL,
		Roles:       roles,
		Permissions: permissions,
		CreatedAt:   user.CreatedAt,
		UpdatedAt:   user.UpdatedAt,
	}, nil
}

// UpdateUser updates user information
func (s *AdminService) UpdateUser(id uuid.UUID, req *UpdateUserRequest) (*UserDetailResponse, error) {
	user, err := s.store.GetUserByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	// Update fields if provided
	if req.Email != nil {
		user.Email = *req.Email
	}
	if req.FirstName != nil {
		user.FirstName = *req.FirstName
	}
	if req.LastName != nil {
		user.LastName = *req.LastName
	}
	if req.AvatarURL != nil {
		user.AvatarURL = *req.AvatarURL
	}

	// Save changes
	if err := s.store.UpdateUser(user); err != nil {
		return nil, fmt.Errorf("failed to update user: %w", err)
	}

	return s.GetUser(id)
}

// DeleteUser deletes a user
func (s *AdminService) DeleteUser(id, currentUserID uuid.UUID) error {
	// Prevent self-deletion
	if id == currentUserID {
		return ErrCannotDeleteSelf
	}

	// Check if user exists
	_, err := s.store.GetUserByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrUserNotFound
		}
		return fmt.Errorf("failed to get user: %w", err)
	}

	// Delete user
	if err := s.store.DeleteUser(id); err != nil {
		return fmt.Errorf("failed to delete user: %w", err)
	}

	return nil
}

// SearchUsers searches for users by query
func (s *AdminService) SearchUsers(query string) ([]*UserListResponse, error) {
	users, err := s.store.SearchUsers(query, 50)
	if err != nil {
		return nil, fmt.Errorf("failed to search users: %w", err)
	}

	// Convert to response DTOs
	response := make([]*UserListResponse, len(users))
	for i, user := range users {
		roleNames := make([]string, len(user.Roles))
		for j, role := range user.Roles {
			roleNames[j] = role.Name
		}

		response[i] = &UserListResponse{
			ID:        user.ID,
			Email:     user.Email,
			FirstName: user.FirstName,
			LastName:  user.LastName,
			AvatarURL: user.AvatarURL,
			Roles:     roleNames,
			CreatedAt: user.CreatedAt,
			UpdatedAt: user.UpdatedAt,
		}
	}

	return response, nil
}

// GetUserRoles retrieves roles for a user
func (s *AdminService) GetUserRoles(userID uuid.UUID) ([]RoleResponse, error) {
	roles, err := s.store.GetUserRoles(userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, fmt.Errorf("failed to get user roles: %w", err)
	}

	response := make([]RoleResponse, len(roles))
	for i, role := range roles {
		response[i] = RoleResponse{
			ID:          role.ID,
			Name:        role.Name,
			Description: role.Description,
			CreatedAt:   role.CreatedAt,
			UpdatedAt:   role.UpdatedAt,
		}
	}

	return response, nil
}

// AssignUserRoles assigns roles to a user
func (s *AdminService) AssignUserRoles(userID uuid.UUID, roleIDs []uuid.UUID) error {
	// Verify user exists
	_, err := s.store.GetUserByID(userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrUserNotFound
		}
		return fmt.Errorf("failed to get user: %w", err)
	}

	// Assign roles
	if err := s.store.AssignRolesToUser(userID, roleIDs); err != nil {
		return fmt.Errorf("failed to assign roles: %w", err)
	}

	return nil
}

// RemoveUserRole removes a role from a user
func (s *AdminService) RemoveUserRole(userID, roleID uuid.UUID) error {
	if err := s.store.RemoveRoleFromUser(userID, roleID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrUserNotFound
		}
		return fmt.Errorf("failed to remove role: %w", err)
	}
	return nil
}

// ============================================================================
// Role Management
// ============================================================================

// ListRoles retrieves all roles
func (s *AdminService) ListRoles() ([]RoleListResponse, error) {
	roles, err := s.store.ListRoles()
	if err != nil {
		return nil, fmt.Errorf("failed to list roles: %w", err)
	}

	response := make([]RoleListResponse, len(roles))
	for i, role := range roles {
		// Count users with this role
		userCount, _ := s.store.CountRoleUsers(role.ID)

		response[i] = RoleListResponse{
			ID:          role.ID,
			Name:        role.Name,
			Description: role.Description,
			UserCount:   int(userCount),
			PermCount:   len(role.Permissions),
			CreatedAt:   role.CreatedAt,
		}
	}

	return response, nil
}

// GetRole retrieves detailed role information
func (s *AdminService) GetRole(id uuid.UUID) (*RoleResponse, error) {
	role, err := s.store.GetRoleByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrRoleNotFound
		}
		return nil, fmt.Errorf("failed to get role: %w", err)
	}

	// Count users
	userCount, _ := s.store.CountRoleUsers(role.ID)

	// Convert permissions
	permissions := make([]PermissionSummary, len(role.Permissions))
	for i, perm := range role.Permissions {
		permissions[i] = PermissionSummary{
			ID:   perm.ID,
			Name: perm.Name,
		}
	}

	return &RoleResponse{
		ID:          role.ID,
		Name:        role.Name,
		Description: role.Description,
		Permissions: permissions,
		UserCount:   int(userCount),
		CreatedAt:   role.CreatedAt,
		UpdatedAt:   role.UpdatedAt,
	}, nil
}

// CreateRole creates a new role
func (s *AdminService) CreateRole(req *CreateRoleRequest) (*RoleResponse, error) {
	// Check for duplicate name
	existing, err := s.store.GetRoleByName(req.Name)
	if err == nil && existing != nil {
		return nil, ErrDuplicateRole
	}

	role := &models.Role{
		Name:        req.Name,
		Description: req.Description,
	}

	if err := s.store.CreateRole(role); err != nil {
		return nil, fmt.Errorf("failed to create role: %w", err)
	}

	return s.GetRole(role.ID)
}

// UpdateRole updates a role
func (s *AdminService) UpdateRole(id uuid.UUID, req *UpdateRoleRequest) (*RoleResponse, error) {
	role, err := s.store.GetRoleByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrRoleNotFound
		}
		return nil, fmt.Errorf("failed to get role: %w", err)
	}

	// Check for duplicate name if changing
	if req.Name != nil && *req.Name != role.Name {
		existing, err := s.store.GetRoleByName(*req.Name)
		if err == nil && existing != nil {
			return nil, ErrDuplicateRole
		}
		role.Name = *req.Name
	}

	if req.Description != nil {
		role.Description = *req.Description
	}

	if err := s.store.UpdateRole(role); err != nil {
		return nil, fmt.Errorf("failed to update role: %w", err)
	}

	return s.GetRole(id)
}

// DeleteRole deletes a role
func (s *AdminService) DeleteRole(id uuid.UUID) error {
	// Check if role exists
	_, err := s.store.GetRoleByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrRoleNotFound
		}
		return fmt.Errorf("failed to get role: %w", err)
	}

	// Check if role is in use
	userCount, _ := s.store.CountRoleUsers(id)
	if userCount > 0 {
		return ErrRoleInUse
	}

	// Delete role
	if err := s.store.DeleteRole(id); err != nil {
		return fmt.Errorf("failed to delete role: %w", err)
	}

	return nil
}

// GetRolePermissions retrieves permissions for a role
func (s *AdminService) GetRolePermissions(roleID uuid.UUID) ([]PermissionSummary, error) {
	permissions, err := s.store.GetRolePermissions(roleID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrRoleNotFound
		}
		return nil, fmt.Errorf("failed to get role permissions: %w", err)
	}

	response := make([]PermissionSummary, len(permissions))
	for i, perm := range permissions {
		response[i] = PermissionSummary{
			ID:   perm.ID,
			Name: perm.Name,
		}
	}

	return response, nil
}

// AssignRolePermissions assigns permissions to a role
func (s *AdminService) AssignRolePermissions(roleID uuid.UUID, permissionIDs []uuid.UUID) error {
	// Verify role exists
	_, err := s.store.GetRoleByID(roleID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrRoleNotFound
		}
		return fmt.Errorf("failed to get role: %w", err)
	}

	// Assign permissions
	if err := s.store.AssignPermissionsToRole(roleID, permissionIDs); err != nil {
		return fmt.Errorf("failed to assign permissions: %w", err)
	}

	return nil
}

// RemoveRolePermission removes a permission from a role
func (s *AdminService) RemoveRolePermission(roleID, permissionID uuid.UUID) error {
	if err := s.store.RemovePermissionFromRole(roleID, permissionID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrRoleNotFound
		}
		return fmt.Errorf("failed to remove permission: %w", err)
	}
	return nil
}

// ============================================================================
// Permission Management
// ============================================================================

// ListPermissions retrieves all permissions
func (s *AdminService) ListPermissions() ([]PermissionListResponse, error) {
	permissions, err := s.store.ListPermissions()
	if err != nil {
		return nil, fmt.Errorf("failed to list permissions: %w", err)
	}

	response := make([]PermissionListResponse, len(permissions))
	for i, perm := range permissions {
		// Count roles with this permission
		roleCount, _ := s.store.CountPermissionRoles(perm.ID)

		response[i] = PermissionListResponse{
			ID:          perm.ID,
			Name:        perm.Name,
			Description: perm.Description,
			RoleCount:   int(roleCount),
			CreatedAt:   perm.CreatedAt,
		}
	}

	return response, nil
}

// GetPermission retrieves detailed permission information
func (s *AdminService) GetPermission(id uuid.UUID) (*PermissionResponse, error) {
	permission, err := s.store.GetPermissionByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrPermissionNotFound
		}
		return nil, fmt.Errorf("failed to get permission: %w", err)
	}

	// Count roles
	roleCount, _ := s.store.CountPermissionRoles(permission.ID)

	return &PermissionResponse{
		ID:          permission.ID,
		Name:        permission.Name,
		Description: permission.Description,
		RoleCount:   int(roleCount),
		CreatedAt:   permission.CreatedAt,
		UpdatedAt:   permission.UpdatedAt,
	}, nil
}

// CreatePermission creates a new permission
func (s *AdminService) CreatePermission(req *CreatePermissionRequest) (*PermissionResponse, error) {
	// Check for duplicate name
	existing, err := s.store.GetPermissionByName(req.Name)
	if err == nil && existing != nil {
		return nil, ErrDuplicatePermission
	}

	permission := &models.Permission{
		Name:        req.Name,
		Description: req.Description,
	}

	if err := s.store.CreatePermission(permission); err != nil {
		return nil, fmt.Errorf("failed to create permission: %w", err)
	}

	return s.GetPermission(permission.ID)
}

// UpdatePermission updates a permission
func (s *AdminService) UpdatePermission(id uuid.UUID, req *UpdatePermissionRequest) (*PermissionResponse, error) {
	permission, err := s.store.GetPermissionByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrPermissionNotFound
		}
		return nil, fmt.Errorf("failed to get permission: %w", err)
	}

	// Check for duplicate name if changing
	if req.Name != nil && *req.Name != permission.Name {
		existing, err := s.store.GetPermissionByName(*req.Name)
		if err == nil && existing != nil {
			return nil, ErrDuplicatePermission
		}
		permission.Name = *req.Name
	}

	if req.Description != nil {
		permission.Description = *req.Description
	}

	if err := s.store.UpdatePermission(permission); err != nil {
		return nil, fmt.Errorf("failed to update permission: %w", err)
	}

	return s.GetPermission(id)
}

// DeletePermission deletes a permission
func (s *AdminService) DeletePermission(id uuid.UUID) error {
	// Check if permission exists
	_, err := s.store.GetPermissionByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrPermissionNotFound
		}
		return fmt.Errorf("failed to get permission: %w", err)
	}

	// Check if permission is in use
	roleCount, _ := s.store.CountPermissionRoles(id)
	if roleCount > 0 {
		return ErrPermissionInUse
	}

	// Delete permission
	if err := s.store.DeletePermission(id); err != nil {
		return fmt.Errorf("failed to delete permission: %w", err)
	}

	return nil
}