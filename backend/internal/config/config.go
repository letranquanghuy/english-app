// Package config loads application settings from environment variables.
package config

import (
	"fmt"
	"os"
)

// Config holds all settings the API server needs.
type Config struct {
	DatabaseURL string // DATABASE_URL, required
	HTTPAddr    string // HTTP_ADDR, default ":8080"

	GoogleClientID     string // GOOGLE_CLIENT_ID, required
	GoogleClientSecret string // GOOGLE_CLIENT_SECRET, required
	// GoogleRedirectURL is this API's OAuth callback, exactly as registered
	// in the Google Cloud console. GOOGLE_REDIRECT_URL, required.
	GoogleRedirectURL string
	// AppURL is the web app; users land here after signing in. APP_URL, required.
	AppURL string
}

// Load reads the configuration from the environment.
// It fails fast if a required variable is missing.
func Load() (Config, error) {
	cfg := Config{
		DatabaseURL:        os.Getenv("DATABASE_URL"),
		HTTPAddr:           os.Getenv("HTTP_ADDR"),
		GoogleClientID:     os.Getenv("GOOGLE_CLIENT_ID"),
		GoogleClientSecret: os.Getenv("GOOGLE_CLIENT_SECRET"),
		GoogleRedirectURL:  os.Getenv("GOOGLE_REDIRECT_URL"),
		AppURL:             os.Getenv("APP_URL"),
	}
	required := []struct{ name, value string }{
		{"DATABASE_URL", cfg.DatabaseURL},
		{"GOOGLE_CLIENT_ID", cfg.GoogleClientID},
		{"GOOGLE_CLIENT_SECRET", cfg.GoogleClientSecret},
		{"GOOGLE_REDIRECT_URL", cfg.GoogleRedirectURL},
		{"APP_URL", cfg.AppURL},
	}
	for _, v := range required {
		if v.value == "" {
			return Config{}, fmt.Errorf("config: %s is required", v.name)
		}
	}
	if cfg.HTTPAddr == "" {
		cfg.HTTPAddr = ":8080"
	}
	return cfg, nil
}
