package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"finance/budget-service/internal/budgets"
	"finance/budget-service/internal/events"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Store keeps budgets, and the copies of the ledger's data. It implements
// events.Store and httpapi.Budgets.
type Store struct{ pool *pgxpool.Pool }

// NewStore returns a Store.
func NewStore(pool *pgxpool.Pool) *Store { return &Store{pool} }

// SaveCategory keeps the newest version of a category.
//
// The condition on the version makes repeated and late events harmless: they
// change nothing. So this service does not have to remember event IDs.
func (s *Store) SaveCategory(ctx context.Context, c events.Category) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO categories (id, user_id, name, kind, archived, version) VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (id) DO UPDATE SET name = excluded.name, archived = excluded.archived, version = excluded.version
		WHERE categories.version < excluded.version`,
		c.ID, c.UserID, c.Name, c.Kind, c.Archived, c.Version)
	return classify("save category", err)
}

// SaveTransaction keeps the newest version of a transaction. If it is an
// expense, it also creates an alert when a budget reaches a threshold. Both
// happen in one database transaction, so no alert can get lost in between.
func (s *Store) SaveTransaction(ctx context.Context, t events.Transaction) error {
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		result, err := tx.Exec(ctx, `
			INSERT INTO transactions (id, user_id, version, deleted, type, category_id, amount, date)
			VALUES ($1, $2, $3, $4, NULLIF($5, ''), $6, NULLIF($7::bigint, 0), NULLIF($8, '')::date)
			ON CONFLICT (id) DO UPDATE SET version = excluded.version, deleted = excluded.deleted, type = excluded.type,
				category_id = excluded.category_id, amount = excluded.amount, date = excluded.date
			WHERE transactions.version < excluded.version`,
			t.ID, t.UserID, t.Version, t.Deleted, t.Type, t.CategoryID, t.Amount, t.Date)
		if err != nil {
			return err
		}
		if result.RowsAffected() == 0 || t.Type != "EXPENSE" {
			return nil // an old event, or nothing was spent
		}
		return alert(ctx, tx, t)
	})
	return classify("save transaction", err)
}

func alert(ctx context.Context, tx pgx.Tx, t events.Transaction) error {
	date, err := time.Parse(time.DateOnly, t.Date)
	if err != nil {
		return err
	}
	month := budgets.Month(date)
	var budgetID string
	var limit, spent int64
	// No alerts for months before the budget existed: entering old expenses
	// should not cause a flood of them.
	err = tx.QueryRow(ctx, `
		SELECT b.id::text, b.limit_amount, `+spentInMonth+`
		FROM budgets b
		WHERE b.user_id = $2 AND b.category_id = $3 AND date_trunc('month', b.created_at AT TIME ZONE 'UTC') <= $1::date`,
		month, t.UserID, t.CategoryID).Scan(&budgetID, &limit, &spent)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil // no budget for this category
	}
	if err != nil {
		return err
	}
	threshold := budgets.Threshold(spent, limit)
	if threshold == 0 {
		return nil
	}
	// After an alert for 100 percent, one for 80 would only be confusing.
	_, err = tx.Exec(ctx, `
		INSERT INTO alerts (user_id, budget_id, month, threshold, limit_amount, spent)
		SELECT $1, $2, $3, $4, $5, $6
		WHERE NOT EXISTS (SELECT 1 FROM alerts WHERE budget_id = $2 AND month = $3 AND limit_amount = $5 AND threshold >= $4)
		ON CONFLICT DO NOTHING`,
		t.UserID, budgetID, month, threshold, limit, spent)
	return err
}

// spentInMonth adds up the expenses for the budget b in the month that starts
// on $1. LEAST keeps an absurdly large sum within the range of a bigint.
const spentInMonth = `(
	SELECT LEAST(COALESCE(sum(t.amount), 0), 9000000000000000000)::bigint FROM transactions t
	WHERE t.user_id = b.user_id AND t.category_id = b.category_id AND t.type = 'EXPENSE' AND NOT t.deleted
		AND t.date >= $1::date AND t.date < $1::date + interval '1 month')`

// classify marks errors that come from the database being down, so that the
// consumer waits instead of giving up on the event.
func classify(what string, err error) error {
	if err == nil {
		return nil
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code[:2] {
		case "08", "53", "57": // connection problem, out of resources, shutting down
		default:
			return fmt.Errorf("%s: %w", what, err)
		}
	}
	// PostgreSQL did not answer at all, or said that it cannot work now.
	return fmt.Errorf("%s: %w: %w", what, events.ErrUnavailable, err)
}
