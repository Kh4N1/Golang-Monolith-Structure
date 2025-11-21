package models

//  import "github.com/google/uuid"

// User represents a user in our system.
// The authentication is handled by Keycloak, so this table stores
// our *internal* user representation, linked via the Keycloak UUID.
type User struct {
	Base
	KeycloakID string `gorm:"type:varchar(100);uniqueIndex;not null" json:"-"` // UUID from Keycloak
	Email      string `gorm:"type:varchar(255);uniqueIndex;not null" json:"email"`
	FirstName  string `gorm:"type:varchar(100)" json:"first_name"`
	LastName   string `gorm:"type:varchar(100)" json:"last_name"`
	AvatarURL  string `gorm:"type:varchar(512)" json:"avatar_url"`

	// A user can have multiple roles
	Roles []Role `gorm:"many2many:user_roles;" json:"roles"`
}

// UserProfile defines the fields a user can update on their own profile.
type UserProfile struct {
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	AvatarURL string `json:"avatar_url"` // Maybe they can upload a new avatar
}