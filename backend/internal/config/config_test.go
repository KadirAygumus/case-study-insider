package config

import "testing"

func TestLoad(t *testing.T) {
	const dbURL = "postgres://localhost/composer"

	tests := []struct {
		name    string
		addr    string
		dbURL   string
		want    Config
		wantErr bool
	}{
		{name: "uses the default address", dbURL: dbURL, want: Config{HTTPAddr: ":8080", DatabaseURL: dbURL}},
		{name: "uses the given address", addr: ":9000", dbURL: dbURL, want: Config{HTTPAddr: ":9000", DatabaseURL: dbURL}},
		{name: "requires a database URL", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("HTTP_ADDR", tt.addr)
			t.Setenv("DATABASE_URL", tt.dbURL)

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
