package postgres

import (
	"context"
	"time"

	"finance/budget-service/internal/budgets"

	"github.com/jackc/pgx/v5"
)

// SetBudget creates a budget or changes its limit. It returns
// budgets.ErrCategory if the category cannot have one.
func (s *Store) SetBudget(ctx context.Context, userID, categoryID string, limit int64) error {
	// Reading from categories makes sure that it belongs to this user.
	result, err := s.pool.Exec(ctx, `
		INSERT INTO budgets (user_id, category_id, limit_amount)
		SELECT user_id, id, $3 FROM categories WHERE id = $2 AND user_id = $1 AND kind = 'EXPENSE' AND NOT archived
		ON CONFLICT (user_id, category_id) DO UPDATE SET limit_amount = excluded.limit_amount`, userID, categoryID, limit)
	if err == nil && result.RowsAffected() == 0 {
		return budgets.ErrCategory
	}
	return err
}

// Budgets returns the budgets of a user with what was spent in a month.
func (s *Store) Budgets(ctx context.Context, userID string, month time.Time) ([]budgets.Budget, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT b.category_id::text, c.name, b.limit_amount, `+spentInMonth+`
		FROM budgets b JOIN categories c ON c.id = b.category_id
		WHERE b.user_id = $2 ORDER BY c.name, b.category_id`, month, userID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (b budgets.Budget, err error) {
		err = row.Scan(&b.CategoryID, &b.CategoryName, &b.Limit, &b.Spent)
		return b, err
	})
}

// DeleteBudget removes a budget and its alerts, or returns budgets.ErrNotFound.
func (s *Store) DeleteBudget(ctx context.Context, userID, categoryID string) error {
	return s.one(ctx, `DELETE FROM budgets WHERE user_id = $1 AND category_id = $2`, userID, categoryID)
}

// Alerts returns the newest alerts of a user, at most 100.
func (s *Store) Alerts(ctx context.Context, userID string, unreadOnly bool) ([]budgets.Alert, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT a.id::text, b.category_id::text, c.name, a.month, a.threshold, a.limit_amount, a.spent, a.created_at, a.read_at IS NOT NULL
		FROM alerts a JOIN budgets b ON b.id = a.budget_id JOIN categories c ON c.id = b.category_id
		WHERE a.user_id = $1 AND NOT ($2 AND a.read_at IS NOT NULL)
		ORDER BY a.created_at DESC, a.id LIMIT 100`, userID, unreadOnly)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (a budgets.Alert, err error) {
		err = row.Scan(&a.ID, &a.CategoryID, &a.CategoryName, &a.Month, &a.Threshold, &a.Limit, &a.Spent, &a.CreatedAt, &a.Read)
		a.CreatedAt = a.CreatedAt.UTC()
		return a, err
	})
}

// MarkAlertRead marks an alert as read, or returns budgets.ErrNotFound.
func (s *Store) MarkAlertRead(ctx context.Context, userID, alertID string) error {
	return s.one(ctx, `UPDATE alerts SET read_at = COALESCE(read_at, now()) WHERE user_id = $1 AND id = $2`, userID, alertID)
}

// one runs a statement that must find exactly one row.
func (s *Store) one(ctx context.Context, sql string, args ...any) error {
	result, err := s.pool.Exec(ctx, sql, args...)
	if err == nil && result.RowsAffected() == 0 {
		return budgets.ErrNotFound
	}
	return err
}
