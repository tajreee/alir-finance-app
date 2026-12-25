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

// Dependencies is everything the handlers need.
type Dependencies struct {
	DB      Pinger
	Users   Users
	Auth    Authenticator
	Tokens  TokenVerifier
	Limiter Limiter
	KeySet  []byte // public keys as a JSON Web Key Set
	Logger  *slog.Logger
	// TrustedProxy is the host name or IP address of the gateway. Empty means
	// that there is none.
	TrustedProxy string
	// RegistrationClosed refuses new users.
	RegistrationClosed bool
}

// NewHandler returns the handler for every route of the service.
func NewHandler(d Dependencies) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", d.health)
	mux.HandleFunc("GET /.well-known/jwks.json", d.keySet)
	mux.HandleFunc("POST /api/v1/auth/register", d.register)
	mux.HandleFunc("POST /api/v1/auth/login", d.login)
	mux.HandleFunc("POST /api/v1/auth/refresh", d.refresh)
	mux.HandleFunc("POST /api/v1/auth/logout", d.logout)
	mux.HandleFunc("GET /api/v1/users/me", d.signedIn(d.getMe))
	mux.HandleFunc("PATCH /api/v1/users/me", d.signedIn(d.updateMe))
	return mux
}

func (d Dependencies) health(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	if err := d.DB.Ping(ctx); err != nil {
		// The details go to the log only, not to whoever is calling.
		d.Logger.ErrorContext(ctx, "health check failed", "error", err)
		w.WriteHeader(http.StatusServiceUnavailable)
		return
	}
	w.WriteHeader(http.StatusOK)
}

// keySet lets other services check access tokens without calling this service
// for every request.
func (d Dependencies) keySet(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "public, max-age=300")
	_, _ = w.Write(d.KeySet)
}
