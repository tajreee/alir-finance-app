// Package events reads the events of ledger-service and keeps the local copies
// up to date.
package events

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
)

// Category is the content of ledger.category.changed.v1.
type Category struct {
	ID       string `json:"categoryId"`
	UserID   string `json:"userId"`
	Version  int    `json:"version"`
	Name     string `json:"name"`
	Kind     string `json:"kind"`
	Archived bool   `json:"archived"`
}

// Transaction is the content of ledger.transaction.created.v1, updated.v1 and
// deleted.v1. After a deletion only the first three fields are set.
type Transaction struct {
	ID         string  `json:"transactionId"`
	UserID     string  `json:"userId"`
	Version    int     `json:"version"`
	Type       string  `json:"type"`
	CategoryID *string `json:"categoryId"` // nil for a transfer
	Amount     int64   `json:"amount"`
	Date       string  `json:"date"`
	Deleted    bool    `json:"-"`
}

// Parse returns a Category or a Transaction. An error means that the event
// does not match its contract in contracts/events, and trying again is useless.
// Fields it does not know are ignored, because the ledger may add some later.
func Parse(payload []byte) (any, error) {
	var event struct {
		EventID   string          `json:"eventId"`
		EventType string          `json:"eventType"`
		Data      json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(payload, &event); err != nil {
		return nil, errors.New("the event is not a JSON object") // the details could contain private data
	}
	if uuid.Validate(event.EventID) != nil {
		return nil, errors.New("the event has no valid eventId")
	}
	var result any
	var err error
	switch event.EventType {
	case "ledger.category.changed.v1":
		result, err = parseCategory(event.Data)
	case "ledger.transaction.created.v1", "ledger.transaction.updated.v1":
		result, err = parseTransaction(event.Data, false)
	case "ledger.transaction.deleted.v1":
		result, err = parseTransaction(event.Data, true)
	default:
		return nil, fmt.Errorf("event %s has an unknown type", event.EventID)
	}
	if err != nil {
		return nil, fmt.Errorf("event %s: %w", event.EventID, err)
	}
	return result, nil
}

var errContent = errors.New("the content does not match the contract")

func parseCategory(data []byte) (Category, error) {
	var c Category
	if json.Unmarshal(data, &c) != nil || uuid.Validate(c.ID) != nil || uuid.Validate(c.UserID) != nil ||
		c.Version < 0 || c.Name == "" || (c.Kind != "INCOME" && c.Kind != "EXPENSE") {
		return Category{}, errContent
	}
	return c, nil
}

func parseTransaction(data []byte, deleted bool) (Transaction, error) {
	var t Transaction
	if json.Unmarshal(data, &t) != nil || uuid.Validate(t.ID) != nil || uuid.Validate(t.UserID) != nil || t.Version < 0 {
		return Transaction{}, errContent
	}
	if deleted {
		return Transaction{ID: t.ID, UserID: t.UserID, Version: t.Version, Deleted: true}, nil
	}
	_, err := time.Parse(time.DateOnly, t.Date)
	validType := t.Type == "TRANSFER" && t.CategoryID == nil ||
		(t.Type == "INCOME" || t.Type == "EXPENSE") && t.CategoryID != nil && uuid.Validate(*t.CategoryID) == nil
	if err != nil || t.Amount <= 0 || !validType {
		return Transaction{}, errContent
	}
	return t, nil
}
