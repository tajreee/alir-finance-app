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

	"finance/user-service/internal/users"
)

type fakeTokens struct{}

func (fakeTokens) Verify(token string) (string, error) {
	if token != "good" {
		return "", errors.New("bad signature")
	}
	return "id-1", nil
}

type fakeProfiles struct {
	Users  // the other methods are not used here
	err    error
	id     string
	change users.ProfileChange
}

func (f *fakeProfiles) Get(_ context.Context, id string) (users.User, error) {
	f.id = id
	return users.User{ID: id, Email: "ana@example.com", DisplayName: "Ana", Currency: "IDR", Timezone: "Asia/Jakarta",
		Version: 1, CreatedAt: time.Date(2026, 12, 23, 3, 0, 0, 0, time.UTC)}, f.err
}
func (f *fakeProfiles) UpdateProfile(ctx context.Context, id string, change users.ProfileChange) (users.User, error) {
	f.change = change
	return f.Get(ctx, id)
}

func me(method, authorization, body string, p *fakeProfiles) (*httptest.ResponseRecorder, string) {
	var logs bytes.Buffer
	request := httptest.NewRequest(method, "/api/v1/users/me", strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	if authorization != "" {
		request.Header.Set("Authorization", authorization)
	}
	response := httptest.NewRecorder()
	NewHandler(Dependencies{Users: p, Tokens: fakeTokens{}, Logger: slog.New(slog.NewJSONHandler(&logs, nil))}).ServeHTTP(response, request)
	return response, logs.String()
}

func TestProfileNeedsAccessToken(t *testing.T) {
	tests := []struct{ name, authorization, challenge string }{
		{"no header", "", "Bearer"},
		{"no token", "Bearer ", "Bearer"},
		{"other scheme", "Basic good", "Bearer"},
		{"invalid token", "Bearer bad", `Bearer error="invalid_token"`},
		{"two tokens", "Bearer good good", `Bearer error="invalid_token"`},
	}
	for _, tt := range tests {
		for _, method := range []string{http.MethodGet, http.MethodPatch} {
			t.Run(tt.name+" "+method, func(t *testing.T) {
				p := &fakeProfiles{}
				response, _ := me(method, tt.authorization, `{"displayName":"Budi"}`, p)
				expectProblem(t, response, http.StatusUnauthorized)
				if got := response.Header().Get("WWW-Authenticate"); got != tt.challenge {
					t.Errorf("WWW-Authenticate = %q, want %q", got, tt.challenge)
				}
				if p.id != "" {
					t.Error("the request reached the service")
				}
			})
		}
	}
}

func TestGetMe(t *testing.T) {
	p := &fakeProfiles{}
	response, _ := me(http.MethodGet, "bearer good", "", p)
	want := `{"id":"id-1","email":"ana@example.com","displayName":"Ana","currency":"IDR","timezone":"Asia/Jakarta","createdAt":"2026-12-23T03:00:00Z"}`
	if got := strings.TrimSpace(response.Body.String()); response.Code != http.StatusOK || got != want || p.id != "id-1" {
		t.Errorf("status = %d, user = %q, body = %s", response.Code, p.id, got)
	}
}

func TestUpdateMe(t *testing.T) {
	p := &fakeProfiles{}
	response, _ := me(http.MethodPatch, "Bearer good", `{"timezone":"Asia/Makassar"}`, p)
	if response.Code != http.StatusOK || p.id != "id-1" {
		t.Fatalf("status = %d, user = %q", response.Code, p.id)
	}
	if p.change.DisplayName != nil || p.change.Timezone == nil || *p.change.Timezone != "Asia/Makassar" {
		t.Errorf("change = %+v, want only the timezone", p.change)
	}

	// null is sent on as an empty text, which the service refuses.
	if me(http.MethodPatch, "Bearer good", `{"displayName":null}`, p); p.change.DisplayName == nil || *p.change.DisplayName != "" {
		t.Errorf("change = %+v, want an empty name", p.change)
	}
}

func TestUpdateMeRejectsBadRequests(t *testing.T) {
	for name, body := range map[string]string{
		"nothing to change": `{}`, "currency": `{"currency":"USD"}`, "someone else": `{"id":"id-2","displayName":"Budi"}`, "wrong type": `{"displayName":1}`,
	} {
		t.Run(name, func(t *testing.T) {
			p := &fakeProfiles{}
			response, _ := me(http.MethodPatch, "Bearer good", body, p)
			expectProblem(t, response, http.StatusBadRequest)
			if p.id != "" {
				t.Error("a bad request reached the service")
			}
		})
	}
}

func TestProfileErrors(t *testing.T) {
	invalid := &users.ValidationError{Fields: []users.FieldError{{Field: "timezone", Message: "is wrong"}}}
	response, _ := me(http.MethodPatch, "Bearer good", `{"timezone":"x"}`, &fakeProfiles{err: invalid})
	if p := expectProblem(t, response, http.StatusBadRequest); len(p.Errors) != 1 || p.Errors[0].Field != "timezone" {
		t.Errorf("errors = %+v", p.Errors)
	}

	response, _ = me(http.MethodGet, "Bearer good", "", &fakeProfiles{err: users.ErrNotFound})
	expectProblem(t, response, http.StatusUnauthorized)

	response, logs := me(http.MethodGet, "Bearer good", "", &fakeProfiles{err: errors.New("db exploded")})
	expectProblem(t, response, http.StatusInternalServerError)
	if strings.Contains(response.Body.String(), "exploded") || !strings.Contains(logs, "exploded") {
		t.Error("internal details belong in the log, not in the response")
	}
}
