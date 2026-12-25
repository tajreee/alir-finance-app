package proxy

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCallerBehindTheWebServer(t *testing.T) {
	for _, tt := range []struct {
		name, webServer, sender string
		forwarded               []string
		want                    string
	}{
		{"no web server", "", "10.0.0.2:1", []string{"203.0.113.7"}, "10.0.0.2"},
		{"from the web server", "10.0.0.2", "10.0.0.2:1", []string{"203.0.113.7"}, "203.0.113.7"},
		{"IPv6", "10.0.0.2", "10.0.0.2:1", []string{"2001:db8::7"}, "2001:db8::7"},
		{"from someone else", "10.0.0.2", "10.0.0.3:1", []string{"203.0.113.7"}, "10.0.0.3"},
		{"no header", "10.0.0.2", "10.0.0.2:1", nil, "10.0.0.2"},
		{"not an address", "10.0.0.2", "10.0.0.2:1", []string{"9.9.9.9, 203.0.113.7"}, "10.0.0.2"},
		{"two headers", "10.0.0.2", "10.0.0.2:1", []string{"9.9.9.9", "203.0.113.7"}, "10.0.0.2"},
		{"unknown web server", "web.invalid", "10.0.0.2:1", []string{"203.0.113.7"}, "10.0.0.2"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var got []string
			d := testDependencies(newService(t, func(_ http.ResponseWriter, r *http.Request) { got = r.Header.Values("X-Forwarded-For") }))
			d.WebServer = tt.webServer
			request := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", nil)
			request.RemoteAddr = tt.sender
			for _, value := range tt.forwarded {
				request.Header.Add("X-Forwarded-For", value)
			}
			NewHandler(d).ServeHTTP(httptest.NewRecorder(), request)
			if len(got) != 1 || got[0] != tt.want {
				t.Errorf("the service was told %q, want %q", got, tt.want)
			}
		})
	}
}

func TestCallersBehindTheWebServerAreCountedApart(t *testing.T) {
	limiter := &fakeLimiter{}
	d := testDependencies(newService(t, func(http.ResponseWriter, *http.Request) {}))
	d.Limiter, d.WebServer = limiter, "10.0.0.2"
	for _, caller := range []string{"203.0.113.7", "203.0.113.7", "203.0.113.8"} {
		request := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", nil)
		request.RemoteAddr = "10.0.0.2:1"
		request.Header.Set("X-Forwarded-For", caller)
		NewHandler(d).ServeHTTP(httptest.NewRecorder(), request)
	}
	if k := limiter.keys; len(k) != 3 || k[0] != k[1] || k[1] == k[2] {
		t.Errorf("keys = %q", k)
	}
}
