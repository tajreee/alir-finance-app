// Package config reads the service settings from environment variables.
package config

import (
	"errors"
	"fmt"

	"finance/user-service/internal/solace"
)

// Config holds everything the service needs to start. It contains passwords:
// never log it.
type Config struct {
	HTTPAddr    string
	DatabaseURL string
	RedisURL    string
	JWTKeyFile  string        // private key that signs access tokens
	Solace      solace.Config // an empty Host turns publishing off
	// TrustedProxy is the gateway: the only one that may say on whose behalf
	// it sends a request.
	TrustedProxy string
	// RegistrationClosed stops new users. Existing ones are not affected.
	RegistrationClosed bool
}

// Load reads settings through getenv, which is os.Getenv outside of tests.
func Load(getenv func(string) string) (Config, error) {
	cfg := Config{
		HTTPAddr:    getenv("HTTP_ADDR"),
		DatabaseURL: getenv("DATABASE_URL"),
		RedisURL:    getenv("REDIS_URL"),
		JWTKeyFile:  getenv("JWT_PRIVATE_KEY_FILE"),

		TrustedProxy: getenv("TRUSTED_PROXY"),
		Solace: solace.Config{
			Host:     getenv("SOLACE_HOST"),
			VPN:      getenv("SOLACE_VPN"),
			Username: getenv("SOLACE_USERNAME"),
			Password: getenv("SOLACE_PASSWORD"),
		},
	}
	if cfg.HTTPAddr == "" {
		// Local by default. A container sets ":8001" to accept outside traffic.
		cfg.HTTPAddr = "127.0.0.1:8001"
	}
	if cfg.DatabaseURL == "" || cfg.RedisURL == "" || cfg.JWTKeyFile == "" {
		return Config{}, errors.New("DATABASE_URL, REDIS_URL and JWT_PRIVATE_KEY_FILE are required")
	}
	if s := cfg.Solace; s.Host != "" && (s.VPN == "" || s.Username == "" || s.Password == "") {
		return Config{}, errors.New("SOLACE_HOST also needs SOLACE_VPN, SOLACE_USERNAME and SOLACE_PASSWORD")
	}
	switch value := getenv("REGISTRATION"); value {
	case "", "open":
	case "closed":
		cfg.RegistrationClosed = true
	default:
		return Config{}, fmt.Errorf("REGISTRATION must be open or closed, not %q", value)
	}
	return cfg, nil
}
