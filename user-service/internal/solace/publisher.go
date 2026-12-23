//go:build solace

package solace

import (
	"context"
	"errors"
	"time"

	"finance/user-service/internal/outbox"

	"solace.dev/go/messaging"
	"solace.dev/go/messaging/pkg/solace"
	"solace.dev/go/messaging/pkg/solace/config"
	"solace.dev/go/messaging/pkg/solace/resource"
)

// Publisher sends events to Solace and waits until they are stored.
type Publisher struct {
	msg solace.MessagingService
	pub solace.PersistentMessagePublisher
}

// Connect logs in to the broker and starts a persistent publisher.
func Connect(ctx context.Context, cfg Config) (*Publisher, error) {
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

	publisher, err := service.CreatePersistentMessagePublisherBuilder().Build()
	if err != nil {
		_ = service.Disconnect()
		return nil, err
	}

	if err := publisher.Start(); err != nil {
		_ = service.Disconnect()
		return nil, err
	}

	return &Publisher{
		msg: service,
		pub: publisher,
	}, nil
}

// Publish sends one event and returns nil only after the broker confirmed that
// it stored the event. If it returned nil too early, the event could be lost.
func (p *Publisher) Publish(ctx context.Context, event outbox.Event) error {
	msg, err := p.msg.MessageBuilder().WithProperty(config.MessagePropertyApplicationMessageID, event.ID).BuildWithByteArrayPayload(event.Payload)
	if err != nil {
		return err
	}

	topic := resource.TopicOf(event.Topic)
	return p.pub.PublishAwaitAcknowledgement(msg, topic, 5*time.Second, nil)
}

// Close stops the publisher and then disconnects.
func (p *Publisher) Close() error {
	err1 := p.pub.Terminate(5 * time.Second)
	err2 := p.msg.Disconnect()

	return errors.Join(err1, err2)
}
