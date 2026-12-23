package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"finance/user-service/internal/outbox"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const publishTimeout = 10 * time.Second

// Outbox reads the waiting events. It implements outbox.Queue.
type Outbox struct{ pool *pgxpool.Pool }

// NewOutbox returns an Outbox.
func NewOutbox(pool *pgxpool.Pool) *Outbox { return &Outbox{pool} }

// PublishNext publishes the oldest waiting event. The row stays locked while
// it is being sent, so two running copies of the service never send the same
// event at the same time.
func (o *Outbox) PublishNext(ctx context.Context, publish func(context.Context, outbox.Event) error) (bool, error) {
	found := false
	err := pgx.BeginFunc(ctx, o.pool, func(tx pgx.Tx) error {
		var event outbox.Event
		err := tx.QueryRow(ctx, `
			SELECT id::text, topic, payload FROM outbox_events
			WHERE published_at IS NULL
			ORDER BY position LIMIT 1
			FOR UPDATE SKIP LOCKED`).Scan(&event.ID, &event.Topic, &event.Payload)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("read next event: %w", err)
		}
		found = true

		publishCtx, cancel := context.WithTimeout(ctx, publishTimeout)
		defer cancel()
		if err := publish(publishCtx, event); err != nil {
			return fmt.Errorf("publish event %s: %w", event.ID, err)
		}
		if _, err := tx.Exec(ctx, `UPDATE outbox_events SET published_at = now() WHERE id = $1`, event.ID); err != nil {
			return fmt.Errorf("mark event %s as published: %w", event.ID, err)
		}
		return nil
	})
	return found, err
}
