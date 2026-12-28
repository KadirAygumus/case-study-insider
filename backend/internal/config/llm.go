package config

import (
	"fmt"
	"os"
	"slices"
	"strconv"
)

const (
	defaultModel        = "claude-opus-5-6"
	defaultEffort       = "medium"
	defaultMaxCounts    = 5
	defaultMaxQuestions = 2
)

var efforts = []string{"low", "medium", "high", "xhigh", "max"}

type LLM struct {
	// The app uses the mock LLM when the AI is off or there is no key.
	Enabled bool
	APIKey  string
	Model   string
	Effort  string

	// How often the LLM may count people for one request, and how many questions
	// it may ask about one campaign.
	MaxCounts    int
	MaxQuestions int
}

func LoadLLM() (LLM, error) {
	llm := LLM{
		APIKey: os.Getenv("ANTHROPIC_API_KEY"),
		Model:  os.Getenv("LLM_MODEL"),
		Effort: os.Getenv("LLM_EFFORT"),
	}
	switch enabled := os.Getenv("AI_ENABLED"); enabled {
	case "", "true":
		llm.Enabled = true
	case "false":
	default:
		// Guessing could spend money.
		return LLM{}, fmt.Errorf("AI_ENABLED must be true or false, not %q", enabled)
	}
	if llm.Model == "" {
		llm.Model = defaultModel
	}
	if llm.Effort == "" {
		llm.Effort = defaultEffort
	}
	if !slices.Contains(efforts, llm.Effort) {
		return LLM{}, fmt.Errorf("LLM_EFFORT must be one of %v, not %q", efforts, llm.Effort)
	}
	var err error
	if llm.MaxCounts, err = number("MAX_COUNTS", defaultMaxCounts); err != nil {
		return LLM{}, err
	}
	if llm.MaxQuestions, err = number("MAX_QUESTIONS", defaultMaxQuestions); err != nil {
		return LLM{}, err
	}
	return llm, nil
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
