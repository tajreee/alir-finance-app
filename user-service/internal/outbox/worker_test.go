package outbox

import (
	"context"
	"errors"
	"log/slog"
	"slices"
	"testing"
	"testing/synctest"
	"time"
)

// memoryQueue keeps an event until publishing it succeeds, like the real one.
type memoryQueue struct{ waiting []Event }

func (q *memoryQueue) PublishNext(ctx context.Context, publish func(context.Context, Event) error) (bool, error) {
	if len(q.waiting) == 0 {
		return false, nil
	}
	if err := publish(ctx, q.waiting[0]); err != nil {
		return true, err
	}
	q.waiting = q.waiting[1:]
	return true, nil
}

type fakeBroker struct {
	connectErrs, publishErrs []error // one is used per call, then calls succeed
	connects                 []time.Duration
	sent                     []string
	open                     int
	start                    time.Time
}

func next(errs *[]error) error {
	if len(*errs) == 0 {
		return nil
	}
	err := (*errs)[0]
	*errs = (*errs)[1:]
	return err
}

func (b *fakeBroker) connect(context.Context) (Publisher, error) {
	b.connects = append(b.connects, time.Since(b.start))
	if err := next(&b.connectErrs); err != nil {
		return nil, err
	}
	b.open++
	return b, nil
}

func (b *fakeBroker) Publish(_ context.Context, event Event) error {
	if err := next(&b.publishErrs); err != nil {
		return err
	}
	b.sent = append(b.sent, event.ID)
	return nil
}

func (b *fakeBroker) Close() error { b.open--; return nil }

// run lets the worker work for a while. synctest uses a fake clock, so a
// minute of waiting takes no real time.
func run(t *testing.T, queue *memoryQueue, broker *fakeBroker, d time.Duration) {
	synctest.Test(t, func(t *testing.T) {
		broker.start = time.Now()
		ctx, cancel := context.WithTimeout(t.Context(), d)
		defer cancel()
		(&Worker{Queue: queue, Connect: broker.connect, Logger: slog.New(slog.DiscardHandler)}).Run(ctx)
	})
	if broker.open != 0 {
		t.Errorf("%d connections were left open", broker.open)
	}
}

func TestWorkerPublishesInOrder(t *testing.T) {
	queue, broker := &memoryQueue{[]Event{{ID: "a"}, {ID: "b"}, {ID: "c"}}}, &fakeBroker{}
	run(t, queue, broker, 5*time.Second)
	if !slices.Equal(broker.sent, []string{"a", "b", "c"}) || len(queue.waiting) != 0 {
		t.Errorf("sent %v, still waiting %v", broker.sent, queue.waiting)
	}
	if len(broker.connects) != 1 {
		t.Errorf("connected %d times, want 1", len(broker.connects))
	}
}

func TestWorkerKeepsEventWhenPublishingFails(t *testing.T) {
	queue := &memoryQueue{[]Event{{ID: "a"}, {ID: "b"}}}
	broker := &fakeBroker{publishErrs: []error{errors.New("no acknowledgement")}}
	run(t, queue, broker, 5*time.Second)
	if !slices.Equal(broker.sent, []string{"a", "b"}) {
		t.Errorf("sent %v, want a then b", broker.sent)
	}
	if len(broker.connects) != 2 {
		t.Errorf("connected %d times, want a new connection after the failure", len(broker.connects))
	}
}

func TestWorkerWaitsLongerAfterEachFailedConnection(t *testing.T) {
	down := errors.New("broker is down")
	queue := &memoryQueue{[]Event{{ID: "a"}}}
	broker := &fakeBroker{connectErrs: []error{down, down, down, down, down, down, down}}
	run(t, queue, broker, 3*time.Minute)
	want := []time.Duration{0, 1, 3, 7, 15, 31, 61, 91}
	for i := range want {
		want[i] *= time.Second
	}
	if !slices.Equal(broker.connects, want) {
		t.Errorf("connected at %v, want %v", broker.connects, want)
	}
	if !slices.Equal(broker.sent, []string{"a"}) {
		t.Errorf("sent %v, want a", broker.sent)
	}
}
