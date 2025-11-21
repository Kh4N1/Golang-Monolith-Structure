package user

import (
	"my-monolith/internal/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// UserStore handles user database operations
type UserStore struct {
	db *gorm.DB
}

// NewUserStore creates a new user store
func NewUserStore(db *gorm.DB) *UserStore {
	return &UserStore{db: db}
}

// ============================================================================
// CRUD Operations
// ============================================================================

// FindByID retrieves a user by ID (READ-ONLY)
func (s *UserStore) FindByID(id uuid.UUID) (*models.User, error) {
	var user models.User
	if err := s.db.First(&user, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

// FindByIDWithRoles retrieves a user with their roles (READ-ONLY)
func (s *UserStore) FindByIDWithRoles(id uuid.UUID) (*models.User, error) {
	var user models.User
	if err := s.db.Preload("Roles").First(&user, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

// FindByEmail retrieves a user by email (READ-ONLY)
func (s *UserStore) FindByEmail(email string) (*models.User, error) {
	var user models.User
	if err := s.db.Where("email = ?", email).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

// FindByKeycloakID retrieves a user by Keycloak ID (READ-ONLY)
func (s *UserStore) FindByKeycloakID(keycloakID string) (*models.User, error) {
	var user models.User
	if err := s.db.Where("keycloak_id = ?", keycloakID).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

// Create creates a new user (WITH TRANSACTION)
func (s *UserStore) Create(user *models.User) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(user).Error; err != nil {
			return err
		}
		return nil
	})
}

// Update updates an existing user (WITH TRANSACTION)
func (s *UserStore) Update(user *models.User) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Save(user).Error; err != nil {
			return err
		}
		return nil
	})
}

// Delete soft deletes a user (WITH TRANSACTION)
func (s *UserStore) Delete(id uuid.UUID) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Delete(&models.User{}, "id = ?", id).Error; err != nil {
			return err
		}
		return nil
	})
}

// ============================================================================
// Query Operations (READ-ONLY)
// ============================================================================

// List retrieves paginated list of users
func (s *UserStore) List(page, pageSize int) ([]*models.User, int64, error) {
	var users []*models.User
	var total int64

	// Count total
	if err := s.db.Model(&models.User{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Get paginated results
	offset := (page - 1) * pageSize
	if err := s.db.Offset(offset).Limit(pageSize).Find(&users).Error; err != nil {
		return nil, 0, err
	}

	return users, total, nil
}

// Search searches for users by email or name
func (s *UserStore) Search(query string) ([]*models.User, error) {
	var users []*models.User
	searchPattern := "%" + query + "%"

	if err := s.db.Where(
		"email ILIKE ? OR first_name ILIKE ? OR last_name ILIKE ?",
		searchPattern, searchPattern, searchPattern,
	).Limit(50).Find(&users).Error; err != nil {
		return nil, err
	}

	return users, nil
}

// ============================================================================
// Role Management
// ============================================================================

// AssignRoles assigns roles to a user (WITH TRANSACTION)
func (s *UserStore) AssignRoles(userID uuid.UUID, roleIDs []uuid.UUID) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		var user models.User
		if err := tx.Preload("Roles").First(&user, "id = ?", userID).Error; err != nil {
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

// AddRole adds a single role to a user (WITH TRANSACTION)
func (s *UserStore) AddRole(userID uuid.UUID, roleID uuid.UUID) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		var user models.User
		var role models.Role

		if err := tx.First(&user, "id = ?", userID).Error; err != nil {
			return err
		}
		if err := tx.First(&role, "id = ?", roleID).Error; err != nil {
			return err
		}

		if err := tx.Model(&user).Association("Roles").Append(&role); err != nil {
			return err
		}

		return nil
	})
}

// RemoveRole removes a single role from a user (WITH TRANSACTION)
func (s *UserStore) RemoveRole(userID uuid.UUID, roleID uuid.UUID) error {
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

// GetUserRoles retrieves all roles for a user (READ-ONLY)
func (s *UserStore) GetUserRoles(userID uuid.UUID) ([]models.Role, error) {
	var user models.User
	if err := s.db.Preload("Roles").First(&user, "id = ?", userID).Error; err != nil {
		return nil, err
	}
	return user.Roles, nil
}

// GetUserPermissions retrieves all permissions for a user (READ-ONLY)
func (s *UserStore) GetUserPermissions(userID uuid.UUID) ([]models.Permission, error) {
	var user models.User
	if err := s.db.Preload("Roles.Permissions").First(&user, "id = ?", userID).Error; err != nil {
		return nil, err
	}

	// Collect unique permissions from all roles
	permissionMap := make(map[uuid.UUID]models.Permission)
	for _, role := range user.Roles {
		for _, perm := range role.Permissions {
			permissionMap[perm.ID] = perm
		}
	}

	// Convert map to slice
	permissions := make([]models.Permission, 0, len(permissionMap))
	for _, perm := range permissionMap {
		permissions = append(permissions, perm)
	}

	return permissions, nil
}