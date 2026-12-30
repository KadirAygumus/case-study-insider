package config

import "testing"

func TestLoadLLM(t *testing.T) {
	defaults := LLM{Enabled: true, Model: "claude-opus-5-6", Effort: "medium", MaxCounts: 5, MaxQuestions: 2,
		ScreenEnabled: true, ScreenModel: "claude-haiku-5-5"}
	tests := []struct {
		name    string
		env     map[string]string
		want    LLM
		wantErr bool
	}{
		{name: "needs no settings", want: defaults},
		{name: "keeps the AI on", env: map[string]string{"AI_ENABLED": "true"}, want: defaults},
		{name: "uses every given setting",
			env: map[string]string{"AI_ENABLED": "false", "ANTHROPIC_API_KEY": "key", "LLM_MODEL": "claude-sonnet-5-6",
				"LLM_EFFORT": "high", "MAX_COUNTS": "8", "MAX_QUESTIONS": "0", "SCREEN_ENABLED": "false", "SCREEN_MODEL": "claude-sonnet-5-6"},
			want: LLM{Enabled: false, APIKey: "key", Model: "claude-sonnet-5-6", Effort: "high", MaxCounts: 8, MaxQuestions: 0,
				ScreenModel: "claude-sonnet-5-6"}},
		{name: "refuses an unclear AI switch", env: map[string]string{"AI_ENABLED": "flase"}, wantErr: true},
		{name: "refuses an unclear screen switch", env: map[string]string{"SCREEN_ENABLED": "no"}, wantErr: true},
		{name: "refuses an unknown effort", env: map[string]string{"LLM_EFFORT": "huge"}, wantErr: true},
		{name: "refuses a limit that is no number", env: map[string]string{"MAX_COUNTS": "many"}, wantErr: true},
		{name: "refuses a negative limit", env: map[string]string{"MAX_QUESTIONS": "-1"}, wantErr: true},
		{name: "refuses a huge limit", env: map[string]string{"MAX_COUNTS": "21"}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// DATABASE_URL is missing on purpose: eval has no database.
			for _, name := range []string{"DATABASE_URL", "AI_ENABLED", "ANTHROPIC_API_KEY", "LLM_MODEL",
				"LLM_EFFORT", "MAX_COUNTS", "MAX_QUESTIONS", "SCREEN_ENABLED", "SCREEN_MODEL"} {
				t.Setenv(name, tt.env[name])
			}

			got, err := LoadLLM()
			if (err != nil) != tt.wantErr {
				t.Fatalf("LoadLLM() error = %v, wantErr %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("LoadLLM() = %+v, want %+v", got, tt.want)
			}
		})
	}
}
