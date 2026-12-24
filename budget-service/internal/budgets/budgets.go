// Package budgets contains the rules for budgets. It knows nothing about HTTP,
// PostgreSQL or Solace.
package budgets

import (
	"errors"
	"time"
)

// MaxLimit is one trillion rupiah in sen, the same limit as in the ledger.
const MaxLimit = 100_000_000_000_000

var (
	// ErrCategory means that a budget cannot be set for this category.
	ErrCategory = errors.New("not an expense category of this user, or archived")
	// ErrNotFound means that there is no such thing for this user.
	ErrNotFound = errors.New("not found")
)

// Budget says how much may be spent on a category per month, and how much was
// spent in one month. Amounts are in minor units.
type Budget struct {
	CategoryID   string
	CategoryName string
	Limit        int64
	Spent        int64
}

// Percent says how much of the limit is used, rounded down. So it shows 100
// only when the limit is really reached.
func (b Budget) Percent() int64 {
	// Split up, because spent * 100 could be too large for an int64.
	return b.Spent/b.Limit*100 + b.Spent%b.Limit*100/b.Limit
}

// Alert tells a user that a budget is nearly or completely used.
type Alert struct {
	ID           string
	CategoryID   string
	CategoryName string
	Month        time.Time
	Threshold    int
	Limit        int64
	Spent        int64
	CreatedAt    time.Time
	Read         bool
}

// Threshold returns the highest threshold that was reached: 100, 80, or 0 for
// none.
func Threshold(spent, limit int64) int {
	switch {
	case spent >= limit:
		return 100
	case spent*5 >= limit*4: // 80 percent, without rounding
		return 80
	default:
		return 0
	}
}

// Month returns the first day of the month of a date.
func Month(date time.Time) time.Time {
	return time.Date(date.Year(), date.Month(), 1, 0, 0, 0, 0, time.UTC)
}
