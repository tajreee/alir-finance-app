package postgres

import (
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"finance/user-service/internal/auth"

	"github.com/jackc/pgx/v5/pgxpool"
)

func newTestSession(t *testing.T, lifetime time.Duration) (store *SessionStore, pool *pgxpool.Pool, userID string) {
	t.Helper()
	userStore, pool := newTestStore(t)
	user, event := newUser("ana@example.com")
	if err := userStore.CreateUser(t.Context(), user, "the hash", event); err != nil {
		t.Fatal(err)
	}
	store = NewSessionStore(pool)
	if err := store.CreateSession(t.Context(), user.ID, []byte("token 1"), time.Now().Add(lifetime)); err != nil {
		t.Fatal(err)
	}
	return store, pool, user.ID
}

func TestCredentials(t *testing.T) {
	store, _, userID := newTestSession(t, time.Hour)
	id, hash, err := store.Credentials(t.Context(), "ana@example.com")
	if err != nil || id != userID || hash != "the hash" {
		t.Errorf("id = %q, hash = %q, error = %v", id, hash, err)
	}
	if _, _, err := store.Credentials(t.Context(), "budi@example.com"); !errors.Is(err, auth.ErrUserNotFound) {
		t.Errorf("error = %v, want ErrUserNotFound", err)
	}
}

func TestUsingATokenTwiceEndsTheSession(t *testing.T) {
	store, _, userID := newTestSession(t, time.Hour)
	rotate := func(old, next string) error {
		id, expiresAt, err := store.RotateToken(t.Context(), []byte(old), []byte(next))
		if err == nil && (id != userID || time.Until(expiresAt) <= 0) {
			t.Errorf("user = %q, expires at %v", id, expiresAt)
		}
		return err
	}
	if err := rotate("token 1", "token 2"); err != nil {
		t.Fatal(err)
	}
	if err := rotate("token 2", "token 3"); err != nil {
		t.Fatal(err)
	}
	if err := rotate("token 1", "stolen"); !errors.Is(err, auth.ErrTokenReused) {
		t.Fatalf("error = %v, want ErrTokenReused", err)
	}
	// The newest token was fine, but it belongs to the same session.
	if err := rotate("token 3", "token 4"); !errors.Is(err, auth.ErrInvalidSession) {
		t.Errorf("error = %v, want ErrInvalidSession", err)
	}
}

func TestInvalidSessions(t *testing.T) {
	store, _, userID := newTestSession(t, -time.Second)
	if _, _, err := store.RotateToken(t.Context(), []byte("token 1"), []byte("x")); !errors.Is(err, auth.ErrInvalidSession) {
		t.Errorf("expired: error = %v", err)
	}
	if _, _, err := store.RotateToken(t.Context(), []byte("unknown"), []byte("x")); !errors.Is(err, auth.ErrInvalidSession) {
		t.Errorf("unknown: error = %v", err)
	}
	if err := store.CreateSession(t.Context(), userID, []byte("other"), time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if err := store.RevokeSession(t.Context(), []byte("other")); err != nil {
		t.Fatal(err)
	}
	if _, _, err := store.RotateToken(t.Context(), []byte("other"), []byte("x")); !errors.Is(err, auth.ErrInvalidSession) || errors.Is(err, auth.ErrTokenReused) {
		t.Errorf("logged out: error = %v", err)
	}
	if err := store.RevokeSession(t.Context(), []byte("unknown")); err != nil {
		t.Errorf("logging out twice: %v", err)
	}
}

func TestNewSessionRemovesExpiredOnes(t *testing.T) {
	store, pool, userID := newTestSession(t, -time.Second)
	if err := store.CreateSession(t.Context(), userID, []byte("new"), time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	var sessions, tokens int
	if err := pool.QueryRow(t.Context(), `SELECT (SELECT count(*) FROM sessions), (SELECT count(*) FROM refresh_tokens)`).Scan(&sessions, &tokens); err != nil {
		t.Fatal(err)
	}
	if sessions != 1 || tokens != 1 {
		t.Errorf("%d sessions and %d tokens, want 1 and 1", sessions, tokens)
	}
}

func TestOnlyOneOfManySimultaneousRefreshesWins(t *testing.T) {
	store, _, _ := newTestSession(t, time.Hour)
	const attempts = 8
	results := make([]error, attempts)
	var wg sync.WaitGroup
	for i := range attempts {
		wg.Go(func() {
			_, _, results[i] = store.RotateToken(t.Context(), []byte("token 1"), fmt.Appendf(nil, "next %d", i))
		})
	}
	wg.Wait()
	won := 0
	for _, err := range results {
		if err == nil {
			won++
		} else if !errors.Is(err, auth.ErrInvalidSession) {
			t.Errorf("error = %v, want ErrInvalidSession", err)
		}
	}
	if won != 1 {
		t.Errorf("%d refreshes succeeded, want 1", won)
	}
}
