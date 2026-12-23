package outbox

import (
	"context"
	"log/slog"
	"time"
)

// Publisher sends events to the message broker.
type Publisher interface {
	// Publish returns nil only after the broker confirmed that it stored the
	// event. After any error the event stays in the outbox and is sent again.
	Publish(ctx context.Context, event Event) error
	Close() error
}

// Queue is the list of waiting events.
type Queue interface {
	// PublishNext passes the oldest waiting event to publish and marks it as
	// published if that succeeds. It returns false when nothing is waiting.
	PublishNext(ctx context.Context, publish func(context.Context, Event) error) (bool, error)
}

const (
	idleWait = time.Second      // pause when no event is waiting
	minRetry = time.Second      // first pause after a failure, then doubled
	maxRetry = 30 * time.Second // longest pause after a failure
)

// Worker moves events from the outbox to the broker.
type Worker struct {
	Queue   Queue
	Connect func(context.Context) (Publisher, error)
	Logger  *slog.Logger
}

// Run works until ctx is cancelled. A broker that is down does not stop the
// service: events wait in the database, and Run keeps trying to reconnect.
//
// An event can be sent twice, for example when the program stops after sending
// but before marking it. Consumers recognise the repeated event ID.
func (w *Worker) Run(ctx context.Context) {
	retry := minRetry
	for ctx.Err() == nil {
		published, err := w.session(ctx)
		if ctx.Err() != nil {
			return
		}
		if published > 0 {
			retry = minRetry // it worked for a while, so start patient again
		}
		w.Logger.Warn("publishing interrupted, events are waiting", "error", err, "retry_in", retry.String())
		wait(ctx, retry)
		retry = min(retry*2, maxRetry)
	}
}

// session connects once and publishes until something fails.
func (w *Worker) session(ctx context.Context) (published int, err error) {
	publisher, err := w.Connect(ctx)
	if err != nil {
		return 0, err
	}
	defer func() {
		if err := publisher.Close(); err != nil {
			w.Logger.Warn("closing the broker connection failed", "error", err)
		}
	}()
	w.Logger.Info("connected to the message broker")
	for {
		found, err := w.Queue.PublishNext(ctx, publisher.Publish)
		if err != nil {
			return published, err
		}
		if found {
			published++
			continue
		}
		if wait(ctx, idleWait); ctx.Err() != nil {
			return published, ctx.Err()
		}
	}
}

func wait(ctx context.Context, d time.Duration) {
	select {
	case <-ctx.Done():
	case <-time.After(d):
	}
}
