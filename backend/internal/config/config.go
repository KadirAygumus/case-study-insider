// Package config reads the settings of the app from environment variables. Each
// program loads only the ones it uses. A wrong setting stops the program when it
// starts.
package config

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"strconv"
)

// DatabaseURL has no default, because guessing could change the wrong database.
func DatabaseURL() (string, error) {
	address := os.Getenv("DATABASE_URL")
	if address == "" {
		return "", errors.New("DATABASE_URL is not set")
	}
	return address, nil
}

// HTTPAddr is where the API listens.
func HTTPAddr() string {
	if addr := os.Getenv("HTTP_ADDR"); addr != "" {
		return addr
	}
	return ":8080"
}

// SMSProviderURL is the address of the company that delivers SMS.
func SMSProviderURL() (string, error) {
	return providerURL("SMS_PROVIDER_URL")
}

// EmailProviderURL is the address of the company that delivers email. It can be the
// same one.
func EmailProviderURL() (string, error) {
	return providerURL("EMAIL_PROVIDER_URL")
}

func providerURL(setting string) (string, error) {
	text := os.Getenv(setting)
	address, err := url.Parse(text)
	if err != nil || (address.Scheme != "http" && address.Scheme != "https") || address.Host == "" {
		return "", fmt.Errorf("%s must be an address such as http://mock-provider:8081, not %q", setting, text)
	}
	return text, nil
}

// The provider allows 100. At exactly that speed small delays cause 429s, and each
// one pauses the channel, which takes about twice as long.
const defaultPerSecond = 95

// SMSPerSecond is how many SMS all workers together may send in a second. Every
// worker needs the same value.
func SMSPerSecond() (int, error) {
	return number("SMS_PER_SECOND", defaultPerSecond, 1, 1000)
}

// EmailPerSecond is the same for email.
func EmailPerSecond() (int, error) {
	return number("EMAIL_PER_SECOND", defaultPerSecond, 1, 1000)
}

func number(name string, fallback, smallest, largest int) (int, error) {
	text := os.Getenv(name)
	if text == "" {
		return fallback, nil
	}
	value, err := strconv.Atoi(text)
	if err != nil || value < smallest || value > largest {
		return 0, fmt.Errorf("%s must be a number from %d to %d, not %q", name, smallest, largest, text)
	}
	return value, nil
}
