package config

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"time"

	_ "github.com/lib/pq"
)

// DatabaseConfig holds database configuration
type DatabaseConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	DBName   string
	SSLMode  string
}

// NewDatabaseConfig creates a new database configuration from environment
func NewDatabaseConfig() *DatabaseConfig {
	return &DatabaseConfig{
		Host:     getEnv("DB_HOST", "localhost"),
		Port:     getEnv("DB_PORT", "5432"),
		User:     getEnv("DB_USER", "postgres"),
		Password: getEnv("DB_PASSWORD", "postgres"),
		DBName:   getEnv("DB_NAME", "auth_db"),
		SSLMode:  getEnv("DB_SSL_MODE", "disable"),
	}
}

// GetConnectionString returns the PostgreSQL connection string
func (dc *DatabaseConfig) GetConnectionString() string {
	return fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		dc.Host, dc.Port, dc.User, dc.Password, dc.DBName, dc.SSLMode,
	)
}

// NewDatabase creates and returns a database connection pool with retry logic
func NewDatabase() (*sql.DB, error) {
	config := NewDatabaseConfig()
	return NewDatabaseWithConfig(config)
}

// NewDatabaseWithConfig creates a database connection with the given config
func NewDatabaseWithConfig(config *DatabaseConfig) (*sql.DB, error) {
	connStr := config.GetConnectionString()

	// Retry logic for connection
	var db *sql.DB
	var err error
	maxRetries := 3
	retryDelay := 2 * time.Second

	for attempt := 1; attempt <= maxRetries; attempt++ {
		db, err = sql.Open("postgres", connStr)
		if err != nil {
			if attempt == maxRetries {
				return nil, fmt.Errorf("failed to open database after %d attempts: %w", maxRetries, err)
			}
			time.Sleep(retryDelay)
			continue
		}

		// Test connection
		err = db.Ping()
		if err != nil {
			if attempt == maxRetries {
				db.Close()
				return nil, fmt.Errorf("failed to ping database after %d attempts: %w", maxRetries, err)
			}
			db.Close()
			time.Sleep(retryDelay)
			continue
		}

		break
	}

	// Configure connection pool
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)
	db.SetConnMaxIdleTime(10 * time.Minute)

	// Verify connection is working
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("database ping failed: %w", err)
	}

	return db, nil
}

// LoadEnv loads environment variables from .env file
func LoadEnv() error {
	// Check if .env file exists
	if _, err := os.Stat(".env"); err == nil {
		// TODO: Use github.com/joho/godotenv to load from .env file
		// Example: return godotenv.Load()
		return nil
	}
	return nil
}

// getEnv retrieves environment variable or returns default
func getEnv(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}

