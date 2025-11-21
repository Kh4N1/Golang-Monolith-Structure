package admin

import (
	"my-monolith/internal/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// AdminStore handles admin-related database operations
type AdminStore struct {
	db *gorm.DB
}

// NewAdminStore creates a new admin store
func NewAdminStore(db *gorm.DB) *AdminStore {
	return &AdminStore{db: db}
}

// ============================================================================
// Dashboard Queries (READ-ONLY - No transactions needed)
// ============================================================================

// GetDashboardStats retrieves statistics for the admin dashboard
func (s *AdminStore) GetDashboardStats() (totalUsers, totalRoles, totalPermissions int64, err error) {
	// Count users
	if err = s.db.Model(&models.User{}).Count(&totalUsers).Error; err != nil {
		return
	}

	// Count roles
	if err = s.db.Model(&models.Role{}).Count(&totalRoles).Error; err != nil {
		return
	}

	// Count permissions
	if err = s.db.Model(&models.Permission{}).Count(&totalPermissions).Error; err != nil {
		return
	}

	return
}

// GetRecentUsers retrieves the most recently created users
func (s *AdminStore) GetRecentUsers(limit int) ([]*models.User, error) {
	var users []*models.User
	if err := s.db.Order("created_at DESC").Limit(limit).Find(&users).Error; err != nil {
		return nil, err
	}
	return users, nil
}

// ============================================================================
// User Management
// ============================================================================

// ListUsers retrieves a paginated list of users (READ-ONLY)
func (s *AdminStore) ListUsers(page, pageSize int) ([]*models.User, int64, error) {
	var users []*models.User
	var total int64

	// Count total
	if err := s.db.Model(&models.User{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Get paginated results with roles
	offset := (page - 1) * pageSize
	if err := s.db.Preload("Roles").
		Offset(offset).
		Limit(pageSize).
		Order("created_at DESC").
		Find(&users).Error; err != nil {
		return nil, 0, err
	}

	return users, total, nil
}

// GetUserByID retrieves a user by ID with all relations (READ-ONLY)
func (s *AdminStore) GetUserByID(id uuid.UUID) (*models.User, error) {
	var user models.User
	if err := s.db.Preload("Roles.Permissions").
		First(&user, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

// UpdateUser updates a user (WITH TRANSACTION)
func (s *AdminStore) UpdateUser(user *models.User) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Save(user).Error; err != nil {
			return err
		}
		return nil
	})
}

// DeleteUser soft deletes a user (WITH TRANSACTION)
func (s *AdminStore) DeleteUser(id uuid.UUID) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Delete(&models.User{}, "id = ?", id).Error; err != nil {
			return err
		}
		return nil
	})
}

// SearchUsers searches for users by email or name (READ-ONLY)
func (s *AdminStore) SearchUsers(query string, limit int) ([]*models.User, error) {
	var users []*models.User
	searchPattern := "%" + query + "%"

	if err := s.db.Preload("Roles").
		Where("email ILIKE ? OR first_name ILIKE ? OR last_name ILIKE ?",
			searchPattern, searchPattern, searchPattern).
		Limit(limit).
		Find(&users).Error; err != nil {
		return nil, err
	}

	return users, nil
}

// GetUserRoles retrieves all roles for a user (READ-ONLY)
func (s *AdminStore) GetUserRoles(userID uuid.UUID) ([]models.Role, error) {
	var user models.User
	if err := s.db.Preload("Roles").First(&user, "id = ?", userID).Error; err != nil {
		return nil, err
	}
	return user.Roles, nil
}

// AssignRolesToUser assigns roles to a user (WITH TRANSACTION)
func (s *AdminStore) AssignRolesToUser(userID uuid.UUID, roleIDs []uuid.UUID) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		var user models.User
		if err := tx.First(&user, "id = ?", userID).Error; err != nil {
			return err
		}

		// Load roles
		var roles []models.Role
		if err := tx.Find(&roles, roleIDs).Error; err != nil {
			return err
		}

		// Replace user roles
		if err := tx.Model(&user).Association("Roles").Replace(roles); err != nil {
			return err
		}

		return nil
	})
}

// RemoveRoleFromUser removes a specific role from a user (WITH TRANSACTION)
func (s *AdminStore) RemoveRoleFromUser(userID, roleID uuid.UUID) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		var user models.User
		var role models.Role

		if err := tx.First(&user, "id = ?", userID).Error; err != nil {
			return err
		}
		if err := tx.First(&role, "id = ?", roleID).Error; err != nil {
			return err
		}

		if err := tx.Model(&user).Association("Roles").Delete(&role); err != nil {
			return err
		}

		return nil
	})
}

// ============================================================================
// Role Management
// ============================================================================

// ListRoles retrieves all roles (READ-ONLY)
func (s *AdminStore) ListRoles() ([]models.Role, error) {
	var roles []models.Role
	if err := s.db.Preload("Permissions").Order("name ASC").Find(&roles).Error; err != nil {
		return nil, err
	}
	return roles, nil
}

// GetRoleByID retrieves a role by ID with permissions (READ-ONLY)
func (s *AdminStore) GetRoleByID(id uuid.UUID) (*models.Role, error) {
	var role models.Role
	if err := s.db.Preload("Permissions").First(&role, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &role, nil
}

// GetRoleByName retrieves a role by name (READ-ONLY)
func (s *AdminStore) GetRoleByName(name string) (*models.Role, error) {
	var role models.Role
	if err := s.db.Where("name = ?", name).First(&role).Error; err != nil {
		return nil, err
	}
	return &role, nil
}

// CreateRole creates a new role (WITH TRANSACTION)
func (s *AdminStore) CreateRole(role *models.Role) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(role).Error; err != nil {
			return err
		}
		return nil
	})
}

// UpdateRole updates a role (WITH TRANSACTION)
func (s *AdminStore) UpdateRole(role *models.Role) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Save(role).Error; err != nil {
			return err
		}
		return nil
	})
}

// DeleteRole deletes a role (WITH TRANSACTION)
func (s *AdminStore) DeleteRole(id uuid.UUID) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Delete(&models.Role{}, "id = ?", id).Error; err != nil {
			return err
		}
		return nil
	})
}

// CountRoleUsers counts how many users have a specific role (READ-ONLY)
func (s *AdminStore) CountRoleUsers(roleID uuid.UUID) (int64, error) {
	var count int64
	if err := s.db.Table("user_roles").
		Where("role_id = ?", roleID).
		Count(&count).Error; err != nil {
		return 0, err
	}
	return count, nil
}

// GetRolePermissions retrieves all permissions for a role (READ-ONLY)
func (s *AdminStore) GetRolePermissions(roleID uuid.UUID) ([]models.Permission, error) {
	var role models.Role
	if err := s.db.Preload("Permissions").First(&role, "id = ?", roleID).Error; err != nil {
		return nil, err
	}
	return role.Permissions, nil
}

// AssignPermissionsToRole assigns permissions to a role (WITH TRANSACTION)
func (s *AdminStore) AssignPermissionsToRole(roleID uuid.UUID, permissionIDs []uuid.UUID) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		var role models.Role
		if err := tx.First(&role, "id = ?", roleID).Error; err != nil {
			return err
		}

		// Load permissions
		var permissions []models.Permission
		if err := tx.Find(&permissions, permissionIDs).Error; err != nil {
			return err
		}

		// Replace role permissions
		if err := tx.Model(&role).Association("Permissions").Replace(permissions); err != nil {
			return err
		}

		return nil
	})
}

// RemovePermissionFromRole removes a specific permission from a role (WITH TRANSACTION)
func (s *AdminStore) RemovePermissionFromRole(roleID, permissionID uuid.UUID) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		var role models.Role
		var permission models.Permission

		if err := tx.First(&role, "id = ?", roleID).Error; err != nil {
			return err
		}
		if err := tx.First(&permission, "id = ?", permissionID).Error; err != nil {
			return err
		}

		if err := tx.Model(&role).Association("Permissions").Delete(&permission); err != nil {
			return err
		}

		return nil
	})
}

// ============================================================================
// Permission Management
// ============================================================================

// ListPermissions retrieves all permissions (READ-ONLY)
func (s *AdminStore) ListPermissions() ([]models.Permission, error) {
	var permissions []models.Permission
	if err := s.db.Order("name ASC").Find(&permissions).Error; err != nil {
		return nil, err
	}
	return permissions, nil
}

// GetPermissionByID retrieves a permission by ID (READ-ONLY)
func (s *AdminStore) GetPermissionByID(id uuid.UUID) (*models.Permission, error) {
	var permission models.Permission
	if err := s.db.First(&permission, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &permission, nil
}

// GetPermissionByName retrieves a permission by name (READ-ONLY)
func (s *AdminStore) GetPermissionByName(name string) (*models.Permission, error) {
	var permission models.Permission
	if err := s.db.Where("name = ?", name).First(&permission).Error; err != nil {
		return nil, err
	}
	return &permission, nil
}

// CreatePermission creates a new permission (WITH TRANSACTION)
func (s *AdminStore) CreatePermission(permission *models.Permission) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(permission).Error; err != nil {
			return err
		}
		return nil
	})
}

// UpdatePermission updates a permission (WITH TRANSACTION)
func (s *AdminStore) UpdatePermission(permission *models.Permission) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Save(permission).Error; err != nil {
			return err
		}
		return nil
	})
}

// DeletePermission deletes a permission (WITH TRANSACTION)
func (s *AdminStore) DeletePermission(id uuid.UUID) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Delete(&models.Permission{}, "id = ?", id).Error; err != nil {
			return err
		}
		return nil
	})
}

// CountPermissionRoles counts how many roles have a specific permission (READ-ONLY)
func (s *AdminStore) CountPermissionRoles(permissionID uuid.UUID) (int64, error) {
	var count int64
	if err := s.db.Table("role_permissions").
		Where("permission_id = ?", permissionID).
		Count(&count).Error; err != nil {
		return 0, err
	}
	return count, nil
}