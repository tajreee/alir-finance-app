package proxy

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"finance/gateway/internal/token"
)

// fakeTokens accepts only the token "good".
type fakeTokens struct{}

func (fakeTokens) Verify(_ context.Context, accessToken string) error {
	switch accessToken {
	case "good":
		return nil
	case "unchecked":
		return token.ErrNoKeys
	}
	return errors.Join(token.ErrInvalid, errors.New("bad signature"))
}

func TestProtectedRoutesNeedAccessToken(t *testing.T) {
	tests := []struct {
		name, authorization string
		status              int
		challenge           string
	}{
		{"no header", "", http.StatusUnauthorized, "Bearer"},
		{"no token", "Bearer ", http.StatusUnauthorized, "Bearer"},
		{"other scheme", "Basic good", http.StatusUnauthorized, "Bearer"},
		{"invalid token", "Bearer secret-bad-token", http.StatusUnauthorized, `Bearer error="invalid_token"`},
		{"keys not available", "Bearer unchecked", http.StatusServiceUnavailable, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var logs bytes.Buffer
			service := newService(t, func(http.ResponseWriter, *http.Request) { t.Error("the request reached the service") })
			request := httptest.NewRequest(http.MethodGet, "/api/v1/users/me", nil)
			request.Header.Set("Authorization", tt.authorization)
			response := httptest.NewRecorder()
			d := testDependencies(service)
			d.Logger = slog.New(slog.NewJSONHandler(&logs, nil))
			NewHandler(d).ServeHTTP(response, request)
			expectProblem(t, response, tt.status)
			if got := response.Header().Get("WWW-Authenticate"); got != tt.challenge {
				t.Errorf("WWW-Authenticate = %q, want %q", got, tt.challenge)
			}
			if strings.Contains(logs.String(), "secret-bad-token") {
				t.Errorf("the token is in the log: %s", &logs)
			}
		})
	}
}

func TestLoginNeedsNoAccessToken(t *testing.T) {
	reached := 0
	service := newService(t, func(http.ResponseWriter, *http.Request) { reached++ })
	for _, path := range []string{"register", "login", "refresh", "logout"} {
		request := httptest.NewRequest(http.MethodPost, "/api/v1/auth/"+path, nil)
		request.Header.Set("Authorization", "Bearer expired") // must not get in the way of a refresh
		NewHandler(testDependencies(service)).ServeHTTP(httptest.NewRecorder(), request)
	}
	if reached != 4 {
		t.Errorf("%d of 4 requests reached the service", reached)
	}
}
