package mockprovider

import "testing"

func TestLoadConfig(t *testing.T) {
	defaults := Rates{Error: 2, Drop: 1, Reject: 1, Slow: 5, RateLimit: 0.5}
	tests := []struct {
		name    string
		env     map[string]string
		want    Rates
		wantErr bool
	}{
		{"defaults", nil, defaults, false},
		{"every rate can be changed", map[string]string{
			"MOCK_ERROR_PERCENT": "10", "MOCK_DROP_PERCENT": "0", "MOCK_REJECT_PERCENT": "3",
			"MOCK_SLOW_PERCENT": "4", "MOCK_RATE_LIMIT_PERCENT": "0.1",
		}, Rates{Error: 10, Drop: 0, Reject: 3, Slow: 4, RateLimit: 0.1}, false},
		{"no number", map[string]string{"MOCK_ERROR_PERCENT": "often"}, Rates{}, true},
		{"not a number", map[string]string{"MOCK_ERROR_PERCENT": "NaN"}, Rates{}, true},
		{"negative", map[string]string{"MOCK_DROP_PERCENT": "-1"}, Rates{}, true},
		{"more than 100 together", map[string]string{"MOCK_ERROR_PERCENT": "60", "MOCK_SLOW_PERCENT": "60"}, Rates{}, true},
		{"no database", map[string]string{"DATABASE_URL": ""}, Rates{}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, name := range []string{"HTTP_ADDR", "MOCK_ERROR_PERCENT", "MOCK_DROP_PERCENT",
				"MOCK_REJECT_PERCENT", "MOCK_SLOW_PERCENT", "MOCK_RATE_LIMIT_PERCENT"} {
				t.Setenv(name, "")
			}
			t.Setenv("DATABASE_URL", "postgres://localhost/composer")
			for name, value := range tt.env {
				t.Setenv(name, value)
			}

			got, err := LoadConfig()
			if (err != nil) != tt.wantErr {
				t.Fatalf("LoadConfig() error = %v, wantErr %v", err, tt.wantErr)
			}
			if got.Rates != tt.want {
				t.Errorf("rates = %+v, want %+v", got.Rates, tt.want)
			}
			if err == nil && got.HTTPAddr != ":8081" {
				t.Errorf("address = %q, want :8081", got.HTTPAddr)
			}
		})
	}
}
