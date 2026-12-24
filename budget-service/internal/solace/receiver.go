//go:build solace

package solace

import (
	"context"
	"errors"
	"time"

	"finance/budget-service/internal/events"

	"solace.dev/go/messaging"
	"solace.dev/go/messaging/pkg/solace"
	"solace.dev/go/messaging/pkg/solace/config"
	"solace.dev/go/messaging/pkg/solace/message"
	"solace.dev/go/messaging/pkg/solace/resource"
)

// Receiver reads messages from one queue.
type Receiver struct {
	service  solace.MessagingService
	receiver solace.PersistentMessageReceiver
}

// Connect logs in to the broker and opens the queue.
func Connect(_ context.Context, cfg Config, queue string) (*Receiver, error) {
	service, err := messaging.NewMessagingServiceBuilder().FromConfigurationProvider(config.ServicePropertyMap{
		config.TransportLayerPropertyHost: cfg.Host,
		config.ServicePropertyVPNName:     cfg.VPN,
	}).WithAuthenticationStrategy(config.BasicUserNamePasswordAuthentication(cfg.Username, cfg.Password)).Build()
	if err != nil {
		return nil, err
	}
	if err := service.Connect(); err != nil {
		return nil, err
	}

	receiver, err := service.CreatePersistentMessageReceiverBuilder().
		// We say ourselves when a message is done, after the database saved it.
		WithMessageClientAcknowledgement().
		// Besides "accepted", we also want to be able to say these two.
		WithRequiredMessageOutcomeSupport(config.PersistentReceiverFailedOutcome, config.PersistentReceiverRejectedOutcome).
		// "Durable": the queue exists on the broker, even when nobody is connected.
		Build(resource.QueueDurableExclusive(queue))
	if err == nil {
		err = receiver.Start()
	}
	if err != nil {
		_ = service.Disconnect()
		return nil, err
	}
	return &Receiver{service, receiver}, nil
}

// Receive waits for the next message.
func (r *Receiver) Receive(ctx context.Context) (events.Message, error) {
	for ctx.Err() == nil {
		// The library does not know ctx, so wake up every second to check it.
		msg, err := r.receiver.ReceiveMessage(time.Second)
		var timeout *solace.TimeoutError
		if errors.As(err, &timeout) {
			continue
		}
		if err != nil {
			return nil, err
		}
		return received{r.receiver, msg}, nil
	}
	return nil, ctx.Err()
}

// Close stops reading and then disconnects.
func (r *Receiver) Close() error {
	return errors.Join(r.receiver.Terminate(5*time.Second), r.service.Disconnect())
}

// received is one message together with the receiver that it must be settled on.
type received struct {
	receiver solace.PersistentMessageReceiver
	message  message.InboundMessage
}

func (m received) Payload() []byte {
	payload, _ := m.message.GetPayloadAsBytes() // nil if there is none, which Parse refuses
	return payload
}

func (m received) Settle(outcome events.Outcome) error {
	return m.receiver.Settle(m.message, map[events.Outcome]config.MessageSettlementOutcome{
		events.Accepted: config.PersistentReceiverAcceptedOutcome,
		events.Failed:   config.PersistentReceiverFailedOutcome,
		events.Rejected: config.PersistentReceiverRejectedOutcome,
	}[outcome])
}
