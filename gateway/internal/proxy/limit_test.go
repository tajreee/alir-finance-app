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
	"time"
)

type fakeLimiter struct {
	wait time.Duration
	err  error
	keys []string
}

func (f *fakeLimiter) Allow(_ context.Context, key string, _ int, _ time.Duration) (time.Duration, error) {
	f.keys = append(f.keys, key)
	return f.wait, f.err
}

func TestTooManyRequests(t *testing.T) {
	d := testDependencies(newService(t, func(http.ResponseWriter, *http.Request) { t.Error("a refused request reached the service") }))
	limiter := &fakeLimiter{wait: 1500 * time.Millisecond}
	d.Limiter, d.AllowedOrigins = limiter, []string{"https://app.example"}
	handler := NewHandler(d)

	request := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", nil)
	request.Header.Set("Origin", "https://app.example")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	expectProblem(t, response, http.StatusTooManyRequests)
	if got := response.Header().Get("Retry-After"); got != "2" {
		t.Errorf("Retry-After = %q, want 1.5 seconds rounded up", got)
	}
	if response.Header().Get("Access-Control-Allow-Origin") == "" {
		t.Error("the website cannot read why it was refused")
	}

	// Unknown addresses count too. The health check does not.
	handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/unknown", nil))
	response = httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if response.Code != http.StatusOK || len(limiter.keys) != 2 {
		t.Errorf("health status = %d, %d requests counted, want 2", response.Code, len(limiter.keys))
	}
}

func TestCallersAreCountedByTheirOwnAddress(t *testing.T) {
	limiter := &fakeLimiter{}
	d := testDependencies(newService(t, func(http.ResponseWriter, *http.Request) {}))
	d.Limiter = limiter
	for _, address := range []string{"203.0.113.7:1", "203.0.113.7:2", "203.0.113.8:1"} {
		request := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", nil)
		request.RemoteAddr = address
		request.Header.Set("X-Forwarded-For", "9.9.9."+address[len(address)-1:]) // must be ignored
		NewHandler(d).ServeHTTP(httptest.NewRecorder(), request)
	}
	if k := limiter.keys; len(k) != 3 || k[0] != k[1] || k[1] == k[2] || strings.Contains(k[0], "203.0.113") {
		t.Errorf("keys = %q", k)
	}
}

func TestRequestsWorkWithoutRedis(t *testing.T) {
	var logs bytes.Buffer
	reached := false
	d := testDependencies(newService(t, func(http.ResponseWriter, *http.Request) { reached = true }))
	d.Limiter, d.Logger = &fakeLimiter{err: errors.New("redis is down")}, slog.New(slog.NewJSONHandler(&logs, nil))
	NewHandler(d).ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", nil))
	if !reached || !strings.Contains(logs.String(), "rate limiting is not working") {
		t.Errorf("reached = %v, log = %s", reached, &logs)
	}
}
