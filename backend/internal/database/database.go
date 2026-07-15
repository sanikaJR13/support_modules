package database

import (
	"fmt"
	"log"
	"os"
	"path/filepath"

	"backend/internal/config"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func InitDB(cfg *config.Config) (*gorm.DB, error) {
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=%s TimeZone=Asia/Kolkata",
		cfg.DBHost, cfg.DBUser, cfg.DBPassword, cfg.DBName, cfg.DBPort, cfg.DBSSLMode)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	log.Println("Database connection established successfully")
	DB = db

	// Run migrations
	if err := RunMigrations(db); err != nil {
		return nil, fmt.Errorf("failed to run migrations: %w", err)
	}

	return db, nil
}

func RunMigrations(db *gorm.DB) error {
	log.Println("Running database migrations...")

	// Locate the migration file
	migrationFilePaths := []string{
		"db/migrations/000001_init_schema.up.sql",
		"../db/migrations/000001_init_schema.up.sql",
		"../../db/migrations/000001_init_schema.up.sql",
		"backend/db/migrations/000001_init_schema.up.sql",
	}

	var content []byte
	var err error
	var foundPath string

	for _, path := range migrationFilePaths {
		absPath, _ := filepath.Abs(path)
		content, err = os.ReadFile(absPath)
		if err == nil {
			foundPath = absPath
			break
		}
	}

	if err != nil {
		return fmt.Errorf("could not find migration file: %w", err)
	}

	log.Printf("Executing migration file: %s", foundPath)

	// Execute migration SQL commands
	tx := db.Begin()
	if tx.Error != nil {
		return tx.Error
	}

	if err := tx.Exec(string(content)).Error; err != nil {
		tx.Rollback()
		return fmt.Errorf("migration execution failed: %w", err)
	}

	return tx.Commit().Error
}
