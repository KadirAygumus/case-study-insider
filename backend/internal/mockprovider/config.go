package mockprovider

import (
	"errors"
	"fmt"
	"os"
	"strconv"
)

// Config has its own settings, so the app and the provider share no code for them.
type Config struct {
	HTTPAddr    string
	DatabaseURL string
	Rates       Rates
}

func LoadConfig() (Config, error) {
	cfg := Config{HTTPAddr: os.Getenv("HTTP_ADDR"), DatabaseURL: os.Getenv("DATABASE_URL")}
	if cfg.HTTPAddr == "" {
		cfg.HTTPAddr = ":8081"
	}
	if cfg.DatabaseURL == "" {
		return Config{}, errors.New("DATABASE_URL is not set")
	}

	var total float64
	for _, rate := range []struct {
		name     string
		fallback float64
		value    *float64
	}{
		{"MOCK_ERROR_PERCENT", 2, &cfg.Rates.Error},
		{"MOCK_DROP_PERCENT", 1, &cfg.Rates.Drop},
		{"MOCK_REJECT_PERCENT", 1, &cfg.Rates.Reject},
		{"MOCK_SLOW_PERCENT", 5, &cfg.Rates.Slow},
		{"MOCK_RATE_LIMIT_PERCENT", 0.5, &cfg.Rates.RateLimit},
	} {
		*rate.value = rate.fallback
		if text := os.Getenv(rate.name); text != "" {
			percent, err := strconv.ParseFloat(text, 64)
			// Written this way round so that "NaN" is refused too.
			if err != nil || !(percent >= 0 && percent <= 100) {
				return Config{}, fmt.Errorf("%s must be a number from 0 to 100, not %q", rate.name, text)
			}
			*rate.value = percent
		}
		total += *rate.value
	}
	if total > 100 {
		return Config{}, fmt.Errorf("the MOCK_..._PERCENT settings add up to %v, at most 100 is possible", total)
	}
	return cfg, nil
}
