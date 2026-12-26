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
		want      Config
		wantErr   bool
	}{
		{name: "uses the default address", dbURL: dbURL, want: Config{HTTPAddr: ":8080", DatabaseURL: dbURL, MaxCounts: 5, MaxQuestions: 2}},
		{name: "uses the given address", addr: ":9000", dbURL: dbURL, want: Config{HTTPAddr: ":9000", DatabaseURL: dbURL, MaxCounts: 5, MaxQuestions: 2}},
		{name: "requires a database URL", wantErr: true},
		{name: "uses the given limits", dbURL: dbURL, counts: "8", questions: "0", want: Config{HTTPAddr: ":8080", DatabaseURL: dbURL, MaxCounts: 8, MaxQuestions: 0}},
		{name: "refuses a limit that is no number", dbURL: dbURL, counts: "many", wantErr: true},
		{name: "refuses a negative limit", dbURL: dbURL, questions: "-1", wantErr: true},
		{name: "refuses a huge limit", dbURL: dbURL, counts: "21", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("HTTP_ADDR", tt.addr)
			t.Setenv("DATABASE_URL", tt.dbURL)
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
