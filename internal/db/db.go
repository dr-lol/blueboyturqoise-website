package db

import (
	"database/sql"
	"embed"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	_ "modernc.org/sqlite"
)

//go:embed migrations/*.sql
var migrations embed.FS

var DB *sql.DB

// DBPath returns the path to the database file
func DBPath() string {
	// Look for data directory relative to executable or current dir
	candidates := []string{
		"data/finance.db",
		"../data/finance.db",
		"../../data/finance.db",
	}

	for _, path := range candidates {
		dir := filepath.Dir(path)
		if _, err := os.Stat(dir); err == nil {
			return path
		}
	}

	return "data/finance.db"
}

// Init initializes the database connection and runs migrations
func Init() error {
	dbPath := DBPath()

	// Ensure data directory exists
	if err := os.MkdirAll(filepath.Dir(dbPath), 0755); err != nil {
		return fmt.Errorf("failed to create data directory: %w", err)
	}

	var err error
	DB, err = sql.Open("sqlite", dbPath+"?_foreign_keys=on")
	if err != nil {
		return fmt.Errorf("failed to open database: %w", err)
	}

	// Run migrations
	if err := runMigrations(); err != nil {
		return fmt.Errorf("failed to run migrations: %w", err)
	}

	return nil
}

func runMigrations() error {
	// Create migrations tracking table
	_, err := DB.Exec(`
		CREATE TABLE IF NOT EXISTS migrations (
			name TEXT PRIMARY KEY,
			applied_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)
	`)
	if err != nil {
		return err
	}

	// Get list of migration files
	entries, err := migrations.ReadDir("migrations")
	if err != nil {
		return err
	}

	for _, entry := range entries {
		if !strings.HasSuffix(entry.Name(), ".sql") {
			continue
		}

		// Check if already applied
		var count int
		err := DB.QueryRow("SELECT COUNT(*) FROM migrations WHERE name = ?", entry.Name()).Scan(&count)
		if err != nil {
			return err
		}
		if count > 0 {
			continue // Already applied
		}

		// Read and execute migration
		content, err := migrations.ReadFile("migrations/" + entry.Name())
		if err != nil {
			return err
		}

		_, err = DB.Exec(string(content))
		if err != nil {
			return fmt.Errorf("migration %s failed: %w", entry.Name(), err)
		}

		// Record migration
		_, err = DB.Exec("INSERT INTO migrations (name) VALUES (?)", entry.Name())
		if err != nil {
			return err
		}

		fmt.Printf("Applied migration: %s\n", entry.Name())
	}

	return nil
}

// Close closes the database connection
func Close() {
	if DB != nil {
		DB.Close()
	}
}
