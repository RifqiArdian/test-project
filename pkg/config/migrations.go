package migrations

import (
	"database/sql"
	"fmt"
	"io/ioutil"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Migration represents a database migration
type Migration struct {
	Version string
	Up      string
	Down    string
}

// RunMigrations runs all pending migrations
func RunMigrations(db *sql.DB, migrationsDir string) error {
	// Create migrations table if it doesn't exist
	_, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version VARCHAR(255) PRIMARY KEY,
			applied_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)
	`)
	if err != nil {
		return fmt.Errorf("failed to create migrations table: %w", err)
	}

	// Read all migration files
	files, err := ioutil.ReadDir(migrationsDir)
	if err != nil {
		return fmt.Errorf("failed to read migrations directory: %w", err)
	}

	// Get list of applied migrations
	appliedMigrations, err := getAppliedMigrations(db)
	if err != nil {
		return fmt.Errorf("failed to get applied migrations: %w", err)
	}

	// Parse migration files and run pending ones
	migrations := parseMigrations(files, migrationsDir)
	sort.Slice(migrations, func(i, j int) bool {
		return migrations[i].Version < migrations[j].Version
	})

	for _, migration := range migrations {
		if !appliedMigrations[migration.Version] {
			fmt.Printf("Running migration: %s\n", migration.Version)
			err = runMigration(db, migration)
			if err != nil {
				return fmt.Errorf("failed to run migration %s: %w", migration.Version, err)
			}
		}
	}

	return nil
}

// RollbackMigration rolls back the last migration
func RollbackMigration(db *sql.DB, migrationsDir string) error {
	// Get the last applied migration
	var version string
	err := db.QueryRow(`
		SELECT version FROM schema_migrations 
		ORDER BY version DESC 
		LIMIT 1
	`).Scan(&version)
	if err != nil {
		return fmt.Errorf("failed to get last migration: %w", err)
	}

	// Read migration file
	files, err := ioutil.ReadDir(migrationsDir)
	if err != nil {
		return fmt.Errorf("failed to read migrations directory: %w", err)
	}

	migrations := parseMigrations(files, migrationsDir)
	var targetMigration *Migration
	for _, m := range migrations {
		if m.Version == version {
			targetMigration = &m
			break
		}
	}

	if targetMigration == nil {
		return fmt.Errorf("migration %s not found", version)
	}

	// Run down migration
	fmt.Printf("Rolling back migration: %s\n", version)
	_, err = db.Exec(targetMigration.Down)
	if err != nil {
		return fmt.Errorf("failed to rollback migration: %w", err)
	}

	// Delete from schema_migrations
	_, err = db.Exec("DELETE FROM schema_migrations WHERE version = $1", version)
	if err != nil {
		return fmt.Errorf("failed to delete migration record: %w", err)
	}

	return nil
}

// Helper functions

func runMigration(db *sql.DB, migration Migration) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}

	_, err = tx.Exec(migration.Up)
	if err != nil {
		tx.Rollback()
		return err
	}

	_, err = tx.Exec("INSERT INTO schema_migrations (version) VALUES ($1)", migration.Version)
	if err != nil {
		tx.Rollback()
		return err
	}

	return tx.Commit()
}

func getAppliedMigrations(db *sql.DB) (map[string]bool, error) {
	applied := make(map[string]bool)
	rows, err := db.Query("SELECT version FROM schema_migrations")
	if err != nil {
		return applied, err
	}
	defer rows.Close()

	for rows.Next() {
		var version string
		if err := rows.Scan(&version); err != nil {
			return applied, err
		}
		applied[version] = true
	}

	return applied, rows.Err()
}

func parseMigrations(files []os.FileInfo, dir string) []Migration {
	migrations := []Migration{}
	migrationMap := make(map[string]*Migration)

	for _, f := range files {
		if f.IsDir() {
			continue
		}

		filename := f.Name()
		if !strings.Contains(filename, ".sql") {
			continue
		}

		parts := strings.Split(filename, "_")
		if len(parts) < 2 {
			continue
		}

		version := parts[0]
		direction := strings.TrimSuffix(parts[len(parts)-1], ".sql")

		if migrationMap[version] == nil {
			migrationMap[version] = &Migration{Version: version}
		}

		content, _ := ioutil.ReadFile(filepath.Join(dir, filename))

		if direction == "up" {
			migrationMap[version].Up = string(content)
		} else if direction == "down" {
			migrationMap[version].Down = string(content)
		}
	}

	for _, m := range migrationMap {
		if m.Up != "" && m.Down != "" {
			migrations = append(migrations, *m)
		}
	}

	return migrations
}
