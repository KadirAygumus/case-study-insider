// Package config reads the application settings from environment variables.
package config

import (
	"errors"
	"fmt"
	"os"
	"slices"
	"strconv"
)

const (
	defaultHTTPAddr     = ":8080"
	defaultLLMModel     = "claude-opus-5-6"
	defaultLLMEffort    = "medium"
	defaultMaxCounts    = 5
	defaultMaxQuestions = 2
)

var efforts = []string{"low", "medium", "high", "xhigh", "max"}

type Config struct {
	HTTPAddr    string
	DatabaseURL string

	// The app uses the mock LLM when the AI is off or there is no key.
	AIEnabled       bool
	AnthropicAPIKey string
	LLMModel        string
	LLMEffort       string

	// How often the LLM may count people for one request, and how many questions
	// it may ask about one campaign.
	MaxCounts    int
	MaxQuestions int
}

// Load returns an error when a required setting is missing, so a bad
// configuration stops the program at startup.
func Load() (Config, error) {
	cfg := Config{
		HTTPAddr:        os.Getenv("HTTP_ADDR"),
		DatabaseURL:     os.Getenv("DATABASE_URL"),
		AnthropicAPIKey: os.Getenv("ANTHROPIC_API_KEY"),
		LLMModel:        os.Getenv("LLM_MODEL"),
		LLMEffort:       os.Getenv("LLM_EFFORT"),
	}
	if cfg.HTTPAddr == "" {
		cfg.HTTPAddr = defaultHTTPAddr
	}
	if cfg.DatabaseURL == "" {
		return Config{}, errors.New("DATABASE_URL is not set")
	}
	switch enabled := os.Getenv("AI_ENABLED"); enabled {
	case "", "true":
		cfg.AIEnabled = true
	case "false":
	default:
		// Guessing could spend money.
		return Config{}, fmt.Errorf("AI_ENABLED must be true or false, not %q", enabled)
	}
	if cfg.LLMModel == "" {
		cfg.LLMModel = defaultLLMModel
	}
	if cfg.LLMEffort == "" {
		cfg.LLMEffort = defaultLLMEffort
	}
	if !slices.Contains(efforts, cfg.LLMEffort) {
		return Config{}, fmt.Errorf("LLM_EFFORT must be one of %v, not %q", efforts, cfg.LLMEffort)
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
