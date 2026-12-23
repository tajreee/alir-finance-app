package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"mime"
	"net/http"
	"time"

	"finance/user-service/internal/users"
)

// Registrar creates users. The real one is users.Service.
type Registrar interface {
	Register(ctx context.Context, input users.Registration) (users.User, error)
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

func register(registrar Registrar, logger *slog.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body registerRequest
		if !readJSON(w, r, &body) {
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
		defer cancel()
		user, err := registrar.Register(ctx, users.Registration(body))

		var invalid *users.ValidationError
		switch {
		case err == nil:
			// Log the ID only. The email address is personal data.
			logger.InfoContext(ctx, "user registered", "user_id", user.ID)
			writeJSON(w, http.StatusCreated, "application/json", userResponse{
				user.ID, user.Email, user.DisplayName, user.Currency, user.Timezone, user.CreatedAt,
			})
		case errors.As(err, &invalid):
			fields := make([]fieldProblem, len(invalid.Fields))
			for i, f := range invalid.Fields {
				fields[i] = fieldProblem(f)
			}
			writeProblem(w, http.StatusBadRequest, "Some fields are invalid.", fields...)
		case errors.Is(err, users.ErrEmailTaken):
			writeProblem(w, http.StatusConflict, "This email address is already registered.")
		default:
			logger.ErrorContext(ctx, "registration failed", "error", err)
			writeProblem(w, http.StatusInternalServerError, "Something went wrong. Please try again.")
		}
	}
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
