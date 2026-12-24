package proxy

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCORS(t *testing.T) {
	tests := []struct {
		name, method, origin string
		preflight            bool
		status               int
		allowed, reached     bool
	}{
		{"no browser", http.MethodPost, "", false, http.StatusOK, false, true},
		{"listed website", http.MethodPost, "https://app.example", false, http.StatusOK, true, true},
		{"listed website asks first", http.MethodOptions, "https://app.example", true, http.StatusNoContent, true, false},
		{"other website", http.MethodPost, "https://evil.example", false, http.StatusForbidden, false, false},
		{"other website asks first", http.MethodOptions, "https://evil.example", true, http.StatusForbidden, false, false},
		{"similar name", http.MethodPost, "https://app.example.evil.example", false, http.StatusForbidden, false, false},
		{"not encrypted", http.MethodPost, "http://app.example", false, http.StatusForbidden, false, false},
		{"hidden origin", http.MethodPost, "null", false, http.StatusForbidden, false, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reached := false
			d := testDependencies(newService(t, func(http.ResponseWriter, *http.Request) { reached = true }))
			d.AllowedOrigins = []string{"https://app.example"}
			request := httptest.NewRequest(tt.method, "/api/v1/auth/refresh", nil)
			if tt.origin != "" {
				request.Header.Set("Origin", tt.origin)
			}
			if tt.preflight {
				request.Header.Set("Access-Control-Request-Method", http.MethodPost)
			}
			response := httptest.NewRecorder()
			NewHandler(d).ServeHTTP(response, request)

			if response.Code != tt.status || reached != tt.reached {
				t.Errorf("status = %d, reached = %v, want %d and %v", response.Code, reached, tt.status, tt.reached)
			}
			want := ""
			if tt.allowed {
				want = tt.origin
			}
			if got := response.Header().Get("Access-Control-Allow-Origin"); got != want {
				t.Errorf("allowed origin = %q, want %q", got, want)
			}
			if response.Header().Get("Vary") != "Origin" {
				t.Error("Vary: Origin is missing")
			}
			if tt.allowed && tt.preflight && response.Header().Get("Access-Control-Allow-Headers") == "" {
				t.Error("the preflight answer does not allow any headers")
			}
		})
	}
}
