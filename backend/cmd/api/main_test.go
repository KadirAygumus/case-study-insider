package main

import (
	"testing"

	"github.com/KadirAygumus/case-study-insider/backend/internal/ai/claude"
	"github.com/KadirAygumus/case-study-insider/backend/internal/ai/mock"
	"github.com/KadirAygumus/case-study-insider/backend/internal/config"
)

// A wrong choice would spend money.
func TestChooseScreener(t *testing.T) {
	settings := config.LLM{Enabled: true, APIKey: "key", Model: "big", ScreenEnabled: true, ScreenModel: "small"}

	if got, ok := chooseScreener(settings).(*claude.LLM); !ok || got.Name() != "small" {
		t.Errorf("screener = %v, want Claude with the small model", got)
	}

	off := settings
	off.ScreenEnabled = false
	if got := chooseScreener(off); got != nil {
		t.Errorf("screener = %v although it is off", got)
	}

	noAI, noKey := settings, settings
	noAI.Enabled, noKey.APIKey = false, ""
	for _, free := range []config.LLM{noAI, noKey} {
		if got, ok := chooseScreener(free).(mock.LLM); !ok {
			t.Errorf("screener = %v, want the mock", got)
		}
	}
}
