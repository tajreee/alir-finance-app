// Package config reads the service settings from environment variables.
package config

import "errors"

// Config holds everything the service needs to start.
type Config struct {
	HTTPAddr    string
	DatabaseURL string // contains a password: never log it
}

// Load reads settings through getenv, which is os.Getenv outside of tests.
func Load(getenv func(string) string) (Config, error) {
	cfg := Config{
		HTTPAddr:    getenv("HTTP_ADDR"),
		DatabaseURL: getenv("DATABASE_URL"),
	}
	if cfg.HTTPAddr == "" {
		// Local by default. A container sets ":8001" to accept outside traffic.
		cfg.HTTPAddr = "127.0.0.1:8001"
	}
	if cfg.DatabaseURL == "" {
		return Config{}, errors.New("DATABASE_URL is required")
	}
	return cfg, nil
}
