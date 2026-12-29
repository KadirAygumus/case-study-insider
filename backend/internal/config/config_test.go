package config

import (
	"strings"
	"testing"
)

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

func TestProviderURLs(t *testing.T) {
	const other = "http://other.example.com"
	for _, tt := range []struct {
		setting, otherSetting string
		read                  func() (string, error)
	}{
		{"SMS_PROVIDER_URL", "EMAIL_PROVIDER_URL", SMSProviderURL},
		{"EMAIL_PROVIDER_URL", "SMS_PROVIDER_URL", EmailProviderURL},
	} {
		t.Setenv(tt.otherSetting, other)
		for given, valid := range map[string]bool{
			"http://mock-provider:8081": true,
			"https://sms.example.com":   true,
			"":                          false,
			"mock-provider:8081":        false,
			"http://":                   false,
		} {
			t.Setenv(tt.setting, given)
			got, err := tt.read()
			if (err == nil) != valid || (valid && got != given) {
				t.Errorf("%s = %q gives %q, %v", tt.setting, given, got, err)
			}
			if err != nil && !strings.Contains(err.Error(), tt.setting) {
				t.Errorf("the error %q doesn't name %s", err, tt.setting)
			}
		}
	}
}

func TestSpeeds(t *testing.T) {
	for _, tt := range []struct {
		setting, otherSetting string
		read                  func() (int, error)
	}{
		{"SMS_PER_SECOND", "EMAIL_PER_SECOND", SMSPerSecond},
		{"EMAIL_PER_SECOND", "SMS_PER_SECOND", EmailPerSecond},
	} {
		t.Setenv(tt.otherSetting, "7")
		for given, want := range map[string]int{"": 95, "5": 5, "1000": 1000} {
			t.Setenv(tt.setting, given)
			if got, err := tt.read(); err != nil || got != want {
				t.Errorf("%s = %q gives %d, %v, want %d", tt.setting, given, got, err, want)
			}
		}
		// 0 would mean waiting forever between two messages.
		for _, wrong := range []string{"0", "-1", "1001", "fast"} {
			t.Setenv(tt.setting, wrong)
			if got, err := tt.read(); err == nil || !strings.Contains(err.Error(), tt.setting) {
				t.Errorf("%s = %q gives %d, %v, want an error that names it", tt.setting, wrong, got, err)
			}
		}
	}
}
