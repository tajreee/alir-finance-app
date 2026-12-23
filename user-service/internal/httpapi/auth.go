package httpapi

import (
	"context"
	"errors"
	"net/http"
	"time"
	"unicode/utf8"

	"finance/user-service/internal/auth"
	"finance/user-service/internal/users"
)

// Authenticator logs users in and out. The real one is auth.Service.
type Authenticator interface {
	Login(ctx context.Context, email, password string) (auth.Tokens, error)
	Refresh(ctx context.Context, refreshToken string) (auth.Tokens, error)
	Logout(ctx context.Context, refreshToken string) error
}

const (
	refreshCookie  = "refresh_token"
	requestTimeout = 10 * time.Second
)

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type tokenResponse struct {
	AccessToken string `json:"accessToken"`
	TokenType   string `json:"tokenType"`
	ExpiresIn   int    `json:"expiresIn"`
}

func (d Dependencies) login(w http.ResponseWriter, r *http.Request) {
	address := d.clientAddress(r)
	if !d.allowed(w, r, loginPerAddress, address) {
		return
	}
	var body loginRequest
	if !readJSON(w, r, &body) {
		return
	}
	var problems []fieldProblem
	if body.Email == "" || len(body.Email) > 254 {
		problems = append(problems, fieldProblem{"email", "must be 1 to 254 characters long"})
	}
	if n := utf8.RuneCountInString(body.Password); n == 0 || n > 128 {
		problems = append(problems, fieldProblem{"password", "must be 1 to 128 characters long"})
	}
	if problems != nil {
		writeProblem(w, http.StatusBadRequest, "Some fields are invalid.", problems...)
		return
	}
	if !d.allowed(w, r, loginPerAccount, users.NormalizeEmail(body.Email)+" "+address) {
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), requestTimeout)
	defer cancel()
	tokens, err := d.Auth.Login(ctx, body.Email, body.Password)
	switch {
	case err == nil:
		writeTokens(w, tokens)
	case errors.Is(err, auth.ErrInvalidCredentials):
		writeProblem(w, http.StatusUnauthorized, "The email or password is wrong.")
	default:
		d.internalError(w, r, "login failed", err)
	}
}

func (d Dependencies) refresh(w http.ResponseWriter, r *http.Request) {
	if !d.allowed(w, r, sessionPerAddress, d.clientAddress(r)) {
		return
	}
	cookie, err := r.Cookie(refreshCookie)
	if err != nil || cookie.Value == "" {
		writeProblem(w, http.StatusUnauthorized, "Please log in.")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), requestTimeout)
	defer cancel()
	tokens, err := d.Auth.Refresh(ctx, cookie.Value)
	switch {
	case err == nil:
		writeTokens(w, tokens)
	case errors.Is(err, auth.ErrInvalidSession):
		if errors.Is(err, auth.ErrTokenReused) {
			d.Logger.WarnContext(ctx, "a refresh token was used twice, the session is revoked")
		}
		clearRefreshCookie(w)
		writeProblem(w, http.StatusUnauthorized, "The session has ended. Please log in again.")
	default:
		// Keep the cookie: the session may still be fine.
		d.internalError(w, r, "refresh failed", err)
	}
}

func (d Dependencies) logout(w http.ResponseWriter, r *http.Request) {
	if !d.allowed(w, r, sessionPerAddress, d.clientAddress(r)) {
		return
	}
	if cookie, err := r.Cookie(refreshCookie); err == nil && cookie.Value != "" {
		ctx, cancel := context.WithTimeout(r.Context(), requestTimeout)
		defer cancel()
		if err := d.Auth.Logout(ctx, cookie.Value); err != nil {
			d.internalError(w, r, "logout failed", err)
			return
		}
	}
	clearRefreshCookie(w)
	w.WriteHeader(http.StatusNoContent)
}

func writeTokens(w http.ResponseWriter, tokens auth.Tokens) {
	setRefreshCookie(w, tokens.Refresh, max(1, int(time.Until(tokens.RefreshExpiresAt).Seconds())))
	writeJSON(w, http.StatusOK, "application/json", tokenResponse{
		tokens.Access, "Bearer", int(tokens.AccessExpiresIn.Seconds()),
	})
}

func clearRefreshCookie(w http.ResponseWriter) { setRefreshCookie(w, "", -1) }

func setRefreshCookie(w http.ResponseWriter, value string, maxAge int) {
	http.SetCookie(w, &http.Cookie{
		Name:     refreshCookie,
		Value:    value,
		Path:     "/api/v1/auth", // not sent with any other request
		MaxAge:   maxAge,
		HttpOnly: true,                    // scripts on the page cannot read it
		Secure:   true,                    // only over HTTPS; browsers make an exception for localhost
		SameSite: http.SameSiteStrictMode, // other websites cannot use it
	})
}

func (d Dependencies) internalError(w http.ResponseWriter, r *http.Request, message string, err error) {
	d.Logger.ErrorContext(r.Context(), message, "error", err)
	writeProblem(w, http.StatusInternalServerError, "Something went wrong. Please try again.")
}
