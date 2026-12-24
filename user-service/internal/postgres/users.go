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
		return insertEvent(ctx, tx, event)
	})
	// The database decides who was first, so two simultaneous registrations
	// with the same address cannot both succeed.
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "users_email_key" {
		return users.ErrEmailTaken
	}
	return err
}

const userColumns = `id::text, email, display_name, currency, timezone, version, created_at`

// FindUser returns a user by ID.
func (s *UserStore) FindUser(ctx context.Context, id string) (users.User, error) {
	return scanUser(s.pool.QueryRow(ctx, `SELECT `+userColumns+` FROM users WHERE id = $1`, id))
}

// UpdateProfile changes the fields that are set. COALESCE keeps the current
// value when the new one is NULL. Doing it in one statement means that two
// simultaneous changes to different fields cannot undo each other.
func (s *UserStore) UpdateProfile(ctx context.Context, id string, change users.ProfileChange, announce func(users.User) (outbox.Event, error)) (user users.User, err error) {
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		user, err = scanUser(tx.QueryRow(ctx, `
			UPDATE users SET
				display_name = COALESCE($2, display_name),
				timezone     = COALESCE($3, timezone),
				version      = version + 1,
				updated_at   = now()
			WHERE id = $1
			RETURNING `+userColumns, id, change.DisplayName, change.Timezone))
		if err != nil {
			return err
		}
		event, err := announce(user) // only now is the new version known
		if err != nil {
			return err
		}
		return insertEvent(ctx, tx, event)
	})
	if err != nil {
		return users.User{}, err
	}
	return user, nil
}

func insertEvent(ctx context.Context, tx pgx.Tx, event outbox.Event) error {
	_, err := tx.Exec(ctx, `INSERT INTO outbox_events (id, topic, payload) VALUES ($1, $2, $3)`, event.ID, event.Topic, event.Payload)
	if err != nil {
		return fmt.Errorf("insert event: %w", err)
	}
	return nil
}

func scanUser(row pgx.Row) (users.User, error) {
	var u users.User
	err := row.Scan(&u.ID, &u.Email, &u.DisplayName, &u.Currency, &u.Timezone, &u.Version, &u.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return users.User{}, users.ErrNotFound
	}
	u.CreatedAt = u.CreatedAt.UTC()
	return u, err
}
