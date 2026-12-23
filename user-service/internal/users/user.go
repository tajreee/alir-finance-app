// Package users contains the rules for user accounts. It knows nothing about
// HTTP, PostgreSQL or Solace.
package users

import (
	"errors"
	"time"
)

// User is a registered person, without the password hash.
type User struct {
	ID          string
	Email       string
	DisplayName string
	Currency    string
	Timezone    string
	Version     int
	CreatedAt   time.Time
}

// ErrEmailTaken means another user already registered the email address.
var ErrEmailTaken = errors.New("email address is already registered")

// FieldError describes one invalid input field.
type FieldError struct {
	Field   string
	Message string
}

// ValidationError lists every invalid field, so a form can show them together.
type ValidationError struct{ Fields []FieldError }

func (e *ValidationError) Error() string { return "invalid user data" }
