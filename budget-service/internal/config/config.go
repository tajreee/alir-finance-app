// Package config reads the service settings from environment variables.
package config

import (
	"errors"

	"finance/budget-service/internal/solace"
)

// Config holds everything the service needs to start. It contains passwords:
// never log it.
type Config struct {
	HTTPAddr    string
	DatabaseURL string
	KeysURL     string        // public keys of user-service, for checking access tokens
	Solace      solace.Config // an empty Host turns reading events off
}

// Load reads settings through getenv, which is os.Getenv outside of tests.
func Load(getenv func(string) string) (Config, error) {
	cfg := Config{
		HTTPAddr:    getenv("HTTP_ADDR"),
		DatabaseURL: getenv("DATABASE_URL"),
		KeysURL:     getenv("USER_SERVICE_JWKS_URL"),
		Solace: solace.Config{
			Host:     getenv("SOLACE_HOST"),
			VPN:      getenv("SOLACE_VPN"),
			Username: getenv("SOLACE_USERNAME"),
			Password: getenv("SOLACE_PASSWORD"),
		},
	}
	if cfg.HTTPAddr == "" {
		// Local by default. A container sets ":8003" to accept outside traffic.
		cfg.HTTPAddr = "127.0.0.1:8003"
	}
	if cfg.DatabaseURL == "" || cfg.KeysURL == "" {
		return Config{}, errors.New("DATABASE_URL and USER_SERVICE_JWKS_URL are required")
	}
	if s := cfg.Solace; s.Host != "" && (s.VPN == "" || s.Username == "" || s.Password == "") {
		return Config{}, errors.New("SOLACE_HOST also needs SOLACE_VPN, SOLACE_USERNAME and SOLACE_PASSWORD")
	}
	return cfg, nil
}
