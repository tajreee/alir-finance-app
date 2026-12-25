package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"finance/user-service/internal/users"
)

type fakeRegistrar struct {
	err   error
	input *users.Registration
}

func (f *fakeRegistrar) Register(_ context.Context, input users.Registration) (users.User, error) {
	f.input = &input
	if f.err != nil {
		return users.User{}, f.err
	}
	return users.User{ID: "id-1", Email: input.Email, DisplayName: input.DisplayName, Currency: input.Currency,
		Timezone: input.Timezone, Version: 1, CreatedAt: time.Date(2026, 12, 23, 3, 0, 0, 0, time.UTC)}, nil
}

func (f *fakeRegistrar) Get(context.Context, string) (users.User, error) {
	return users.User{}, errors.New("not expected")
}
func (f *fakeRegistrar) UpdateProfile(context.Context, string, users.ProfileChange) (users.User, error) {
	return users.User{}, errors.New("not expected")
}

const validBody = `{"email":"ana@example.com","password":"a long password","displayName":"Ana","currency":"IDR","timezone":"Asia/Jakarta"}`

func post(registrar Users, contentType, body string) (*httptest.ResponseRecorder, string) {
	var logs bytes.Buffer
	request := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", strings.NewReader(body))
	request.Header.Set("Content-Type", contentType)
	response := httptest.NewRecorder()
	NewHandler(Dependencies{Users: registrar, Limiter: &fakeLimiter{}, Logger: slog.New(slog.NewJSONHandler(&logs, nil))}).ServeHTTP(response, request)
	return response, logs.String()
}

func TestRegisterCreatesUser(t *testing.T) {
	registrar := &fakeRegistrar{}
	response, logs := post(registrar, "application/json; charset=utf-8", validBody)
	if response.Code != http.StatusCreated {
		t.Fatalf("status = %d, body = %s", response.Code, response.Body)
	}
	want := `{"id":"id-1","email":"ana@example.com","displayName":"Ana","currency":"IDR","timezone":"Asia/Jakarta","createdAt":"2026-12-23T03:00:00Z"}`
	if got := strings.TrimSpace(response.Body.String()); got != want {
		t.Errorf("body = %s\nwant   %s", got, want)
	}
	if registrar.input.Password != "a long password" {
		t.Error("the password did not reach the service")
	}
	if strings.Contains(logs, "ana@example.com") || strings.Contains(logs, "a long password") {
		t.Errorf("private data in the log: %s", logs)
	}
}

func TestRegisterCanBeClosed(t *testing.T) {
	registrar := &fakeRegistrar{}
	request := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", strings.NewReader(validBody))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	NewHandler(Dependencies{Users: registrar, Limiter: &fakeLimiter{}, Logger: slog.New(slog.DiscardHandler), RegistrationClosed: true}).ServeHTTP(response, request)
	expectProblem(t, response, http.StatusForbidden)
	if registrar.input != nil {
		t.Error("the user was created")
	}
}

func TestRegisterRejectsBadRequests(t *testing.T) {
	tests := []struct{ name, contentType, body string }{
		{"wrong content type", "text/plain", validBody},
		{"no content type", "", validBody},
		{"empty body", "application/json", ""},
		{"broken JSON", "application/json", `{"email":`},
		{"unknown field", "application/json", `{"email":"ana@example.com","isAdmin":true}`},
		{"wrong type", "application/json", `{"email":1}`},
		{"two objects", "application/json", validBody + validBody},
		{"too large", "application/json", `{"email":"` + strings.Repeat("a", 17<<10) + `"}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			registrar := &fakeRegistrar{}
			response, _ := post(registrar, tt.contentType, tt.body)
			expectProblem(t, response, http.StatusBadRequest)
			if registrar.input != nil {
				t.Error("a bad request reached the service")
			}
		})
	}
}

func TestRegisterTranslatesErrors(t *testing.T) {
	invalid := &users.ValidationError{Fields: []users.FieldError{{Field: "email", Message: "is wrong"}}}
	response, _ := post(&fakeRegistrar{err: invalid}, "application/json", validBody)
	if p := expectProblem(t, response, http.StatusBadRequest); len(p.Errors) != 1 || p.Errors[0].Field != "email" {
		t.Errorf("errors = %+v", p.Errors)
	}

	response, _ = post(&fakeRegistrar{err: users.ErrEmailTaken}, "application/json", validBody)
	expectProblem(t, response, http.StatusConflict)

	response, logs := post(&fakeRegistrar{err: errors.New("db exploded")}, "application/json", validBody)
	expectProblem(t, response, http.StatusInternalServerError)
	if strings.Contains(response.Body.String(), "exploded") || !strings.Contains(logs, "exploded") {
		t.Error("internal details belong in the log, not in the response")
	}
}

func expectProblem(t *testing.T, response *httptest.ResponseRecorder, status int) problem {
	t.Helper()
	if response.Code != status || response.Header().Get("Content-Type") != "application/problem+json" {
		t.Fatalf("status = %d, type = %q, want problem %d", response.Code, response.Header().Get("Content-Type"), status)
	}
	var p problem
	if err := json.Unmarshal(response.Body.Bytes(), &p); err != nil {
		t.Fatal(err)
	}
	if p.Type == "" || p.Title == "" || p.Status != status {
		t.Errorf("incomplete problem: %+v", p)
	}
	return p
}
