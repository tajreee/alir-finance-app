package users

import (
	"bytes"
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"finance/user-service/internal/outbox"

	"github.com/santhosh-tekuri/jsonschema/v6"
)

type fakeStore struct {
	err   error
	calls int
	user  User
	hash  string
	event outbox.Event

	change ProfileChange
}

func (f *fakeStore) CreateUser(_ context.Context, user User, hash string, event outbox.Event) error {
	f.calls++
	f.user, f.hash, f.event = user, hash, event
	return f.err
}

func (f *fakeStore) FindUser(_ context.Context, id string) (User, error) {
	return User{ID: id}, f.err
}

func (f *fakeStore) UpdateProfile(_ context.Context, id string, change ProfileChange, announce func(User) (outbox.Event, error)) (User, error) {
	f.calls++
	f.change = change
	if f.err != nil {
		return User{}, f.err
	}
	var err error
	user := User{ID: id, Email: "ana@example.com", DisplayName: "Ana", Currency: "IDR", Timezone: "Asia/Makassar", Version: 2}
	f.event, err = announce(user)
	return user, err
}

type fakeHasher struct{ err error }

func (f fakeHasher) Hash(context.Context, string) (string, error) { return "hashed", f.err }

func valid() Registration {
	return Registration{
		Email: "ana@example.com", Password: "a long password", DisplayName: "Ana",
		Currency: "IDR", Timezone: "Asia/Jakarta",
	}
}

func TestRegisterSavesUserAndEvent(t *testing.T) {
	store := &fakeStore{}
	input := valid()
	input.Email, input.DisplayName = "  Ana@Example.COM ", " Ana "
	user, err := NewService(store, fakeHasher{}).Register(t.Context(), input)
	if err != nil {
		t.Fatal(err)
	}
	if user.Email != "ana@example.com" || user.DisplayName != "Ana" || user.Version != 1 || user.ID == "" {
		t.Errorf("unexpected user: %+v", user)
	}
	if store.user != user || store.hash != "hashed" {
		t.Errorf("stored user %+v with hash %q", store.user, store.hash)
	}
	if store.event.Topic != "finance/user/account/registered/v1" {
		t.Errorf("topic = %q", store.event.Topic)
	}
}

// These are the contracts other services rely on, so check the real schema files.
func TestEventsMatchTheirContracts(t *testing.T) {
	const id = "8d8f3a52-7a4b-4c64-8f0e-6d0a3b1c2e4f"
	zone := "Asia/Makassar"
	tests := []struct {
		name, topic string
		act         func(*Service) error
	}{
		{"user.account.registered.v1", RegisteredTopic, func(s *Service) error { _, err := s.Register(t.Context(), valid()); return err }},
		{"user.account.updated.v1", UpdatedTopic, func(s *Service) error {
			_, err := s.UpdateProfile(t.Context(), id, ProfileChange{Timezone: &zone})
			return err
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			compiler := jsonschema.NewCompiler()
			compiler.AssertFormat()
			schema, err := compiler.Compile("../../../contracts/events/" + tt.name + ".schema.json")
			if err != nil {
				t.Fatal(err)
			}
			store := &fakeStore{}
			if err := tt.act(NewService(store, fakeHasher{})); err != nil {
				t.Fatal(err)
			}
			event, err := jsonschema.UnmarshalJSON(bytes.NewReader(store.event.Payload))
			if err != nil {
				t.Fatal(err)
			}
			if err := schema.Validate(event); err != nil {
				t.Error(err)
			}
			if got := event.(map[string]any)["eventId"]; got != store.event.ID || store.event.Topic != tt.topic {
				t.Errorf("eventId = %v, topic = %s, want %s and %s", got, store.event.Topic, store.event.ID, tt.topic)
			}
			for _, private := range []string{"ana", "Ana", "example.com", "password", "hashed"} {
				if bytes.Contains(store.event.Payload, []byte(private)) {
					t.Errorf("the event contains private data: %q", private)
				}
			}
		})
	}
}

func TestRegisterValidation(t *testing.T) {
	tests := []struct {
		name   string
		change func(*Registration)
		fields []string
	}{
		{"everything missing", func(r *Registration) { *r = Registration{} }, []string{"email", "password", "displayName", "currency", "timezone"}},
		{"email without @", func(r *Registration) { r.Email = "ana" }, []string{"email"}},
		{"email with name", func(r *Registration) { r.Email = "Ana <ana@example.com>" }, []string{"email"}},
		{"email too long", func(r *Registration) { r.Email = strings.Repeat("a", 250) + "@x.com" }, []string{"email"}},
		{"password of 11", func(r *Registration) { r.Password = strings.Repeat("é", 11) }, []string{"password"}},
		{"password of 12", func(r *Registration) { r.Password = strings.Repeat("é", 12) }, nil},
		{"password of 128", func(r *Registration) { r.Password = strings.Repeat("x", 128) }, nil},
		{"password of 129", func(r *Registration) { r.Password = strings.Repeat("x", 129) }, []string{"password"}},
		{"blank name", func(r *Registration) { r.DisplayName = "   " }, []string{"displayName"}},
		{"name with null byte", func(r *Registration) { r.DisplayName = "A\x00na" }, []string{"displayName"}},
		{"US dollar", func(r *Registration) { r.Currency = "USD" }, nil},
		{"lower case currency", func(r *Registration) { r.Currency = "idr" }, []string{"currency"}},
		{"unknown currency", func(r *Registration) { r.Currency = "ZZZ" }, []string{"currency"}},
		{"unknown timezone", func(r *Registration) { r.Timezone = "Asia/Nowhere" }, []string{"timezone"}},
		{"local timezone", func(r *Registration) { r.Timezone = "Local" }, []string{"timezone"}},
		{"timezone as path", func(r *Registration) { r.Timezone = "../../etc/passwd" }, []string{"timezone"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input, store := valid(), &fakeStore{}
			tt.change(&input)
			_, err := NewService(store, fakeHasher{}).Register(t.Context(), input)
			var got []string
			var invalid *ValidationError
			if errors.As(err, &invalid) {
				for _, f := range invalid.Fields {
					got = append(got, f.Field)
				}
			} else if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(got, tt.fields) {
				t.Errorf("invalid fields = %v, want %v", got, tt.fields)
			}
			if invalid != nil && store.calls != 0 {
				t.Error("invalid data reached the store")
			}
		})
	}
}

func TestRegisterReportsFailures(t *testing.T) {
	hashErr := errors.New("hash failed")
	store := &fakeStore{}
	if _, err := NewService(store, fakeHasher{hashErr}).Register(t.Context(), valid()); !errors.Is(err, hashErr) || store.calls != 0 {
		t.Errorf("error = %v, store calls = %d", err, store.calls)
	}
	if _, err := NewService(&fakeStore{err: ErrEmailTaken}, fakeHasher{}).Register(t.Context(), valid()); !errors.Is(err, ErrEmailTaken) {
		t.Errorf("error = %v, want ErrEmailTaken", err)
	}
}
