package config

import (
	"strings"
	"testing"
)

// required returns the settings without which the service cannot start.
func required() map[string]string {
	return map[string]string{"DATABASE_URL": "postgres://db", "REDIS_URL": "redis://cache", "JWT_PRIVATE_KEY_FILE": "key.pem"}
}

func env(values map[string]string) func(string) string {
	return func(name string) string { return values[name] }
}

func TestLoadUsesLocalAddressByDefault(t *testing.T) {
	cfg, err := Load(env(required()))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.HTTPAddr != "127.0.0.1:8001" {
		t.Errorf("HTTPAddr = %q", cfg.HTTPAddr)
	}
}

func TestLoadReadsAddress(t *testing.T) {
	values := required()
	values["HTTP_ADDR"], values["TRUSTED_PROXY"] = ":9000", "gateway"
	cfg, err := Load(env(values))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.HTTPAddr != ":9000" || cfg.TrustedProxy != "gateway" {
		t.Errorf("HTTPAddr = %q, TrustedProxy = %q", cfg.HTTPAddr, cfg.TrustedProxy)
	}
}

func TestLoadCanCloseRegistration(t *testing.T) {
	for value, closed := range map[string]bool{"": false, "open": false, "closed": true} {
		values := required()
		values["REGISTRATION"] = value
		if cfg, err := Load(env(values)); err != nil || cfg.RegistrationClosed != closed {
			t.Errorf("%q: closed = %v, error = %v", value, cfg.RegistrationClosed, err)
		}
	}
	values := required()
	values["REGISTRATION"] = "close" // a typing mistake must not leave it open
	if _, err := Load(env(values)); err == nil {
		t.Error("a mistake was accepted")
	}
}

func TestLoadNamesMissingSettings(t *testing.T) {
	for name := range required() {
		values := required()
		delete(values, name)
		if _, err := Load(env(values)); err == nil || !strings.Contains(err.Error(), name) {
			t.Errorf("without %s: error = %v", name, err)
		}
	}
}

func TestLoadRequiresCompleteSolaceSettings(t *testing.T) {
	values := required()
	values["SOLACE_HOST"], values["SOLACE_VPN"], values["SOLACE_USERNAME"] = "tcp://solace:55555", "finance", "user-service"
	if _, err := Load(env(values)); err == nil {
		t.Error("expected an error when SOLACE_PASSWORD is missing")
	}
	values["SOLACE_PASSWORD"] = "secret"
	cfg, err := Load(env(values))
	if err != nil || cfg.Solace.Password != "secret" {
		t.Errorf("Solace = %+v, error = %v", cfg.Solace, err)
	}
}
