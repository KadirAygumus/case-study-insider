// Package config reads the settings of the app from environment variables. Each
// program loads only the ones it uses. A wrong setting stops the program when it
// starts.
package config

import (
	"errors"
	"os"
)

// DatabaseURL has no default, because guessing could change the wrong database.
func DatabaseURL() (string, error) {
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		return "", errors.New("DATABASE_URL is not set")
	}
	return url, nil
}

// HTTPAddr is where the API listens.
func HTTPAddr() string {
	if addr := os.Getenv("HTTP_ADDR"); addr != "" {
		return addr
	}
	return ":8080"
}
