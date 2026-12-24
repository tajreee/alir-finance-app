package proxy

import (
	"bytes"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

var quiet = slog.New(slog.DiscardHandler)

func testDependencies(service *url.URL) Dependencies {
	return Dependencies{UserService: service, LedgerService: service, BudgetService: service, ReportService: service, Tokens: fakeTokens{}, Limiter: &fakeLimiter{}, Logger: quiet}
}

// newService starts a fake service and returns its address.
func newService(t *testing.T, handler http.HandlerFunc) *url.URL {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	target, err := url.Parse(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	return target
}

func expectProblem(t *testing.T, response *httptest.ResponseRecorder, status int) {
	t.Helper()
	if response.Code != status || response.Header().Get("Content-Type") != "application/problem+json" {
		t.Errorf("status = %d, type = %q, want problem %d", response.Code, response.Header().Get("Content-Type"), status)
	}
}

func TestForwardsRequestAndAnswer(t *testing.T) {
	var got *http.Request
	var gotBody string
	service := newService(t, func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		got, gotBody = r, string(body)
		http.SetCookie(w, &http.Cookie{Name: "refresh_token", Value: "new", Path: "/api/v1/auth"})
		w.Header().Set("Retry-After", "5")
		w.WriteHeader(http.StatusTooManyRequests)
		_, _ = w.Write([]byte("answer"))
	})
	request := httptest.NewRequest(http.MethodPatch, "/api/v1/users/me?a=1", strings.NewReader("question"))
	request.Header.Set("Authorization", "Bearer good")
	request.Header.Set("Cookie", "refresh_token=old")
	response := httptest.NewRecorder()
	NewHandler(testDependencies(service)).ServeHTTP(response, request)

	if got.Method != http.MethodPatch || got.URL.String() != "/api/v1/users/me?a=1" || gotBody != "question" ||
		got.Header.Get("Authorization") != "Bearer good" || got.Header.Get("Cookie") != "refresh_token=old" {
		t.Errorf("the service got %s %s %q %v", got.Method, got.URL, gotBody, got.Header)
	}
	if response.Code != http.StatusTooManyRequests || response.Body.String() != "answer" ||
		response.Header().Get("Retry-After") != "5" || !strings.HasPrefix(response.Header().Get("Set-Cookie"), "refresh_token=new") {
		t.Errorf("the caller got %d %q %v", response.Code, response.Body, response.Header())
	}
}

// Login limits depend on this address, so callers must not be able to choose it.
func TestCallerCannotFakeItsAddress(t *testing.T) {
	var got http.Header
	service := newService(t, func(_ http.ResponseWriter, r *http.Request) { got = r.Header })
	request := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", nil)
	request.RemoteAddr = "203.0.113.7:1234"
	request.Header["X-Forwarded-For"] = []string{"9.9.9.9", "8.8.8.8"}
	request.Header.Set("Forwarded", "for=9.9.9.9")
	request.Header.Set("Connection", "X-Forwarded-For") // asks the proxy to drop the header
	NewHandler(testDependencies(service)).ServeHTTP(httptest.NewRecorder(), request)

	if v := got.Values("X-Forwarded-For"); len(v) != 1 || v[0] != "203.0.113.7" || got.Get("Forwarded") != "" {
		t.Errorf("X-Forwarded-For = %q, Forwarded = %q", v, got.Get("Forwarded"))
	}
}

func TestUnlistedAddressesAreNotForwarded(t *testing.T) {
	service := newService(t, func(_ http.ResponseWriter, r *http.Request) { t.Errorf("forwarded %s", r.URL) })
	handler := NewHandler(testDependencies(service))
	for _, path := range []string{"/", "/.well-known/jwks.json", "/api/v1/unknown", "/api/v1/accountsx", "/api/v2/users/me",
		"/api/v1/auth/%2e%2e/%2e%2e/%2e%2e/.well-known/jwks.json", "/api/v1/auth/..;/healthz", "/api/v1/users/%2e%2e%2f%2e%2e"} {
		request := httptest.NewRequest(http.MethodGet, path, nil)
		request.Header.Set("Authorization", "Bearer good")
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, request)
		expectProblem(t, response, http.StatusNotFound)
	}
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if response.Code != http.StatusOK {
		t.Errorf("health status = %d", response.Code)
	}
}

func TestEachAddressGoesToItsService(t *testing.T) {
	var got string
	service := func(name string) *url.URL {
		return newService(t, func(_ http.ResponseWriter, r *http.Request) { got = name + " " + r.URL.Path })
	}
	d := testDependencies(service("user"))
	d.LedgerService, d.BudgetService, d.ReportService = service("ledger"), service("budget"), service("report")
	for path, want := range map[string]string{
		"/api/v1/auth/login": "user", "/api/v1/users/me": "user", "/api/v1/accounts": "ledger", "/api/v1/accounts/1": "ledger",
		"/api/v1/categories": "ledger", "/api/v1/categories/1": "ledger", "/api/v1/transactions": "ledger", "/api/v1/transactions/1": "ledger",
		"/api/v1/recurring-rules": "ledger", "/api/v1/recurring-rules/1": "ledger",
		"/api/v1/budgets": "budget", "/api/v1/budgets/1": "budget", "/api/v1/budget-alerts": "budget", "/api/v1/budget-alerts/1/read": "budget",
		"/api/v1/reports/net-worth": "report",
	} {
		request := httptest.NewRequest(http.MethodGet, path, nil)
		request.Header.Set("Authorization", "Bearer good")
		NewHandler(d).ServeHTTP(httptest.NewRecorder(), request)
		if got != want+" "+path {
			t.Errorf("%s went to %q, want %s", path, got, want)
		}
		if want != "user" || path == "/api/v1/users/me" {
			response := httptest.NewRecorder()
			NewHandler(d).ServeHTTP(response, httptest.NewRequest(http.MethodGet, path, nil))
			expectProblem(t, response, http.StatusUnauthorized)
		}
	}
}

func TestLargeRequestsAreRefused(t *testing.T) {
	service := newService(t, func(w http.ResponseWriter, r *http.Request) {
		if _, err := io.ReadAll(r.Body); err != nil {
			w.WriteHeader(http.StatusBadRequest)
		}
	})
	for size, want := range map[int]int{maxBody: http.StatusOK, maxBody + 1: http.StatusRequestEntityTooLarge} {
		for _, known := range []bool{true, false} { // with and without a Content-Length
			request := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", strings.NewReader(strings.Repeat("x", size)))
			if !known {
				request.ContentLength = -1
			}
			response := httptest.NewRecorder()
			NewHandler(testDependencies(service)).ServeHTTP(response, request)
			if response.Code != want {
				t.Errorf("%d bytes, length known %v: status = %d, want %d", size, known, response.Code, want)
			}
		}
	}
}

func TestServiceIsDown(t *testing.T) {
	var logs bytes.Buffer
	target := &url.URL{Scheme: "http", Host: "127.0.0.1:1"} // nothing listens on port 1
	response := httptest.NewRecorder()
	d := testDependencies(target)
	d.Logger = slog.New(slog.NewJSONHandler(&logs, nil))
	NewHandler(d).ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", nil))
	expectProblem(t, response, http.StatusBadGateway)
	if strings.Contains(response.Body.String(), "127.0.0.1") || !strings.Contains(logs.String(), "127.0.0.1") {
		t.Errorf("internal addresses belong in the log only: %s", response.Body)
	}
}

func TestServiceIsTooSlow(t *testing.T) {
	service := newService(t, func(_ http.ResponseWriter, r *http.Request) { <-r.Context().Done() })
	response := httptest.NewRecorder()
	forward("slow", service, 50*time.Millisecond, quiet).ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/", nil))
	expectProblem(t, response, http.StatusGatewayTimeout)
}

// This is what a stopped Docker container looks like: its name is not found,
// but only after a timeout.
func TestStoppedContainerIsNotSlow(t *testing.T) {
	err := &net.OpError{Op: "dial", Net: "tcp", Err: &net.DNSError{Err: "i/o timeout", Name: "user-service", IsTimeout: true}}
	if tookTooLong(err) {
		t.Error("a service that cannot be reached counts as slow, want down")
	}
}
