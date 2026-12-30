package config

import (
	"fmt"
	"os"
	"slices"
)

const (
	defaultModel        = "claude-opus-5-6"
	defaultEffort       = "medium"
	defaultMaxCounts    = 5
	defaultMaxQuestions = 2
	defaultScreenModel  = "claude-haiku-5-5"
)

// ScreenEffort is enough for a yes or no.
const ScreenEffort = "low"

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

	// A second, small model that looks for instructions to the AI in a request.
	ScreenEnabled bool
	ScreenModel   string
}

func LoadLLM() (LLM, error) {
	llm := LLM{
		APIKey:      os.Getenv("ANTHROPIC_API_KEY"),
		Model:       os.Getenv("LLM_MODEL"),
		Effort:      os.Getenv("LLM_EFFORT"),
		ScreenModel: os.Getenv("SCREEN_MODEL"),
	}
	var err error
	if llm.Enabled, err = isOn("AI_ENABLED"); err != nil {
		return LLM{}, err
	}
	if llm.ScreenEnabled, err = isOn("SCREEN_ENABLED"); err != nil {
		return LLM{}, err
	}
	if llm.ScreenModel == "" {
		llm.ScreenModel = defaultScreenModel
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
	if llm.MaxCounts, err = number("MAX_COUNTS", defaultMaxCounts, 0, 20); err != nil {
		return LLM{}, err
	}
	if llm.MaxQuestions, err = number("MAX_QUESTIONS", defaultMaxQuestions, 0, 20); err != nil {
		return LLM{}, err
	}
	return llm, nil
}

// isOn reads a switch that is on by default. It doesn't guess what a typo means,
// because that could spend money.
func isOn(name string) (bool, error) {
	switch value := os.Getenv(name); value {
	case "", "true":
		return true, nil
	case "false":
		return false, nil
	default:
		return false, fmt.Errorf("%s must be true or false, not %q", name, value)
	}
}
