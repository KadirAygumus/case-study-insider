// Package config reads the application settings from environment variables.
package config

import (
	"errors"
	"os"
)

const defaultHTTPAddr = ":8080"

type Config struct {
	HTTPAddr    string
	DatabaseURL string
}

// Load returns an error when a required setting is missing, so a bad
// configuration stops the program at startup.
func Load() (Config, error) {
	cfg := Config{
		HTTPAddr:    os.Getenv("HTTP_ADDR"),
		DatabaseURL: os.Getenv("DATABASE_URL"),
	}
	if cfg.HTTPAddr == "" {
		cfg.HTTPAddr = defaultHTTPAddr
	}
	if cfg.DatabaseURL == "" {
		return Config{}, errors.New("DATABASE_URL is not set")
	}
	return cfg, nil
}
