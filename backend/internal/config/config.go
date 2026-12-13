// Package config loads application settings from environment variables.
package config

import (
	"errors"
	"os"
)

// Config holds all settings the API server needs.
type Config struct {
	DatabaseURL string // DATABASE_URL, required
	HTTPAddr    string // HTTP_ADDR, default ":8080"
}

// Load reads the configuration from the environment.
// It fails fast if a required variable is missing.
func Load() (Config, error) {
	cfg := Config{
		DatabaseURL: os.Getenv("DATABASE_URL"),
		HTTPAddr:    os.Getenv("HTTP_ADDR"),
	}
	if cfg.DatabaseURL == "" {
		return Config{}, errors.New("config: DATABASE_URL is required")
	}
	if cfg.HTTPAddr == "" {
		cfg.HTTPAddr = ":8080"
	}
	return cfg, nil
}
