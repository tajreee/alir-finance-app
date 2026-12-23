package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"finance/user-service/internal/users"
)

// TokenVerifier checks access tokens. The real one is auth.Signer.
type TokenVerifier interface {
	Verify(token string) (userID string, err error)
}

// signedIn runs next only if the request has a valid access token. The user ID
// always comes from the token, never from the address or the body. That way
// nobody can ask for someone else's data.
func (d Dependencies) signedIn(next func(w http.ResponseWriter, r *http.Request, userID string)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		scheme, token, _ := strings.Cut(r.Header.Get("Authorization"), " ")
		if !strings.EqualFold(scheme, "Bearer") || token == "" {
			w.Header().Set("WWW-Authenticate", "Bearer")
			writeProblem(w, http.StatusUnauthorized, "Please log in.")
			return
		}
		userID, err := d.Tokens.Verify(token)
		if err != nil {
			refuseToken(w)
			return
		}
		next(w, r, userID)
	}
}

func refuseToken(w http.ResponseWriter) {
	w.Header().Set("WWW-Authenticate", `Bearer error="invalid_token"`)
	writeProblem(w, http.StatusUnauthorized, "The access token is invalid or expired.")
}

func (d Dependencies) getMe(w http.ResponseWriter, r *http.Request, userID string) {
	ctx, cancel := context.WithTimeout(r.Context(), requestTimeout)
	defer cancel()
	user, err := d.Users.Get(ctx, userID)
	d.writeProfile(w, r, user, err)
}

type updateRequest struct {
	DisplayName optionalString `json:"displayName"`
	Timezone    optionalString `json:"timezone"`
}

// optionalString tells a missing field (nil) from one that was sent. A null
// becomes an empty text, which is then refused as invalid.
type optionalString struct{ value *string }

func (o *optionalString) UnmarshalJSON(data []byte) error {
	o.value = new(string)
	return json.Unmarshal(data, o.value)
}

func (d Dependencies) updateMe(w http.ResponseWriter, r *http.Request, userID string) {
	var body updateRequest
	if !readJSON(w, r, &body) {
		return
	}
	change := users.ProfileChange{DisplayName: body.DisplayName.value, Timezone: body.Timezone.value}
	if change == (users.ProfileChange{}) {
		writeProblem(w, http.StatusBadRequest, "Send at least one of displayName and timezone.")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), requestTimeout)
	defer cancel()
	user, err := d.Users.UpdateProfile(ctx, userID, change)
	d.writeProfile(w, r, user, err)
}

func (d Dependencies) writeProfile(w http.ResponseWriter, r *http.Request, user users.User, err error) {
	var invalid *users.ValidationError
	switch {
	case err == nil:
		writeUser(w, http.StatusOK, user)
	case errors.As(err, &invalid):
		writeInvalidFields(w, invalid)
	case errors.Is(err, users.ErrNotFound):
		// The token is genuine, but its user no longer exists.
		refuseToken(w)
	default:
		d.internalError(w, r, "profile request failed", err)
	}
}
