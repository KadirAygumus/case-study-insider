package config

import "testing"

func TestDatabaseURL(t *testing.T) {
	const url = "postgres://localhost/composer"
	t.Setenv("DATABASE_URL", url)
	// A mistake in the LLM settings must not stop a program that has no LLM.
	t.Setenv("LLM_EFFORT", "huge")
	if got, err := DatabaseURL(); err != nil || got != url {
		t.Errorf("DatabaseURL() = %q, %v, want %q", got, err, url)
	}

	t.Setenv("DATABASE_URL", "")
	if got, err := DatabaseURL(); err == nil {
		t.Errorf("DatabaseURL() = %q without the setting, want an error", got)
	}
}

func TestHTTPAddr(t *testing.T) {
	for given, want := range map[string]string{"": ":8080", ":9000": ":9000"} {
		t.Setenv("HTTP_ADDR", given)
		if got := HTTPAddr(); got != want {
			t.Errorf("HTTPAddr() with %q = %q, want %q", given, got, want)
		}
	}
}
