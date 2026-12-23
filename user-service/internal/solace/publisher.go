//go:build solace

package solace

import (
	"context"
	"errors"

	"finance/user-service/internal/outbox"

	// TODO(solace-2): remove this line once you use the packages below it.
	_ "solace.dev/go/messaging"
	// "solace.dev/go/messaging"
	// "solace.dev/go/messaging/pkg/solace"
	// "solace.dev/go/messaging/pkg/solace/config"
	// "solace.dev/go/messaging/pkg/solace/resource"
)

// Publisher sends events to Solace and waits until they are stored.
type Publisher struct {
	// TODO(solace-2): keep the messaging service and the persistent publisher.
}

// Connect logs in to the broker and starts a persistent publisher.
//
// TODO(solace-2): see part A of docs/solace/02-publish-from-go.md.
func Connect(ctx context.Context, cfg Config) (*Publisher, error) {
	return nil, errors.New("TODO(solace-2): Connect is not written yet")
}

// Publish sends one event and returns nil only after the broker confirmed that
// it stored the event. If it returned nil too early, the event could be lost.
//
// TODO(solace-2): see part B of docs/solace/02-publish-from-go.md.
func (p *Publisher) Publish(ctx context.Context, event outbox.Event) error {
	return errors.New("TODO(solace-2): Publish is not written yet")
}

// Close stops the publisher and then disconnects.
//
// TODO(solace-2): see part C of docs/solace/02-publish-from-go.md.
func (p *Publisher) Close() error {
	return errors.New("TODO(solace-2): Close is not written yet")
}
