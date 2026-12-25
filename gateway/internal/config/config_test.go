package config

import (
	"slices"
	"testing"
)

func load(changes map[string]string) (Config, error) {
	return Load(func(name string) string {
		if value, ok := changes[name]; ok {
			return value
		}
		return map[string]string{"USER_SERVICE_URL": "http://user-service:8001", "LEDGER_SERVICE_URL": "http://ledger-service:8002", "BUDGET_SERVICE_URL": "http://budget-service:8003", "REPORT_SERVICE_URL": "http://report-service:8004", "REDIS_URL": "redis://cache"}[name]
	})
}

func TestLoadDefaults(t *testing.T) {
	cfg, err := load(nil)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.HTTPAddr != "127.0.0.1:8000" || cfg.UserService.Host != "user-service:8001" || cfg.LedgerService.Host != "ledger-service:8002" || cfg.BudgetService.Host != "budget-service:8003" || cfg.ReportService.Host != "report-service:8004" || cfg.RedisURL != "redis://cache" || cfg.AllowedOrigins != nil {
		t.Errorf("config = %+v", cfg)
	}
}

func TestLoadReadsSettings(t *testing.T) {
	cfg, err := load(map[string]string{"HTTP_ADDR": ":9000", "CORS_ALLOWED_ORIGINS": "http://localhost:5173, https://app.example", "TRUSTED_PROXY": "web"})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.HTTPAddr != ":9000" || cfg.TrustedProxy != "web" || !slices.Equal(cfg.AllowedOrigins, []string{"http://localhost:5173", "https://app.example"}) {
		t.Errorf("config = %+v", cfg)
	}
}

func TestLoadRefusesMistakes(t *testing.T) {
	for name, values := range map[string][]string{
		"USER_SERVICE_URL":     {"", "user-service:8001", "ftp://user-service", "http://"},
		"LEDGER_SERVICE_URL":   {"", "ledger-service"},
		"BUDGET_SERVICE_URL":   {""},
		"REPORT_SERVICE_URL":   {""},
		"REDIS_URL":            {""},
		"CORS_ALLOWED_ORIGINS": {"*", "localhost:5173", "https://app.example/", "https://app.example/path", "https://App.example", "null"},
	} {
		for _, value := range values {
			if _, err := load(map[string]string{name: value}); err == nil {
				t.Errorf("%s %q was accepted", name, value)
			}
		}
	}
}
