// Package outbox defines events that wait in the database to be published.
//
// The event is saved in the same transaction as the change it describes, so
// there is never a user without an event, or an event without a user.
package outbox

// Event is a message to publish.
type Event struct {
	ID      string // the same on every delivery, so consumers can spot duplicates
	Topic   string
	Payload []byte // JSON
}
