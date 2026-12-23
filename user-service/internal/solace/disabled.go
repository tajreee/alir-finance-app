//go:build !solace

package solace

import (
	"context"
	"errors"

	"finance/user-service/internal/outbox"
)

// Publisher does nothing in this build.
type Publisher struct{}

var errDisabled = errors.New("this build does not include Solace; use the Docker image")

// Connect always fails in this build.
func Connect(context.Context, Config) (*Publisher, error) { return nil, errDisabled }

// Publish always fails in this build.
func (*Publisher) Publish(context.Context, outbox.Event) error { return errDisabled }

// Close does nothing in this build.
func (*Publisher) Close() error { return nil }
