package models

// Permission defines a specific action that can be performed.
// e.g., "users:create", "products:read", "admin:manage-roles"
type Permission struct {
	Base
	Name        string `gorm:"type:varchar(100);uniqueIndex;not null" json:"name"` // e.g., "users:read"
	Description string `gorm:"type:varchar(255)" json:"description"`

	// A permission can be part of many roles
	Roles []Role `gorm:"many2many:role_permissions;" json:"-"`
}
