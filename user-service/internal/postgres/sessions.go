package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"finance/user-service/internal/auth"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// SessionStore keeps logins. It implements auth.Store.
type SessionStore struct{ pool *pgxpool.Pool }

// NewSessionStore returns a SessionStore.
func NewSessionStore(pool *pgxpool.Pool) *SessionStore { return &SessionStore{pool} }

// Credentials returns what is needed to check a login.
func (s *SessionStore) Credentials(ctx context.Context, email string) (userID, passwordHash string, err error) {
	err = s.pool.QueryRow(ctx, `SELECT id::text, password_hash FROM users WHERE email = $1`, email).Scan(&userID, &passwordHash)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", "", auth.ErrUserNotFound
	}
	return userID, passwordHash, err
}

// CreateSession starts a session with its first refresh token. It also removes
// the user's expired sessions, so they do not pile up.
func (s *SessionStore) CreateSession(ctx context.Context, userID string, tokenHash []byte, expiresAt time.Time) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `DELETE FROM sessions WHERE user_id = $1 AND expires_at <= now()`, userID); err != nil {
			return fmt.Errorf("delete expired sessions: %w", err)
		}
		_, err := tx.Exec(ctx, `
			WITH session AS (INSERT INTO sessions (user_id, expires_at) VALUES ($1, $2) RETURNING id)
			INSERT INTO refresh_tokens (token_hash, session_id) SELECT $3, id FROM session`,
			userID, expiresAt, tokenHash)
		if err != nil {
			return fmt.Errorf("insert session: %w", err)
		}
		return nil
	})
}

// RotateToken marks the old token as used and adds the new one.
func (s *SessionStore) RotateToken(ctx context.Context, oldHash, newHash []byte) (userID string, expiresAt time.Time, err error) {
	// Refusals are kept apart from err: returning an error from the function
	// below would undo the transaction, including the revocation.
	var refused error
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var sessionID string
		var used, active bool
		// The lock makes a second request with the same token wait here, and
		// then see that the token has been used.
		err := tx.QueryRow(ctx, `
			SELECT s.id::text, s.user_id::text, s.expires_at, t.used_at IS NOT NULL, s.revoked_at IS NULL AND s.expires_at > now()
			FROM refresh_tokens t JOIN sessions s ON s.id = t.session_id
			WHERE t.token_hash = $1
			FOR UPDATE`, oldHash).Scan(&sessionID, &userID, &expiresAt, &used, &active)
		if errors.Is(err, pgx.ErrNoRows) {
			refused = auth.ErrInvalidSession
			return nil
		}
		if err != nil {
			return fmt.Errorf("find refresh token: %w", err)
		}
		if !active {
			refused = auth.ErrInvalidSession
			return nil
		}
		if used {
			// Either the user or a thief has a newer token, and we cannot tell
			// who is who. End the session for both.
			refused = auth.ErrTokenReused
			if _, err := tx.Exec(ctx, `UPDATE sessions SET revoked_at = now() WHERE id = $1`, sessionID); err != nil {
				return fmt.Errorf("revoke session: %w", err)
			}
			return nil
		}
		if _, err := tx.Exec(ctx, `UPDATE refresh_tokens SET used_at = now() WHERE token_hash = $1`, oldHash); err != nil {
			return fmt.Errorf("mark refresh token as used: %w", err)
		}
		if _, err := tx.Exec(ctx, `INSERT INTO refresh_tokens (token_hash, session_id) VALUES ($1, $2)`, newHash, sessionID); err != nil {
			return fmt.Errorf("insert refresh token: %w", err)
		}
		return nil
	})
	if err = errors.Join(err, refused); err != nil {
		return "", time.Time{}, err
	}
	return userID, expiresAt, nil
}

// RevokeSession ends the session that the token belongs to.
func (s *SessionStore) RevokeSession(ctx context.Context, tokenHash []byte) error {
	_, err := s.pool.Exec(ctx, `
		UPDATE sessions SET revoked_at = now()
		WHERE revoked_at IS NULL AND id = (SELECT session_id FROM refresh_tokens WHERE token_hash = $1)`, tokenHash)
	return err
}
