package httpapi

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"finance/user-service/internal/auth"
)

type fakeAuth struct {
	err   error
	calls []string
}

func (f *fakeAuth) result(call string) (auth.Tokens, error) {
	f.calls = append(f.calls, call)
	if f.err != nil {
		return auth.Tokens{}, f.err
	}
	return auth.Tokens{Access: "access-1", AccessExpiresIn: 15 * time.Minute, Refresh: "refresh-2", RefreshExpiresAt: time.Now().Add(time.Hour)}, nil
}
func (f *fakeAuth) Login(_ context.Context, email, password string) (auth.Tokens, error) {
	return f.result("login " + email + " " + password)
}
func (f *fakeAuth) Refresh(_ context.Context, token string) (auth.Tokens, error) {
	return f.result("refresh " + token)
}
func (f *fakeAuth) Logout(_ context.Context, token string) error {
	_, err := f.result("logout " + token)
	return err
}

// fakeLimiter refuses keys that contain block.
type fakeLimiter struct {
	block string
	err   error
	keys  []string
}

func (f *fakeLimiter) Allow(_ context.Context, key string, _ int, _ time.Duration) (time.Duration, error) {
	f.keys = append(f.keys, key)
	if f.block != "" && strings.Contains(key, f.block) {
		return 1500 * time.Millisecond, f.err
	}
	return 0, f.err
}

func call(path, body, cookie string, a *fakeAuth, l *fakeLimiter) (*httptest.ResponseRecorder, string) {
	var logs bytes.Buffer
	request := httptest.NewRequest(http.MethodPost, "/api/v1/auth/"+path, strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	if cookie != "" {
		request.AddCookie(&http.Cookie{Name: "refresh_token", Value: cookie})
	}
	response := httptest.NewRecorder()
	NewHandler(Dependencies{Auth: a, Limiter: l, Logger: slog.New(slog.NewJSONHandler(&logs, nil))}).ServeHTTP(response, request)
	return response, logs.String()
}

const loginBody = `{"email":"ana@example.com","password":"a long password"}`

func TestLoginAndRefreshReturnTokens(t *testing.T) {
	for path, want := range map[string]string{"login": "login ana@example.com a long password", "refresh": "refresh refresh-1"} {
		t.Run(path, func(t *testing.T) {
			a := &fakeAuth{}
			response, _ := call(path, loginBody, "refresh-1", a, &fakeLimiter{})
			if response.Code != http.StatusOK || a.calls[0] != want {
				t.Fatalf("status = %d, calls = %v", response.Code, a.calls)
			}
			if body := strings.TrimSpace(response.Body.String()); body != `{"accessToken":"access-1","tokenType":"Bearer","expiresIn":900}` {
				t.Errorf("body = %s", body)
			}
			cookie := response.Result().Cookies()[0]
			if cookie.Name != "refresh_token" || cookie.Value != "refresh-2" || cookie.Path != "/api/v1/auth" ||
				!cookie.HttpOnly || !cookie.Secure || cookie.SameSite != http.SameSiteStrictMode || cookie.MaxAge < 3590 {
				t.Errorf("cookie = %v", cookie)
			}
			if response.Header().Get("Cache-Control") != "no-store" {
				t.Error("a response with tokens must not be cached")
			}
		})
	}
}

func TestLoginErrors(t *testing.T) {
	response, _ := call("login", loginBody, "", &fakeAuth{err: auth.ErrInvalidCredentials}, &fakeLimiter{})
	expectProblem(t, response, http.StatusUnauthorized)

	response, logs := call("login", loginBody, "", &fakeAuth{err: errors.New("db exploded")}, &fakeLimiter{})
	expectProblem(t, response, http.StatusInternalServerError)
	if strings.Contains(response.Body.String(), "exploded") || strings.Contains(logs, "ana@") || strings.Contains(logs, "a long password") {
		t.Errorf("leaked details: %s %s", response.Body, logs)
	}

	a := &fakeAuth{}
	response, _ = call("login", `{"email":"","password":"`+strings.Repeat("x", 129)+`"}`, "", a, &fakeLimiter{})
	if p := expectProblem(t, response, http.StatusBadRequest); len(p.Errors) != 2 || a.calls != nil {
		t.Errorf("errors = %+v, calls = %v", p.Errors, a.calls)
	}
}

func TestRefreshErrors(t *testing.T) {
	a := &fakeAuth{}
	response, _ := call("refresh", "", "", a, &fakeLimiter{})
	expectProblem(t, response, http.StatusUnauthorized)
	if a.calls != nil {
		t.Error("a request without a cookie reached the service")
	}

	response, logs := call("refresh", "", "stolen-token", &fakeAuth{err: auth.ErrTokenReused}, &fakeLimiter{})
	expectProblem(t, response, http.StatusUnauthorized)
	if c := response.Result().Cookies(); len(c) != 1 || c[0].MaxAge != -1 {
		t.Errorf("the cookie must be removed, got %v", c)
	}
	if !strings.Contains(logs, "used twice") || strings.Contains(logs, "stolen-token") {
		t.Errorf("log = %s", logs)
	}

	response, _ = call("refresh", "", "token", &fakeAuth{err: errors.New("db is down")}, &fakeLimiter{})
	expectProblem(t, response, http.StatusInternalServerError)
	if len(response.Result().Cookies()) != 0 {
		t.Error("a temporary failure must not log the user out")
	}
}

func TestLogout(t *testing.T) {
	for cookie, wantCalls := range map[string]int{"token": 1, "": 0} {
		a := &fakeAuth{}
		response, _ := call("logout", "", cookie, a, &fakeLimiter{})
		if response.Code != http.StatusNoContent || len(a.calls) != wantCalls || response.Result().Cookies()[0].MaxAge != -1 {
			t.Errorf("cookie %q: status = %d, calls = %v", cookie, response.Code, a.calls)
		}
	}
}

func TestTooManyAttempts(t *testing.T) {
	tests := []struct{ path, block string }{
		{"login", "login:address"}, {"login", "login:account"}, {"register", "register:address"},
		{"refresh", "session:address"}, {"logout", "session:address"},
	}
	for _, tt := range tests {
		t.Run(tt.path+" "+tt.block, func(t *testing.T) {
			a, l := &fakeAuth{}, &fakeLimiter{block: tt.block}
			response, _ := call(tt.path, loginBody, "token", a, l)
			expectProblem(t, response, http.StatusTooManyRequests)
			if response.Header().Get("Retry-After") != "2" {
				t.Errorf("Retry-After = %q, want 1.5 seconds rounded up", response.Header().Get("Retry-After"))
			}
			if a.calls != nil {
				t.Error("a blocked request reached the service")
			}
			if keys := strings.Join(l.keys, " "); strings.Contains(keys, "ana") || strings.Contains(keys, "192.0.2") {
				t.Errorf("personal data in Redis keys: %s", keys)
			}
		})
	}
}

func TestLoginWorksWithoutRedis(t *testing.T) {
	response, logs := call("login", loginBody, "", &fakeAuth{}, &fakeLimiter{err: errors.New("redis is down")})
	if response.Code != http.StatusOK || !strings.Contains(logs, "rate limiting is not working") {
		t.Errorf("status = %d, log = %s", response.Code, logs)
	}
}

func TestKeySet(t *testing.T) {
	response := httptest.NewRecorder()
	NewHandler(Dependencies{KeySet: []byte(`{"keys":[]}`)}).ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/.well-known/jwks.json", nil))
	if response.Code != http.StatusOK || response.Body.String() != `{"keys":[]}` || response.Header().Get("Content-Type") != "application/json" {
		t.Errorf("status = %d, body = %s", response.Code, response.Body)
	}
}

func TestClientAddress(t *testing.T) {
	tests := []struct{ name, proxy, sender, forwarded, want string }{
		{"direct", "192.0.2.1", "203.0.113.7:1", "", "203.0.113.7"},
		{"through the gateway", "192.0.2.1", "192.0.2.1:1", "203.0.113.7", "203.0.113.7"},
		{"gateway by name", "localhost", "127.0.0.1:1", "203.0.113.7", "203.0.113.7"},
		{"faked by someone else", "192.0.2.1", "192.0.2.2:1", "203.0.113.7", "192.0.2.2"},
		{"no gateway", "", "192.0.2.1:1", "203.0.113.7", "192.0.2.1"},
		{"not an address", "192.0.2.1", "192.0.2.1:1", "9.9.9.9, 203.0.113.7", "192.0.2.1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodPost, "/", nil)
			request.RemoteAddr = tt.sender
			request.Header.Set("X-Forwarded-For", tt.forwarded)
			if got := (Dependencies{TrustedProxy: tt.proxy}).clientAddress(request); got != tt.want {
				t.Errorf("address = %q, want %q", got, tt.want)
			}
		})
	}
}
