// Package httpapi translates between HTTP and the rest of the service.
package httpapi

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"finance/budget-service/internal/budgets"
	"finance/budget-service/internal/token"
)

// Pinger reports whether the database can be reached.
type Pinger interface {
	Ping(ctx context.Context) error
}

// TokenVerifier checks access tokens. The real one is token.Keys.
type TokenVerifier interface {
	// Verify returns token.ErrNoKeys if it cannot check tokens at the moment.
	Verify(ctx context.Context, accessToken string) (userID string, err error)
}

// Budgets stores budgets and alerts. The real one is postgres.Store.
type Budgets interface {
	SetBudget(ctx context.Context, userID, categoryID string, limit int64) error
	Budgets(ctx context.Context, userID string, month time.Time) ([]budgets.Budget, error)
	DeleteBudget(ctx context.Context, userID, categoryID string) error
	Alerts(ctx context.Context, userID string, unreadOnly bool) ([]budgets.Alert, error)
	MarkAlertRead(ctx context.Context, userID, alertID string) error
}

// Dependencies is everything the handlers need.
type Dependencies struct {
	DB      Pinger
	Tokens  TokenVerifier
	Budgets Budgets
	Logger  *slog.Logger
}

const requestTimeout = 10 * time.Second

// NewHandler returns the handler for every route of the service.
func NewHandler(d Dependencies) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", d.health)
	mux.HandleFunc("GET /api/v1/budgets", d.signedIn(d.list))
	mux.HandleFunc("PUT /api/v1/budgets/{categoryId}", d.signedIn(d.set))
	mux.HandleFunc("DELETE /api/v1/budgets/{categoryId}", d.signedIn(d.remove))
	mux.HandleFunc("GET /api/v1/budget-alerts", d.signedIn(d.alerts))
	mux.HandleFunc("POST /api/v1/budget-alerts/{id}/read", d.signedIn(d.readAlert))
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

// signedIn runs next only if the request has a valid access token. The user ID
// always comes from the token, so nobody can ask for someone else's data. The
// gateway already checked the token, but this service does not rely on that.
func (d Dependencies) signedIn(next func(w http.ResponseWriter, r *http.Request, userID string)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		scheme, accessToken, _ := strings.Cut(r.Header.Get("Authorization"), " ")
		if !strings.EqualFold(scheme, "Bearer") || accessToken == "" {
			w.Header().Set("WWW-Authenticate", "Bearer")
			writeProblem(w, http.StatusUnauthorized, "Please log in.")
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), requestTimeout)
		defer cancel()
		userID, err := d.Tokens.Verify(ctx, accessToken)
		switch {
		case err == nil:
			next(w, r.WithContext(ctx), userID)
		case errors.Is(err, token.ErrNoKeys):
			// Not 401: the token may be fine, so the user should not be logged out.
			w.Header().Set("Retry-After", "5")
			writeProblem(w, http.StatusServiceUnavailable, "Logins cannot be checked at the moment. Please try again later.")
		default:
			w.Header().Set("WWW-Authenticate", `Bearer error="invalid_token"`)
			writeProblem(w, http.StatusUnauthorized, "The access token is invalid or expired.")
		}
	}
}

// failed answers a request that ended with an error.
func (d Dependencies) failed(w http.ResponseWriter, r *http.Request, err error) {
	if errors.Is(err, budgets.ErrNotFound) {
		writeProblem(w, http.StatusNotFound, "This does not exist.")
		return
	}
	d.Logger.ErrorContext(r.Context(), "request failed", "method", r.Method, "path", r.URL.Path, "error", err)
	writeProblem(w, http.StatusInternalServerError, "Something went wrong. Please try again.")
}
