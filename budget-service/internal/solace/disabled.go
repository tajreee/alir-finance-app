//go:build !solace

package solace

import (
	"context"
	"errors"

	"finance/budget-service/internal/events"
)

// Receiver does nothing in this build.
type Receiver struct{}

var errDisabled = errors.New("this build does not include Solace; use the Docker image")

// Connect always fails in this build.
func Connect(context.Context, Config, string) (*Receiver, error) { return nil, errDisabled }

// Receive always fails in this build.
func (*Receiver) Receive(context.Context) (events.Message, error) { return nil, errDisabled }

// Close does nothing in this build.
func (*Receiver) Close() error { return nil }
