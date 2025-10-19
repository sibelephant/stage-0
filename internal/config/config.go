package config

import "os"

// Config holds the application configuration
type Config struct {
	Port      string
	UserEmail string
	UserName  string
	GinMode   string
}

// Load reads configuration from environment variables
func Load() *Config {
	return &Config{
		Port:      getEnv("PORT", "8080"),
		UserEmail: getEnv("USER_EMAIL", "your-email@example.com"),
		UserName:  getEnv("USER_NAME", "Your Full Name"),
		GinMode:   getEnv("GIN_MODE", "release"),
	}
}

// getEnv retrieves an environment variable or returns a default value
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
