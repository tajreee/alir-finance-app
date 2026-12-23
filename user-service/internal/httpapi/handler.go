// Package httpapi translates between HTTP and the rest of the service.
package httpapi

import (
	"context"
	"log/slog"
	"net/http"
	"time"
)

// Pinger reports whether the database can be reached. The real one is the
// PostgreSQL pool. Tests use a fake.
type Pinger interface {
	Ping(ctx context.Context) error
}

// NewHandler returns the handler for every route of the service.
func NewHandler(db Pinger, registrar Registrar, logger *slog.Logger) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", health(db, logger))
	mux.HandleFunc("POST /api/v1/auth/register", register(registrar, logger))
	return mux
}

func health(db Pinger, logger *slog.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if err := db.Ping(ctx); err != nil {
			// The details go to the log only, not to whoever is calling.
			logger.ErrorContext(ctx, "health check failed", "error", err)
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusOK)
	}
}
