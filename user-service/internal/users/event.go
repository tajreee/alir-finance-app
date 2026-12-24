package users

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"finance/user-service/internal/outbox"

	"github.com/google/uuid"
)

// RegisteredTopic is where the event about a new user is published, and
// UpdatedTopic the one about a changed profile.
const (
	RegisteredTopic = "finance/user/account/registered/v1"
	UpdatedTopic    = "finance/user/account/updated/v1"
)

// newEvent builds an event with the current state of a user, as described in
// contracts/events. It leaves out the email address and name, because no
// consumer needs them.
func newEvent(topic string, user User, occurredAt time.Time) (outbox.Event, error) {
	type data struct {
		UserID   string `json:"userId"`
		Version  int    `json:"version"`
		Currency string `json:"currency"`
		Timezone string `json:"timezone"`
	}
	id := uuid.NewString()
	payload, err := json.Marshal(struct {
		EventID    string    `json:"eventId"`
		EventType  string    `json:"eventType"`
		OccurredAt time.Time `json:"occurredAt"`
		Data       data      `json:"data"`
	}{id, strings.ReplaceAll(strings.TrimPrefix(topic, "finance/"), "/", "."), occurredAt, data{user.ID, user.Version, user.Currency, user.Timezone}})
	if err != nil {
		return outbox.Event{}, fmt.Errorf("encode event: %w", err)
	}
	return outbox.Event{ID: id, Topic: topic, Payload: payload}, nil
}
