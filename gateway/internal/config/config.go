// Package config reads the gateway settings from environment variables.
package config

import (
	"errors"
	"net/url"
)

// Config holds everything the gateway needs to start.
type Config struct {
	HTTPAddr    string
	UserService *url.URL
}

// Load reads settings through getenv, which is os.Getenv outside of tests.
func Load(getenv func(string) string) (Config, error) {
	addr := getenv("HTTP_ADDR")
	if addr == "" {
		// Local by default. A container sets ":8000" to accept outside traffic.
		addr = "127.0.0.1:8000"
	}
	userService, err := url.Parse(getenv("USER_SERVICE_URL"))
	if err != nil || (userService.Scheme != "http" && userService.Scheme != "https") || userService.Host == "" {
		return Config{}, errors.New("USER_SERVICE_URL must be an address such as http://127.0.0.1:8001")
	}
	return Config{addr, userService}, nil
}
