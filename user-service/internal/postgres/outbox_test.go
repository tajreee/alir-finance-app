package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"finance/user-service/internal/outbox"
)

func TestPublishNext(t *testing.T) {
	store, pool := newTestStore(t)
	var want []outbox.Event
	for _, email := range []string{"first@example.com", "second@example.com"} {
		user, event := newUser(email)
		if err := store.CreateUser(t.Context(), user, "hash", event); err != nil {
			t.Fatal(err)
		}
		want = append(want, event)
	}
	queue := NewOutbox(pool)

	// A failure leaves the event waiting.
	brokerDown := errors.New("broker is down")
	_, err := queue.PublishNext(t.Context(), func(context.Context, outbox.Event) error { return brokerDown })
	if !errors.Is(err, brokerDown) {
		t.Fatalf("error = %v, want %v", err, brokerDown)
	}
	expectRows(t, pool, 2, 2)

	// While the first event is being sent, another worker gets the second.
	var got []outbox.Event
	record := func(_ context.Context, e outbox.Event) error { got = append(got, e); return nil }
	found, err := queue.PublishNext(t.Context(), func(ctx context.Context, e outbox.Event) error {
		_ = record(ctx, e)
		_, err := queue.PublishNext(ctx, record)
		return err
	})
	if err != nil || !found {
		t.Fatalf("found = %v, error = %v", found, err)
	}
	expectRows(t, pool, 2, 0)
	if len(got) != 2 {
		t.Fatalf("sent %d events, want 2", len(got))
	}
	for i := range want {
		if got[i].ID != want[i].ID || got[i].Topic != want[i].Topic || !json.Valid(got[i].Payload) {
			t.Errorf("event %d = %+v, want %+v", i, got[i], want[i])
		}
	}

	if found, err := queue.PublishNext(t.Context(), record); found || err != nil {
		t.Errorf("empty outbox: found = %v, error = %v", found, err)
	}
}
