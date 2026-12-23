package config

import "testing"

func env(values map[string]string) func(string) string {
	return func(name string) string { return values[name] }
}

func TestLoadUsesLocalAddressByDefault(t *testing.T) {
	cfg, err := Load(env(map[string]string{"DATABASE_URL": "postgres://db"}))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.HTTPAddr != "127.0.0.1:8001" {
		t.Errorf("HTTPAddr = %q", cfg.HTTPAddr)
	}
}

func TestLoadReadsAddress(t *testing.T) {
	cfg, err := Load(env(map[string]string{"DATABASE_URL": "postgres://db", "HTTP_ADDR": ":9000"}))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.HTTPAddr != ":9000" {
		t.Errorf("HTTPAddr = %q", cfg.HTTPAddr)
	}
}

func TestLoadRequiresDatabaseURL(t *testing.T) {
	if _, err := Load(env(nil)); err == nil {
		t.Fatal("expected an error when DATABASE_URL is missing")
	}
}

func TestLoadRequiresCompleteSolaceSettings(t *testing.T) {
	values := map[string]string{"DATABASE_URL": "postgres://db", "SOLACE_HOST": "tcp://solace:55555", "SOLACE_VPN": "finance", "SOLACE_USERNAME": "user-service"}
	if _, err := Load(env(values)); err == nil {
		t.Error("expected an error when SOLACE_PASSWORD is missing")
	}
	values["SOLACE_PASSWORD"] = "secret"
	cfg, err := Load(env(values))
	if err != nil || cfg.Solace.Password != "secret" {
		t.Errorf("Solace = %+v, error = %v", cfg.Solace, err)
	}
}
