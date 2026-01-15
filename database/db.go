package database

import (
	"database/sql"
	"fmt"

	_ "github.com/lib/pq"
	"github.com/getstream/freelance-marketplace/config"
)

func NewDB(cfg *config.Config) (*sql.DB, error) {
	db, err := sql.Open("postgres", cfg.Database.DSN())
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return db, nil
}

func Migrate(db *sql.DB, schemaPath string) error {
	// In production, use a proper migration tool like golang-migrate
	// For now, we'll load the schema from the SQL file
	// This is a simplified version - in production, use proper migrations
	return nil
}
