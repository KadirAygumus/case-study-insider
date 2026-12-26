package config

import "testing"

func TestLoad(t *testing.T) {
	const dbURL = "postgres://localhost/composer"

	tests := []struct {
		name      string
		addr      string
		dbURL     string
		counts    string
		questions string
		ai        string
		key       string
		model     string
		effort    string
		want      Config
		wantErr   bool
	}{
		{name: "uses the default address", dbURL: dbURL, want: Config{HTTPAddr: ":8080", DatabaseURL: dbURL, AIEnabled: true, LLMModel: "claude-opus-5-6", LLMEffort: "medium", MaxCounts: 5, MaxQuestions: 2}},
		{name: "uses the given address", addr: ":9000", dbURL: dbURL, want: Config{HTTPAddr: ":9000", DatabaseURL: dbURL, AIEnabled: true, LLMModel: "claude-opus-5-6", LLMEffort: "medium", MaxCounts: 5, MaxQuestions: 2}},
		{name: "requires a database URL", wantErr: true},
		{name: "uses the given limits", dbURL: dbURL, counts: "8", questions: "0", want: Config{HTTPAddr: ":8080", DatabaseURL: dbURL, AIEnabled: true, LLMModel: "claude-opus-5-6", LLMEffort: "medium", MaxCounts: 8, MaxQuestions: 0}},
		{name: "uses the given model", dbURL: dbURL, key: "key", model: "claude-sonnet-5-6", effort: "high", want: Config{HTTPAddr: ":8080", DatabaseURL: dbURL, AnthropicAPIKey: "key", AIEnabled: true, LLMModel: "claude-sonnet-5-6", LLMEffort: "high", MaxCounts: 5, MaxQuestions: 2}},
		{name: "keeps the AI on", dbURL: dbURL, ai: "true", want: Config{HTTPAddr: ":8080", DatabaseURL: dbURL, AIEnabled: true, LLMModel: "claude-opus-5-6", LLMEffort: "medium", MaxCounts: 5, MaxQuestions: 2}},
		{name: "turns the AI off", dbURL: dbURL, ai: "false", key: "key", want: Config{HTTPAddr: ":8080", DatabaseURL: dbURL, AIEnabled: false, AnthropicAPIKey: "key", LLMModel: "claude-opus-5-6", LLMEffort: "medium", MaxCounts: 5, MaxQuestions: 2}},
		{name: "refuses an unclear AI switch", dbURL: dbURL, ai: "flase", wantErr: true},
		{name: "refuses an unknown effort", dbURL: dbURL, effort: "huge", wantErr: true},
		{name: "refuses a limit that is no number", dbURL: dbURL, counts: "many", wantErr: true},
		{name: "refuses a negative limit", dbURL: dbURL, questions: "-1", wantErr: true},
		{name: "refuses a huge limit", dbURL: dbURL, counts: "21", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("HTTP_ADDR", tt.addr)
			t.Setenv("DATABASE_URL", tt.dbURL)
			t.Setenv("AI_ENABLED", tt.ai)
			t.Setenv("ANTHROPIC_API_KEY", tt.key)
			t.Setenv("LLM_MODEL", tt.model)
			t.Setenv("LLM_EFFORT", tt.effort)
			t.Setenv("MAX_COUNTS", tt.counts)
			t.Setenv("MAX_QUESTIONS", tt.questions)

			got, err := Load()
			if (err != nil) != tt.wantErr {
				t.Fatalf("Load() error = %v, wantErr %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("Load() = %+v, want %+v", got, tt.want)
			}
		})
	}
}
