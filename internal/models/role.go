package models

// Role defines a user role (e.g., "admin", "user", "manager").
type Role struct {
	Base
	Name        string `gorm:"type:varchar(50);uniqueIndex;not null" json:"name"`
	Description string `gorm:"type:varchar(255)" json:"description"`

	// A role has many permissions
	Permissions []Permission `gorm:"many2many:role_permissions;" json:"permissions"`

	// A role has many users
	Users []User `gorm:"many2many:user_roles;" json:"-"`
}
