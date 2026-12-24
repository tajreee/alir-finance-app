package events

import (
	"context"
	"errors"
	"log/slog"
	"time"
)

// Outcome tells Solace what to do with a message.
type Outcome int

const (
	// Accepted means done: remove the message from the queue.
	Accepted Outcome = iota
	// Failed means try again. After 5 more attempts, Solace moves the message
	// to the dead message queue.
	Failed
	// Rejected means it can never work: move it to the dead message queue now.
	Rejected
)

// Message is one message from the queue.
type Message interface {
	Payload() []byte
	// Settle must be called when the message was handled, never before.
	Settle(Outcome) error
}

// Receiver is a connection to the queue. The real one uses Solace.
type Receiver interface {
	// Receive waits for the next message. It returns an error when ctx is
	// cancelled or the connection is lost.
	Receive(ctx context.Context) (Message, error)
	Close() error
}

// ErrUnavailable means that the database cannot be used at the moment. The
// event itself is fine.
var ErrUnavailable = errors.New("the database is not available")

// Store keeps the local copies. Both methods must ignore versions that are not
// newer than the stored one, so that repeated and late events do no harm.
type Store interface {
	SaveCategory(ctx context.Context, c Category) error
	SaveTransaction(ctx context.Context, t Transaction) error
}

const (
	minRetry = time.Second      // first pause after a failure, then doubled
	maxRetry = 30 * time.Second // longest pause after a failure
)

// Consumer moves events from the queue into the store.
type Consumer struct {
	Connect func(context.Context) (Receiver, error)
	Store   Store
	Logger  *slog.Logger
}

// Run works until ctx is cancelled. If the broker is down, events wait in the
// queue and Run keeps trying to connect.
func (c *Consumer) Run(ctx context.Context) {
	retry := minRetry
	for ctx.Err() == nil {
		handled, err := c.session(ctx)
		if ctx.Err() != nil {
			return
		}
		if handled > 0 {
			retry = minRetry // it worked for a while, so start patient again
		}
		c.Logger.Warn("reading events was interrupted", "error", err, "retry_in", retry.String())
		wait(ctx, retry)
		retry = min(retry*2, maxRetry)
	}
}

// session connects once and handles messages until something fails.
func (c *Consumer) session(ctx context.Context) (handled int, err error) {
	receiver, err := c.Connect(ctx)
	if err != nil {
		return 0, err
	}
	defer func() {
		if err := receiver.Close(); err != nil {
			c.Logger.Warn("closing the broker connection failed", "error", err)
		}
	}()
	c.Logger.Info("connected to the message broker")
	for {
		message, err := receiver.Receive(ctx)
		if err != nil {
			return handled, err
		}
		outcome := c.handle(ctx, message.Payload())
		if ctx.Err() != nil {
			// Stopping: say nothing, and Solace delivers the message again.
			return handled, ctx.Err()
		}
		if err := message.Settle(outcome); err != nil {
			return handled, err
		}
		handled++
	}
}

func (c *Consumer) handle(ctx context.Context, payload []byte) Outcome {
	event, err := Parse(payload)
	if err != nil {
		c.Logger.Error("an event goes to the dead message queue", "error", err)
		return Rejected
	}
	for retry := minRetry; ; retry = min(retry*2, maxRetry) {
		switch e := event.(type) {
		case Category:
			err = c.Store.SaveCategory(ctx, e)
		case Transaction:
			err = c.Store.SaveTransaction(ctx, e)
		}
		if err == nil {
			return Accepted
		}
		if !errors.Is(err, ErrUnavailable) {
			c.Logger.Error("handling an event failed", "error", err)
			return Failed
		}
		// Not the event's fault, so keep it and wait, instead of using up its
		// 5 attempts within a second.
		c.Logger.Warn("an event waits for the database", "error", err, "retry_in", retry.String())
		if wait(ctx, retry); ctx.Err() != nil {
			return Failed
		}
	}
}

func wait(ctx context.Context, d time.Duration) {
	select {
	case <-ctx.Done():
	case <-time.After(d):
	}
}
