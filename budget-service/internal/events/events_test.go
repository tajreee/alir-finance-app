package events

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

const contracts = "../../../contracts/events/examples/"

func read(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(contracts, name+".json"))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// The examples are part of the contract, and checked against the schemas.
func TestParseContractExamples(t *testing.T) {
	category := "c1d2e3f4-0a1b-4c2d-8e3f-4a5b6c7d8e9f"
	const user, transaction = "8d8f3a52-7a4b-4c64-8f0e-6d0a3b1c2e4f", "7e6d5c4b-3a29-4817-a605-f4e3d2c1b0a9"
	expense := Transaction{ID: transaction, UserID: user, Type: "EXPENSE", CategoryID: &category, Amount: 5000000, Date: "2026-12-24"}
	updated := expense
	updated.Version = 1
	for name, want := range map[string]any{
		"ledger.category.changed.v1":    Category{ID: category, UserID: user, Name: "Food", Kind: "EXPENSE"},
		"ledger.transaction.created.v1": expense,
		"ledger.transaction.updated.v1": updated,
		"ledger.transaction.deleted.v1": Transaction{ID: transaction, UserID: user, Version: 2, Deleted: true},
	} {
		got, err := Parse([]byte(read(t, name)))
		if err != nil || text(got) != text(want) {
			t.Errorf("%s: got %s, error = %v, want %s", name, text(got), err, text(want))
		}
	}
}

func text(event any) string {
	if t, ok := event.(Transaction); ok && t.CategoryID != nil {
		return fmt.Sprintf("%s %+v", *t.CategoryID, [...]any{t.ID, t.UserID, t.Version, t.Type, t.Amount, t.Date, t.Deleted})
	}
	return fmt.Sprintf("%+v", event)
}

func TestParseRefusesWhatBreaksTheContract(t *testing.T) {
	created, category := read(t, "ledger.transaction.created.v1"), read(t, "ledger.category.changed.v1")
	for name, payload := range map[string]string{
		"not JSON":              "secret text",
		"empty object":          "{}",
		"null":                  "null",
		"unknown type":          strings.Replace(created, "created.v1", "created.v2", 1),
		"other service":         read(t, "user.account.registered.v1"),
		"no event ID":           strings.Replace(created, `"eventId"`, `"x"`, 1),
		"amount as text":        strings.Replace(created, "5000000", `"5000000"`, 1),
		"amount with fraction":  strings.Replace(created, "5000000", "5.5", 1),
		"negative amount":       strings.Replace(created, "5000000", "-1", 1),
		"impossible date":       strings.Replace(created, "2026-12-24\"", "2026-02-30\"", 1),
		"transfer and category": strings.Replace(created, "EXPENSE", "TRANSFER", 1),
		"no category":           strings.Replace(created, `"categoryId"`, `"x"`, 1),
		"no user":               strings.Replace(created, `"userId"`, `"x"`, 1),
		"category kind":         strings.Replace(category, "EXPENSE", "OTHER", 1),
		"category name":         strings.Replace(category, "Food", "", 1),
	} {
		if got, err := Parse([]byte(payload)); err == nil || strings.Contains(err.Error(), "secret") {
			t.Errorf("%s: got %+v, error = %v", name, got, err)
		}
	}
	if _, err := Parse([]byte(strings.Replace(created, `"amount"`, `"addedLater": 1, "amount"`, 1))); err != nil {
		t.Errorf("an unknown field was refused: %v", err)
	}
}

// fakeQueue delivers messages again until they are accepted or rejected.
type fakeQueue struct {
	waiting               []string
	outcomes              []Outcome
	connects, open        int
	receiveErr, settleErr error // used once
}

type fakeMessage struct {
	queue   *fakeQueue
	payload string
}

func (q *fakeQueue) connect(context.Context) (Receiver, error) {
	q.connects++
	q.open++
	return q, nil
}
func (q *fakeQueue) Close() error { q.open--; return nil }
func (q *fakeQueue) Receive(ctx context.Context) (Message, error) {
	if err := q.receiveErr; err != nil {
		q.receiveErr = nil
		return nil, err
	}
	if len(q.waiting) == 0 {
		<-ctx.Done()
		return nil, ctx.Err()
	}
	return fakeMessage{q, q.waiting[0]}, nil
}
func (m fakeMessage) Payload() []byte { return []byte(m.payload) }
func (m fakeMessage) Settle(o Outcome) error {
	if err := m.queue.settleErr; err != nil {
		m.queue.settleErr = nil
		return err
	}
	m.queue.outcomes = append(m.queue.outcomes, o)
	if o != Failed {
		m.queue.waiting = m.queue.waiting[1:]
	}
	return nil
}

type fakeStore struct {
	errs  []error // one is used per call, then calls succeed
	saved []string
}

func (s *fakeStore) save(id string) error {
	if len(s.errs) > 0 {
		err := s.errs[0]
		s.errs = s.errs[1:]
		return err
	}
	s.saved = append(s.saved, id[:1])
	return nil
}
func (s *fakeStore) SaveCategory(_ context.Context, c Category) error       { return s.save(c.ID) }
func (s *fakeStore) SaveTransaction(_ context.Context, x Transaction) error { return s.save(x.ID) }

func run(t *testing.T, queue *fakeQueue, store *fakeStore, d time.Duration) {
	synctest.Test(t, func(t *testing.T) { // a fake clock, so waiting takes no real time
		ctx, cancel := context.WithTimeout(t.Context(), d)
		defer cancel()
		(&Consumer{queue.connect, store, slog.New(slog.DiscardHandler)}).Run(ctx)
	})
	if queue.open != 0 {
		t.Errorf("%d connections were left open", queue.open)
	}
}

func TestConsumerDecidesTheOutcome(t *testing.T) {
	bug, down := errors.New("a bug"), fmt.Errorf("%w: refused", ErrUnavailable)
	good := read(t, "ledger.transaction.created.v1")
	tests := []struct {
		name     string
		payloads []string
		errs     []error
		outcomes []Outcome
		saved    string
	}{
		{"all good", []string{read(t, "ledger.category.changed.v1"), good}, nil, []Outcome{Accepted, Accepted}, "c7"},
		{"broken event does not block the next", []string{"broken", good}, nil, []Outcome{Rejected, Accepted}, "7"},
		{"a failure is tried again", []string{good}, []error{bug}, []Outcome{Failed, Accepted}, "7"},
		{"a database outage uses up no attempts", []string{good}, []error{down, down, down}, []Outcome{Accepted}, "7"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			queue, store := &fakeQueue{waiting: tt.payloads}, &fakeStore{errs: tt.errs}
			run(t, queue, store, time.Minute)
			if !slices.Equal(queue.outcomes, tt.outcomes) || strings.Join(store.saved, "") != tt.saved {
				t.Errorf("outcomes = %v, saved = %v", queue.outcomes, store.saved)
			}
		})
	}
}

func TestConsumerConnectsAgain(t *testing.T) {
	lost := errors.New("connection lost")
	queue, store := &fakeQueue{waiting: []string{read(t, "ledger.transaction.created.v1")}, receiveErr: lost, settleErr: lost}, &fakeStore{}
	run(t, queue, store, time.Minute)
	// Saved, but the answer got lost, so it was delivered twice.
	if queue.connects != 3 || strings.Join(store.saved, "") != "77" || !slices.Equal(queue.outcomes, []Outcome{Accepted}) {
		t.Errorf("connects = %d, saved = %v, outcomes = %v", queue.connects, store.saved, queue.outcomes)
	}
}

func TestStoppingDoesNotSettle(t *testing.T) {
	queue := &fakeQueue{waiting: []string{read(t, "ledger.transaction.created.v1")}}
	run(t, queue, &fakeStore{errs: slices.Repeat([]error{ErrUnavailable}, 100)}, 10*time.Second)
	if queue.outcomes != nil || len(queue.waiting) != 1 {
		t.Errorf("outcomes = %v, the event must stay in the queue", queue.outcomes)
	}
}
