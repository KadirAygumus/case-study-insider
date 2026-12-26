// Package config reads the application settings from environment variables.
package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
)

const (
	defaultHTTPAddr     = ":8080"
	defaultMaxCounts    = 5
	defaultMaxQuestions = 2
)

type Config struct {
	HTTPAddr    string
	DatabaseURL string

	// How often the LLM may count people for one request, and how many questions
	// it may ask about one campaign.
	MaxCounts    int
	MaxQuestions int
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
	var err error
	if cfg.MaxCounts, err = number("MAX_COUNTS", defaultMaxCounts); err != nil {
		return Config{}, err
	}
	if cfg.MaxQuestions, err = number("MAX_QUESTIONS", defaultMaxQuestions); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func number(name string, fallback int) (int, error) {
	text := os.Getenv(name)
	if text == "" {
		return fallback, nil
	}
	value, err := strconv.Atoi(text)
	if err != nil || value < 0 || value > 20 {
		return 0, fmt.Errorf("%s must be a number from 0 to 20, not %q", name, text)
	}
	return value, nil
}
