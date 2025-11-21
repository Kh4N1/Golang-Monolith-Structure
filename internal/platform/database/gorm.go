package database

import (
	"fmt"
	"log"
	"my-monolith/internal/platform/config"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// NewGormDB creates and returns a new GORM database connection
func NewGormDB(cfg *config.Config) (*gorm.DB, error) {
	// Data Source Name (DSN)
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%d sslmode=%s",
		cfg.Database.Host,
		cfg.Database.User,
		cfg.Database.Password,
		cfg.Database.DBName,
		cfg.Database.Port,
		cfg.Database.SSLMode,
	)

	// Determine log level for GORM
	gormLogLevel := logger.Silent
	if cfg.Logger.Level == "debug" {
		gormLogLevel = logger.Info
	}

	// Open connection
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(gormLogLevel),
	})

	if err != nil {
		return nil, err
	}

	log.Println("PostgreSQL connection established successfully.")
	return db, nil
}
