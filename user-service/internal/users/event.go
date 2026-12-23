package users

import (
	"encoding/json"
	"fmt"
	"time"

	"finance/user-service/internal/outbox"

	"github.com/google/uuid"
)

// RegisteredTopic is where the event about a new user is published.
const RegisteredTopic = "finance/user/account/registered/v1"

// registeredEvent builds the event described in
// contracts/events/user.account.registered.v1.schema.json. It leaves out the
// email address and name, because no consumer needs them.
func registeredEvent(user User) (outbox.Event, error) {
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
	}{id, "user.account.registered.v1", user.CreatedAt, data{user.ID, user.Version, user.Currency, user.Timezone}})
	if err != nil {
		return outbox.Event{}, fmt.Errorf("encode registered event: %w", err)
	}
	return outbox.Event{ID: id, Topic: RegisteredTopic, Payload: payload}, nil
}
