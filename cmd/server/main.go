package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/user/auth-service/internal/auth/infrastructure/api/handlers"
	"github.com/user/auth-service/pkg/config"
)

func main() {
	// Load environment variables
	if err := config.LoadEnv(); err != nil {
		log.Fatalf("Failed to load environment: %v", err)
	}

	// Initialize database
	db, err := config.NewDatabase()
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.Close()

	// Setup routes
	mux := http.NewServeMux()

	// Register endpoints
	handlers.RegisterAuthRoutes(mux)

	// Start server
	port := os.Getenv("SERVER_PORT")
	if port == "" {
		port = "8080"
	}

	fmt.Printf("Server starting on http://localhost:%s\n", port)
	if err := http.ListenAndServe(":"+port, mux); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}
