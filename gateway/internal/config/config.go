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
	LedgerService  *url.URL
	BudgetService  *url.URL
	ReportService  *url.URL
	RedisURL       string
	AllowedOrigins []string // websites that may use the API from a browser
	TrustedProxy   string   // the web server in front, the only one that may say who is calling
}

// Load reads settings through getenv, which is os.Getenv outside of tests.
func Load(getenv func(string) string) (Config, error) {
	addr := getenv("HTTP_ADDR")
	if addr == "" {
		// Local by default. A container sets ":8000" to accept outside traffic.
		addr = "127.0.0.1:8000"
	}
	userService, err1 := service(getenv, "USER_SERVICE_URL", "8001")
	ledgerService, err2 := service(getenv, "LEDGER_SERVICE_URL", "8002")
	budgetService, err3 := service(getenv, "BUDGET_SERVICE_URL", "8003")
	reportService, err4 := service(getenv, "REPORT_SERVICE_URL", "8004")
	if err := errors.Join(err1, err2, err3, err4); err != nil {
		return Config{}, err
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
	return Config{addr, userService, ledgerService, budgetService, reportService, redisURL, origins, getenv("TRUSTED_PROXY")}, nil
}

func service(getenv func(string) string, name, port string) (*url.URL, error) {
	u, err := url.Parse(getenv(name))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return nil, fmt.Errorf("%s must be an address such as http://127.0.0.1:%s", name, port)
	}
	return u, nil
}
