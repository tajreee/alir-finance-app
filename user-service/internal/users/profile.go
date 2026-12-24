package users

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"finance/user-service/internal/outbox"
)

// ErrNotFound means there is no user with the given ID.
var ErrNotFound = errors.New("user not found")

// ProfileChange holds the new values. A nil field stays as it is. The currency
// is missing on purpose: changing it would make existing amounts wrong.
type ProfileChange struct {
	DisplayName *string
	Timezone    *string
}

// Get returns a user, or ErrNotFound.
func (s *Service) Get(ctx context.Context, id string) (User, error) {
	user, err := s.store.FindUser(ctx, id)
	if err != nil {
		return User{}, fmt.Errorf("find user: %w", err)
	}
	return user, nil
}

// UpdateProfile changes a user, announces it, and returns the result. It returns a
// *ValidationError for invalid values and ErrNotFound for an unknown user.
func (s *Service) UpdateProfile(ctx context.Context, id string, change ProfileChange) (User, error) {
	var problems []FieldError
	if change.DisplayName != nil {
		name := strings.TrimSpace(*change.DisplayName)
		change.DisplayName = &name
		if !validDisplayName(name) {
			problems = append(problems, FieldError{"displayName", displayNameRule})
		}
	}
	if change.Timezone != nil && !validTimezone(*change.Timezone) {
		problems = append(problems, FieldError{"timezone", timezoneRule})
	}
	if problems != nil {
		return User{}, &ValidationError{problems}
	}
	user, err := s.store.UpdateProfile(ctx, id, change, func(changed User) (outbox.Event, error) {
		return newEvent(UpdatedTopic, changed, s.now().UTC())
	})
	if err != nil {
		return User{}, fmt.Errorf("update user: %w", err)
	}
	return user, nil
}
