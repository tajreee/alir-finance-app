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

	"finance/budget-service/internal/budgets"
	"finance/budget-service/internal/token"
)

const category = "c1d2e3f4-0a1b-4c2d-8e3f-4a5b6c7d8e9f"

type fakeDB struct{ err error }

func (f fakeDB) Ping(context.Context) error { return f.err }

type fakeTokens struct{}

func (fakeTokens) Verify(_ context.Context, accessToken string) (string, error) {
	switch accessToken {
	case "good":
		return "ana", nil
	case "unchecked":
		return "", token.ErrNoKeys
	}
	return "", token.ErrInvalid
}

// fakeBudgets writes down what it was asked.
type fakeBudgets struct {
	err  error
	call string
}

func (f *fakeBudgets) SetBudget(_ context.Context, user, category string, limit int64) error {
	f.call = strings.Join([]string{"set", user, category, time.Duration(limit).String()}, " ")
	return f.err
}
func (f *fakeBudgets) Budgets(_ context.Context, user string, month time.Time) ([]budgets.Budget, error) {
	f.call = "list " + user + " " + month.Format(time.DateOnly)
	return []budgets.Budget{{CategoryID: category, CategoryName: "Food", Limit: 1000, Spent: 855}}, f.err
}
func (f *fakeBudgets) DeleteBudget(_ context.Context, user, category string) error {
	f.call = "delete " + user + " " + category
	return f.err
}
func (f *fakeBudgets) Alerts(_ context.Context, user string, unread bool) ([]budgets.Alert, error) {
	f.call = "alerts " + user
	if unread {
		return nil, f.err
	}
	day := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	return []budgets.Alert{{ID: "a", CategoryID: category, CategoryName: "Food", Month: day, Threshold: 80, Limit: 1000, Spent: 855, CreatedAt: day}}, f.err
}
func (f *fakeBudgets) MarkAlertRead(_ context.Context, user, id string) error {
	f.call = "read " + user + " " + id
	return f.err
}

func send(method, path, body, accessToken string, store *fakeBudgets) (*httptest.ResponseRecorder, string) {
	var logs bytes.Buffer
	request := httptest.NewRequest(method, path, strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	if accessToken != "" {
		request.Header.Set("Authorization", "Bearer "+accessToken)
	}
	response := httptest.NewRecorder()
	NewHandler(Dependencies{Tokens: fakeTokens{}, Budgets: store, Logger: slog.New(slog.NewJSONHandler(&logs, nil))}).ServeHTTP(response, request)
	return response, logs.String()
}

func TestRequests(t *testing.T) {
	budget := `[{"categoryId":"` + category + `","categoryName":"Food","limit":1000,"spent":855,"percent":85}]`
	alert := `[{"id":"a","categoryId":"` + category + `","categoryName":"Food","month":"2026-12","threshold":80,"limit":1000,"spent":855,"createdAt":"2026-12-01T00:00:00Z","read":false}]`
	tests := []struct {
		method, path, body string
		status             int
		call, answer       string
	}{
		{"GET", "/api/v1/budgets?month=2026-12", "", 200, "list ana 2026-12-01", budget},
		{"PUT", "/api/v1/budgets/" + category, `{"limit":1000}`, 204, "set ana " + category + " 1µs", ""},
		{"DELETE", "/api/v1/budgets/" + category, "", 204, "delete ana " + category, ""},
		{"GET", "/api/v1/budget-alerts", "", 200, "alerts ana", alert},
		{"GET", "/api/v1/budget-alerts?unread=true", "", 200, "alerts ana", "[]"},
		{"POST", "/api/v1/budget-alerts/" + category + "/read", "", 204, "read ana " + category, ""},
	}
	for _, tt := range tests {
		t.Run(tt.method+" "+tt.path, func(t *testing.T) {
			store := &fakeBudgets{}
			response, _ := send(tt.method, tt.path, tt.body, "good", store)
			if response.Code != tt.status || store.call != tt.call || strings.TrimSpace(response.Body.String()) != tt.answer {
				t.Errorf("status = %d, call = %q, body = %s", response.Code, store.call, response.Body)
			}
			for accessToken, want := range map[string]int{"": 401, "bad": 401, "unchecked": 503} {
				store := &fakeBudgets{}
				response, _ := send(tt.method, tt.path, tt.body, accessToken, store)
				expectProblem(t, response, want)
				if store.call != "" {
					t.Errorf("token %q reached the store", accessToken)
				}
			}
			response, logs := send(tt.method, tt.path, tt.body, "good", &fakeBudgets{err: errors.New("db exploded")})
			expectProblem(t, response, 500)
			if strings.Contains(response.Body.String(), "exploded") || !strings.Contains(logs, "exploded") {
				t.Error("internal details belong in the log, not in the answer")
			}
		})
	}
}

func TestInvalidRequests(t *testing.T) {
	tests := []struct{ method, path, body, field string }{
		{"GET", "/api/v1/budgets", "", "month"},
		{"GET", "/api/v1/budgets?month=2026-13", "", "month"},
		{"GET", "/api/v1/budgets?month=2026-12-01", "", "month"},
		{"PUT", "/api/v1/budgets/food", `{"limit":1}`, "categoryId"},
		{"PUT", "/api/v1/budgets/" + category, `{"limit":0}`, "limit"},
		{"PUT", "/api/v1/budgets/" + category, `{}`, "limit"},
		{"PUT", "/api/v1/budgets/" + category, `{"limit":100000000000001}`, "limit"},
		{"PUT", "/api/v1/budgets/" + category, `{"limit":1.5}`, ""},
		{"PUT", "/api/v1/budgets/" + category, `{"limit":1,"userId":"budi"}`, ""},
		{"DELETE", "/api/v1/budgets/food", "", "categoryId"},
		{"GET", "/api/v1/budget-alerts?unread=yes", "", "unread"},
		{"POST", "/api/v1/budget-alerts/1/read", "", "id"},
	}
	for _, tt := range tests {
		t.Run(tt.method+" "+tt.path+" "+tt.body, func(t *testing.T) {
			store := &fakeBudgets{}
			response, _ := send(tt.method, tt.path, tt.body, "good", store)
			p := expectProblem(t, response, http.StatusBadRequest)
			if (tt.field == "") != (len(p.Errors) == 0) || tt.field != "" && p.Errors[0].Field != tt.field || store.call != "" {
				t.Errorf("errors = %+v, call = %q", p.Errors, store.call)
			}
		})
	}
}

func TestTranslatesErrors(t *testing.T) {
	response, _ := send("PUT", "/api/v1/budgets/"+category, `{"limit":1}`, "good", &fakeBudgets{err: budgets.ErrCategory})
	if p := expectProblem(t, response, 400); len(p.Errors) != 1 || p.Errors[0].Field != "categoryId" {
		t.Errorf("errors = %+v", p.Errors)
	}
	response, _ = send("DELETE", "/api/v1/budgets/"+category, "", "good", &fakeBudgets{err: budgets.ErrNotFound})
	expectProblem(t, response, 404)
	response, _ = send("POST", "/api/v1/budget-alerts/"+category+"/read", "", "good", &fakeBudgets{err: budgets.ErrNotFound})
	expectProblem(t, response, 404)
}

func TestHealth(t *testing.T) {
	for want, err := range map[int]error{200: nil, 503: errors.New("secret detail")} {
		response := httptest.NewRecorder()
		NewHandler(Dependencies{DB: fakeDB{err}, Logger: slog.New(slog.DiscardHandler)}).ServeHTTP(response, httptest.NewRequest("GET", "/healthz", nil))
		if response.Code != want || response.Body.Len() != 0 {
			t.Errorf("status = %d, body = %q, want %d", response.Code, response.Body, want)
		}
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
	return p
}
