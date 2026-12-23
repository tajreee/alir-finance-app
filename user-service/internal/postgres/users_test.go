package postgres

import (
	"errors"
	"sync"
	"testing"
	"time"

	"finance/user-service/internal/outbox"
	"finance/user-service/internal/users"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

func newTestStore(t *testing.T) (*UserStore, *pgxpool.Pool) {
	t.Helper()
	pool := newTestPool(t)
	if _, err := Migrate(t.Context(), pool); err != nil {
		t.Fatal(err)
	}
	return NewUserStore(pool), pool
}

func newUser(email string) (users.User, outbox.Event) {
	return users.User{
			ID: uuid.NewString(), Email: email, DisplayName: "Ana", Currency: "IDR",
			Timezone: "Asia/Jakarta", Version: 1, CreatedAt: time.Now().UTC().Truncate(time.Microsecond),
		}, outbox.Event{
			ID: uuid.NewString(), Topic: users.RegisteredTopic, Payload: []byte(`{"data": {"version": 1}}`),
		}
}

func expectRows(t *testing.T, pool *pgxpool.Pool, wantUsers, wantEvents int) {
	t.Helper()
	var gotUsers, gotEvents int
	err := pool.QueryRow(t.Context(), `SELECT (SELECT count(*) FROM users), (SELECT count(*) FROM outbox_events WHERE published_at IS NULL)`).Scan(&gotUsers, &gotEvents)
	if err != nil {
		t.Fatal(err)
	}
	if gotUsers != wantUsers || gotEvents != wantEvents {
		t.Errorf("%d users and %d waiting events, want %d and %d", gotUsers, gotEvents, wantUsers, wantEvents)
	}
}

func TestCreateUserSavesUserAndEvent(t *testing.T) {
	store, pool := newTestStore(t)
	user, event := newUser("ana@example.com")
	if err := store.CreateUser(t.Context(), user, "hash", event); err != nil {
		t.Fatal(err)
	}
	expectRows(t, pool, 1, 1)
	var createdAt time.Time
	var version string
	err := pool.QueryRow(t.Context(), `SELECT u.created_at, e.payload #>> '{data,version}' FROM users u, outbox_events e`).Scan(&createdAt, &version)
	if err != nil {
		t.Fatal(err)
	}
	if !createdAt.Equal(user.CreatedAt) || version != "1" {
		t.Errorf("created_at = %v, payload version = %q", createdAt, version)
	}
}

func TestCreateUserSavesNothingWhenEventFails(t *testing.T) {
	store, pool := newTestStore(t)
	user, event := newUser("ana@example.com")
	event.Payload = []byte("not json")
	if err := store.CreateUser(t.Context(), user, "hash", event); err == nil {
		t.Fatal("expected an error")
	}
	expectRows(t, pool, 0, 0)
}

func TestOnlyOneOfManySimultaneousRegistrationsWins(t *testing.T) {
	store, pool := newTestStore(t)
	const attempts = 8
	results := make([]error, attempts)
	var wg sync.WaitGroup
	for i := range attempts {
		wg.Go(func() {
			user, event := newUser("ana@example.com")
			results[i] = store.CreateUser(t.Context(), user, "hash", event)
		})
	}
	wg.Wait()
	created := 0
	for _, err := range results {
		if err == nil {
			created++
		} else if !errors.Is(err, users.ErrEmailTaken) {
			t.Errorf("error = %v, want ErrEmailTaken", err)
		}
	}
	if created != 1 {
		t.Errorf("%d registrations succeeded, want 1", created)
	}
	expectRows(t, pool, 1, 1)
}
