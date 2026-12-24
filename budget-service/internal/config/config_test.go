package config

import (
	"strings"
	"testing"
)

func load(changes map[string]string) (Config, error) {
	return Load(func(name string) string {
		if value, ok := changes[name]; ok {
			return value
		}
		return map[string]string{"DATABASE_URL": "postgres://db", "USER_SERVICE_JWKS_URL": "http://users/keys"}[name]
	})
}

func TestLoad(t *testing.T) {
	if cfg, err := load(nil); err != nil || cfg.HTTPAddr != "127.0.0.1:8003" || cfg.KeysURL != "http://users/keys" {
		t.Errorf("config = %+v, error = %v", cfg, err)
	}
	if cfg, err := load(map[string]string{"HTTP_ADDR": ":9000"}); err != nil || cfg.HTTPAddr != ":9000" {
		t.Errorf("config = %+v, error = %v", cfg, err)
	}
	for _, name := range []string{"DATABASE_URL", "USER_SERVICE_JWKS_URL"} {
		if _, err := load(map[string]string{name: ""}); err == nil || !strings.Contains(err.Error(), name) {
			t.Errorf("without %s: error = %v", name, err)
		}
	}
	if _, err := load(map[string]string{"SOLACE_HOST": "tcp://solace:55555", "SOLACE_VPN": "finance", "SOLACE_USERNAME": "budget-service"}); err == nil {
		t.Error("expected an error when SOLACE_PASSWORD is missing")
	}
}
