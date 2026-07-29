package config

import (
	"log/slog"
	"os"

	"github.com/joho/godotenv"
)

// Config holds all application configuration.
type Config struct {
	DatabaseURL string
}

// Load reads configuration from environment variables.
func Load() (Config, error) {
	err := godotenv.Load()
	if err != nil {
		return Config{}, err
	}

	dbURL := os.Getenv("DATABASE_URL")

	if dbURL == "" {
		slog.Error("DATABASE_URL is not set")
	}

	return Config{
		DatabaseURL: dbURL,
	}, nil
}
