package main

import (
	"fmt"
	"os"

	"stage-0/internal/config"
	"stage-0/internal/router"
)

func main() {
	// Load configuration
	cfg := config.Load()

	// Setup router with all routes and middleware
	r := router.Setup(cfg)

	// Log startup information
	fmt.Printf("Starting server on port %s...\n", cfg.Port)
	fmt.Printf("Access the profile endpoint at: http://localhost:%s/me\n", cfg.Port)

	// Start the server
	if err := r.Run(":" + cfg.Port); err != nil {
		fmt.Printf("Failed to start server: %v\n", err)
		os.Exit(1)
	}
}
