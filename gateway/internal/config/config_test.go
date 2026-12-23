package config

import "testing"

func load(addr, userService string) (Config, error) {
	return Load(func(name string) string {
		return map[string]string{"HTTP_ADDR": addr, "USER_SERVICE_URL": userService}[name]
	})
}

func TestLoad(t *testing.T) {
	cfg, err := load("", "http://user-service:8001")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.HTTPAddr != "127.0.0.1:8000" || cfg.UserService.Host != "user-service:8001" {
		t.Errorf("config = %+v", cfg)
	}
	if cfg, err := load(":9000", "http://user-service:8001"); err != nil || cfg.HTTPAddr != ":9000" {
		t.Errorf("config = %+v, error = %v", cfg, err)
	}
	for _, bad := range []string{"", "user-service:8001", "ftp://user-service", "http://"} {
		if _, err := load("", bad); err == nil {
			t.Errorf("USER_SERVICE_URL %q was accepted", bad)
		}
	}
}
