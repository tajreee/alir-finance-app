// Package config reads the gateway settings from environment variables.
package config

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
)

// Config holds everything the gateway needs to start. It contains a password:
// never log it.
type Config struct {
	HTTPAddr       string
	UserService    *url.URL
	RedisURL       string
	AllowedOrigins []string // websites that may use the API from a browser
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
	redisURL := getenv("REDIS_URL")
	if redisURL == "" {
		return Config{}, errors.New("REDIS_URL is required")
	}
	var origins []string
	for origin := range strings.FieldsFuncSeq(getenv("CORS_ALLOWED_ORIGINS"), func(c rune) bool { return c == ',' || c == ' ' }) {
		// A browser sends exactly scheme://host:port. Anything else would never
		// match, so report the mistake now. This also refuses "*".
		u, err := url.Parse(origin)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || origin != u.Scheme+"://"+strings.ToLower(u.Host) {
			return Config{}, fmt.Errorf("CORS_ALLOWED_ORIGINS: %q must look like http://localhost:5173, without a path", origin)
		}
		origins = append(origins, origin)
	}
	return Config{addr, userService, redisURL, origins}, nil
}
