package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"time"

	"finance/user-service/internal/users"
)

// Users manages user accounts. The real one is users.Service.
type Users interface {
	Register(ctx context.Context, input users.Registration) (users.User, error)
	Get(ctx context.Context, id string) (users.User, error)
	UpdateProfile(ctx context.Context, id string, change users.ProfileChange) (users.User, error)
}

type registerRequest struct {
	Email       string `json:"email"`
	Password    string `json:"password"`
	DisplayName string `json:"displayName"`
	Currency    string `json:"currency"`
	Timezone    string `json:"timezone"`
}

type userResponse struct {
	ID          string    `json:"id"`
	Email       string    `json:"email"`
	DisplayName string    `json:"displayName"`
	Currency    string    `json:"currency"`
	Timezone    string    `json:"timezone"`
	CreatedAt   time.Time `json:"createdAt"`
}

func (d Dependencies) register(w http.ResponseWriter, r *http.Request) {
	if d.RegistrationClosed {
		writeProblem(w, http.StatusForbidden, "This server does not accept new users.")
		return
	}
	if !d.allowed(w, r, registerPerAddress, d.clientAddress(r)) {
		return
	}
	var body registerRequest
	if !readJSON(w, r, &body) {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), requestTimeout)
	defer cancel()
	user, err := d.Users.Register(ctx, users.Registration(body))

	var invalid *users.ValidationError
	switch {
	case err == nil:
		// Log the ID only. The email address is personal data.
		d.Logger.InfoContext(ctx, "user registered", "user_id", user.ID)
		writeUser(w, http.StatusCreated, user)
	case errors.As(err, &invalid):
		writeInvalidFields(w, invalid)
	case errors.Is(err, users.ErrEmailTaken):
		writeProblem(w, http.StatusConflict, "This email address is already registered.")
	default:
		d.internalError(w, r, "registration failed", err)
	}
}

func writeUser(w http.ResponseWriter, status int, user users.User) {
	writeJSON(w, status, "application/json", userResponse{
		user.ID, user.Email, user.DisplayName, user.Currency, user.Timezone, user.CreatedAt,
	})
}

func writeInvalidFields(w http.ResponseWriter, invalid *users.ValidationError) {
	fields := make([]fieldProblem, len(invalid.Fields))
	for i, f := range invalid.Fields {
		fields[i] = fieldProblem(f)
	}
	writeProblem(w, http.StatusBadRequest, "Some fields are invalid.", fields...)
}

// readJSON decodes exactly one JSON object with only known fields. If that
// fails, it answers the request and returns false.
func readJSON(w http.ResponseWriter, r *http.Request, target any) bool {
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != "application/json" {
		writeProblem(w, http.StatusBadRequest, "The Content-Type must be application/json.")
		return false
	}
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10)) // 16 KiB
	decoder.DisallowUnknownFields()
	err = decoder.Decode(target)
	if err == nil {
		// Anything after the first value is a mistake.
		if _, err = decoder.Token(); err == io.EOF {
			return true
		}
	}
	writeProblem(w, http.StatusBadRequest, "The body must be one valid JSON object with only known fields.")
	return false
}
