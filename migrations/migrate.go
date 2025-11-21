package migrations

import (
	"log"
	"my-monolith/internal/models" // Import all our models

	"gorm.io/gorm"
)

// RunMigrations will automatically migrate all GORM models
// to create or update the database schema.
func RunMigrations(db *gorm.DB) error {
	log.Println("Running database migrations...")

	// GORM's AutoMigrate will create tables, missing columns,
	// and missing indexes. It will NOT delete unused columns
	// or change existing column types.
	err := db.AutoMigrate(
		&models.User{},       // from internal/models/user.go
		&models.Role{},       // from internal/models/role.go
		&models.Permission{}, // from internal/models/permission.go
		&models.GuestSession{},
	)

	if err != nil {
		return err
	}

	log.Println("Database migrations completed successfully.")
	return nil
}
