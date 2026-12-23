package postgres

import (
	"context"
	"errors"
	"fmt"

	"finance/user-service/internal/outbox"
	"finance/user-service/internal/users"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// UserStore saves users. It implements users.Store.
type UserStore struct{ pool *pgxpool.Pool }

// NewUserStore returns a UserStore.
func NewUserStore(pool *pgxpool.Pool) *UserStore { return &UserStore{pool} }

// CreateUser saves the user and its event in one transaction: either both are
// saved or neither is.
func (s *UserStore) CreateUser(ctx context.Context, user users.User, passwordHash string, event outbox.Event) error {
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `
			INSERT INTO users (id, email, display_name, password_hash, currency, timezone, version, created_at, updated_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $8)`,
			user.ID, user.Email, user.DisplayName, passwordHash, user.Currency, user.Timezone, user.Version, user.CreatedAt)
		if err != nil {
			return fmt.Errorf("insert user: %w", err)
		}
		_, err = tx.Exec(ctx, `INSERT INTO outbox_events (id, topic, payload) VALUES ($1, $2, $3)`,
			event.ID, event.Topic, event.Payload)
		if err != nil {
			return fmt.Errorf("insert event: %w", err)
		}
		return nil
	})
	// The database decides who was first, so two simultaneous registrations
	// with the same address cannot both succeed.
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "users_email_key" {
		return users.ErrEmailTaken
	}
	return err
}
