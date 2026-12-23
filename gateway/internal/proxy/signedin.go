package proxy

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"finance/gateway/internal/token"
)

// TokenVerifier checks access tokens. The real one is token.Keys.
type TokenVerifier interface {
	// Verify returns token.ErrNoKeys if it cannot check tokens at the moment.
	Verify(ctx context.Context, accessToken string) error
}

// signedIn passes a request on only if it has a valid access token. The token
// goes along, because every service checks it again. The gateway keeps bad
// requests away from the services, but it is not the only lock on the door.
func signedIn(tokens TokenVerifier, logger *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		scheme, accessToken, _ := strings.Cut(r.Header.Get("Authorization"), " ")
		if !strings.EqualFold(scheme, "Bearer") || accessToken == "" {
			w.Header().Set("WWW-Authenticate", "Bearer")
			writeProblem(w, http.StatusUnauthorized, "Please log in.")
			return
		}
		err := tokens.Verify(r.Context(), accessToken)
		switch {
		case err == nil:
			next.ServeHTTP(w, r)
		case errors.Is(err, token.ErrNoKeys):
			// Not 401: the token may be fine, so the user should not be logged out.
			logger.Error("cannot check access tokens", "error", err)
			w.Header().Set("Retry-After", "5")
			writeProblem(w, http.StatusServiceUnavailable, "Logins cannot be checked at the moment. Please try again later.")
		default:
			// The reason never contains the token itself.
			logger.Info("refused an access token", "method", r.Method, "path", r.URL.Path, "reason", err)
			w.Header().Set("WWW-Authenticate", `Bearer error="invalid_token"`)
			writeProblem(w, http.StatusUnauthorized, "The access token is invalid or expired.")
		}
	})
}
