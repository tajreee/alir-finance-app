package httpapi

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
)

type fakeDB struct{ err error }

func (f fakeDB) Ping(context.Context) error { return f.err }

func TestHealth(t *testing.T) {
	tests := []struct {
		name  string
		dbErr error
		want  int
	}{
		{"database reachable", nil, http.StatusOK},
		{"database down", errors.New("secret detail"), http.StatusServiceUnavailable},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := NewHandler(Dependencies{DB: fakeDB{tt.dbErr}, Logger: slog.New(slog.DiscardHandler)})
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/healthz", nil))

			if response.Code != tt.want {
				t.Errorf("status = %d, want %d", response.Code, tt.want)
			}
			if response.Body.Len() != 0 {
				t.Errorf("body should be empty, got %q", response.Body)
			}
		})
	}
}
