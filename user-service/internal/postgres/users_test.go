package postgres

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"finance/user-service/internal/outbox"
	"finance/user-service/internal/users"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/santhosh-tekuri/jsonschema/v6"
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

func TestFindAndUpdateUser(t *testing.T) {
	store, pool := newTestStore(t)
	want, event := newUser("ana@example.com")
	other, otherEvent := newUser("budi@example.com")
	if err := errors.Join(store.CreateUser(t.Context(), want, "hash", event), store.CreateUser(t.Context(), other, "hash", otherEvent)); err != nil {
		t.Fatal(err)
	}
	if got, err := store.FindUser(t.Context(), want.ID); err != nil || got != want {
		t.Errorf("found %+v, error = %v, want %+v", got, err, want)
	}

	announce := func(u users.User) (outbox.Event, error) {
		return outbox.Event{ID: uuid.NewString(), Topic: users.UpdatedTopic, Payload: fmt.Appendf(nil, `{"version": %d}`, u.Version)}, nil
	}
	name, zone := "Ana Baru", "Asia/Makassar"
	want.DisplayName, want.Version = name, 2
	if got, err := store.UpdateProfile(t.Context(), want.ID, users.ProfileChange{DisplayName: &name}, announce); err != nil || got != want {
		t.Errorf("updated %+v, error = %v, want %+v", got, err, want)
	}
	want.Timezone, want.Version = zone, 3
	if got, err := store.UpdateProfile(t.Context(), want.ID, users.ProfileChange{Timezone: &zone}, announce); err != nil || got != want {
		t.Errorf("updated %+v, error = %v, want %+v", got, err, want)
	}
	if got, err := store.FindUser(t.Context(), other.ID); err != nil || got != other {
		t.Errorf("another user changed: %+v, error = %v", got, err)
	}

	var versions string
	err := pool.QueryRow(t.Context(), `SELECT string_agg(payload ->> 'version', ',' ORDER BY position) FROM outbox_events WHERE topic = $1`, users.UpdatedTopic).Scan(&versions)
	if err != nil || versions != "2,3" {
		t.Errorf("announced versions %q, error = %v, want 2,3", versions, err)
	}

	// Without the event, the change must not be saved either.
	broken := func(users.User) (outbox.Event, error) { return outbox.Event{}, errors.New("no event") }
	if _, err := store.UpdateProfile(t.Context(), want.ID, users.ProfileChange{DisplayName: &zone}, broken); err == nil {
		t.Error("a change without an event was accepted")
	}
	if got, err := store.FindUser(t.Context(), want.ID); err != nil || got != want {
		t.Errorf("the change was saved without its event: %+v, error = %v", got, err)
	}

	unknown := uuid.NewString()
	if _, err := store.FindUser(t.Context(), unknown); !errors.Is(err, users.ErrNotFound) {
		t.Errorf("find unknown: error = %v", err)
	}
	if _, err := store.UpdateProfile(t.Context(), unknown, users.ProfileChange{DisplayName: &name}, announce); !errors.Is(err, users.ErrNotFound) {
		t.Errorf("update unknown: error = %v", err)
	}
}

// Users who changed their profile before the event existed are announced once.
func TestMigrationAnnouncesEarlierChanges(t *testing.T) {
	pool := newTestPool(t)
	if _, err := Migrate(t.Context(), pool); err != nil {
		t.Fatal(err)
	}
	store := NewUserStore(pool)
	ana, event := newUser("ana@example.com")
	budi, otherEvent := newUser("budi@example.com")
	ana.Version, ana.Timezone = 3, "Asia/Makassar"
	if err := errors.Join(store.CreateUser(t.Context(), ana, "hash", event), store.CreateUser(t.Context(), budi, "hash", otherEvent)); err != nil {
		t.Fatal(err)
	}
	migration, err := os.ReadFile("migrations/00004_announce_changed_profiles.sql")
	if err != nil {
		t.Fatal(err)
	}
	up, _, _ := strings.Cut(string(migration), "-- +goose Down")
	if _, err := pool.Exec(t.Context(), up); err != nil {
		t.Fatal(err)
	}
	var id string
	var payload []byte
	if err := pool.QueryRow(t.Context(), `SELECT id, payload FROM outbox_events WHERE topic = $1`, users.UpdatedTopic).Scan(&id, &payload); err != nil {
		t.Fatal(err)
	}
	compiler := jsonschema.NewCompiler()
	compiler.AssertFormat()
	schema, err := compiler.Compile("../../../contracts/events/user.account.updated.v1.schema.json")
	if err != nil {
		t.Fatal(err)
	}
	got, err := jsonschema.UnmarshalJSON(bytes.NewReader(payload))
	if err != nil {
		t.Fatal(err)
	}
	if err := schema.Validate(got); err != nil {
		t.Error(err)
	}
	if !strings.Contains(string(payload), id) || !strings.Contains(string(payload), ana.ID) || !strings.Contains(string(payload), "Asia/Makassar") {
		t.Errorf("payload = %s", payload)
	}
}
