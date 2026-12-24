package users

import (
	"context"
	"fmt"
	"time"

	"finance/user-service/internal/outbox"

	"github.com/google/uuid"
)

// Store saves users.
type Store interface {
	// CreateUser must save the user and the event together or not at all, and
	// return ErrEmailTaken for a duplicate email address.
	CreateUser(ctx context.Context, user User, passwordHash string, event outbox.Event) error
	// FindUser returns ErrNotFound for an unknown ID.
	FindUser(ctx context.Context, id string) (User, error)
	// UpdateProfile changes only the fields that are set and returns the
	// result, or ErrNotFound for an unknown ID. It gives the changed user to
	// announce, and must save the change and that event together or not at all.
	UpdateProfile(ctx context.Context, id string, change ProfileChange, announce func(User) (outbox.Event, error)) (User, error)
}

// Hasher turns a password into a hash that is safe to store.
type Hasher interface {
	Hash(ctx context.Context, password string) (string, error)
}

// Service carries out the operations on user accounts.
type Service struct {
	store  Store
	hasher Hasher
	now    func() time.Time
}

// NewService returns a Service.
func NewService(store Store, hasher Hasher) *Service {
	return &Service{store: store, hasher: hasher, now: time.Now}
}

// Registration is what a new user fills in.
type Registration struct {
	Email       string
	Password    string
	DisplayName string
	Currency    string
	Timezone    string
}

// Register creates a user and the event that announces it.
func (s *Service) Register(ctx context.Context, input Registration) (User, error) {
	input, err := input.normalize()
	if err != nil {
		return User{}, err
	}
	hash, err := s.hasher.Hash(ctx, input.Password)
	if err != nil {
		return User{}, fmt.Errorf("hash password: %w", err)
	}
	user := User{
		ID:          uuid.NewString(),
		Email:       input.Email,
		DisplayName: input.DisplayName,
		Currency:    input.Currency,
		Timezone:    input.Timezone,
		Version:     1,
		// PostgreSQL keeps microseconds, so drop the rest to match it.
		CreatedAt: s.now().UTC().Truncate(time.Microsecond),
	}
	event, err := newEvent(RegisteredTopic, user, user.CreatedAt)
	if err != nil {
		return User{}, err
	}
	if err := s.store.CreateUser(ctx, user, hash, event); err != nil {
		return User{}, fmt.Errorf("save user: %w", err)
	}
	return user, nil
}
