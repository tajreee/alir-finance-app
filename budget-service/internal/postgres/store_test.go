package postgres

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"finance/budget-service/internal/budgets"
	"finance/budget-service/internal/events"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// newTestPool returns a pool that works in its own temporary schema, which is
// dropped after the test. The real tables are never touched.
func newTestPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	base := os.Getenv("TEST_DATABASE_URL")
	if base == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()

	admin, err := Connect(ctx, base)
	if err != nil {
		t.Fatal(err)
	}
	schema := "test_" + strings.ToLower(rand.Text())
	quoted := pgx.Identifier{schema}.Sanitize()
	if _, err := admin.Exec(ctx, "CREATE SCHEMA "+quoted); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		defer admin.Close()
		if _, err := admin.Exec(context.Background(), "DROP SCHEMA "+quoted+" CASCADE"); err != nil {
			t.Errorf("drop test schema: %v", err)
		}
	})

	u, err := url.Parse(base)
	if err != nil {
		t.Fatal("TEST_DATABASE_URL is not a valid URL")
	}
	query := u.Query()
	query.Set("search_path", schema)
	u.RawQuery = query.Encode()
	pool, err := Connect(ctx, u.String())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	return pool
}

// world is a user with one expense category and what a test needs to act.
type world struct {
	*testing.T
	store      *Store
	user, food string
}

func newWorld(t *testing.T) *world {
	t.Helper()
	pool := newTestPool(t)
	if _, err := Migrate(t.Context(), pool); err != nil {
		t.Fatal(err)
	}
	w := &world{t, NewStore(pool), uuid.NewString(), uuid.NewString()}
	w.category(events.Category{ID: w.food, UserID: w.user, Name: "Food", Kind: "EXPENSE"})
	return w
}

func (w *world) category(c events.Category) {
	w.Helper()
	if err := w.store.SaveCategory(w.Context(), c); err != nil {
		w.Fatal(err)
	}
}

func (w *world) save(t events.Transaction) {
	w.Helper()
	if t.UserID == "" {
		t.UserID = w.user
	}
	if err := w.store.SaveTransaction(w.Context(), t); err != nil {
		w.Fatal(err)
	}
}

// spend records a new expense for food and returns its ID.
func (w *world) spend(amount int64, date string) string {
	w.Helper()
	id := uuid.NewString()
	w.save(events.Transaction{ID: id, Type: "EXPENSE", CategoryID: &w.food, Amount: amount, Date: date})
	return id
}

func (w *world) limit(amount int64) {
	w.Helper()
	if err := w.store.SetBudget(w.Context(), w.user, w.food, amount); err != nil {
		w.Fatal(err)
	}
}

// thisMonth returns a day in the current month, because there are no alerts for
// months before the budget.
func thisMonth(day int) string {
	return budgets.Month(time.Now().UTC()).AddDate(0, 0, day-1).Format(time.DateOnly)
}

func (w *world) expectSpent(month string, want int64) {
	w.Helper()
	date, err := time.Parse(time.DateOnly, month+"-01")
	if err != nil {
		w.Fatal(err)
	}
	got, err := w.store.Budgets(w.Context(), w.user, date)
	if err != nil || len(got) != 1 || got[0].Spent != want {
		w.Errorf("budgets in %s = %+v, error = %v, want %d spent", month, got, err, want)
	}
}

// expectAlerts compares the alerts, oldest first, such as "80:850 100:1000".
func (w *world) expectAlerts(want string) {
	w.Helper()
	alerts, err := w.store.Alerts(w.Context(), w.user, false)
	if err != nil {
		w.Fatal(err)
	}
	var got []string
	for _, a := range alerts {
		got = append([]string{fmt.Sprintf("%d:%d", a.Threshold, a.Spent)}, got...)
	}
	if strings.Join(got, " ") != want {
		w.Errorf("alerts = %v, want %q", got, want)
	}
}

func TestSpentFollowsTheLedger(t *testing.T) {
	w := newWorld(t)
	w.limit(1000)
	w.spend(100, "2026-11-30")
	lunch := w.spend(200, "2026-12-01")
	w.spend(300, "2026-12-31")
	w.expectSpent("2026-11", 100)
	w.expectSpent("2026-12", 500)
	w.expectSpent("2027-01", 0)

	// Moved to another month, then turned into a transfer, then deleted.
	w.save(events.Transaction{ID: lunch, Version: 1, Type: "EXPENSE", CategoryID: &w.food, Amount: 250, Date: "2027-01-15"})
	w.expectSpent("2026-12", 300)
	w.expectSpent("2027-01", 250)
	w.save(events.Transaction{ID: lunch, Version: 2, Type: "TRANSFER", Amount: 250, Date: "2027-01-15"})
	w.expectSpent("2027-01", 0)
	w.save(events.Transaction{ID: lunch, Version: 3, Type: "EXPENSE", CategoryID: &w.food, Amount: 260, Date: "2027-01-15"})
	w.save(events.Transaction{ID: lunch, Version: 4, Deleted: true})
	w.expectSpent("2027-01", 0)
}

func TestRepeatedAndLateEventsChangeNothing(t *testing.T) {
	w := newWorld(t)
	w.limit(1000)
	created := events.Transaction{ID: uuid.NewString(), Type: "EXPENSE", CategoryID: &w.food, Amount: 100, Date: "2026-12-01"}
	updated := created
	updated.Version, updated.Amount = 1, 150
	for _, e := range []events.Transaction{updated, created, updated, created} {
		w.save(e)
	}
	w.expectSpent("2026-12", 150)

	// The deletion arrives first.
	other := events.Transaction{ID: uuid.NewString(), Type: "EXPENSE", CategoryID: &w.food, Amount: 500, Date: "2026-12-01"}
	w.save(events.Transaction{ID: other.ID, Version: 1, Deleted: true})
	w.save(other)
	w.expectSpent("2026-12", 150)

	w.category(events.Category{ID: w.food, UserID: w.user, Name: "Groceries", Kind: "EXPENSE", Version: 2})
	w.category(events.Category{ID: w.food, UserID: w.user, Name: "Old name", Kind: "EXPENSE", Version: 1})
	got, err := w.store.Budgets(t.Context(), w.user, time.Now())
	if err != nil || len(got) != 1 || got[0].CategoryName != "Groceries" {
		t.Errorf("budgets = %+v, error = %v", got, err)
	}
}

func TestAlertsFireOncePerThreshold(t *testing.T) {
	w := newWorld(t)
	w.limit(1000)
	w.spend(799, thisMonth(1))
	w.expectAlerts("")
	w.spend(1, thisMonth(28))
	w.expectAlerts("80:800")
	w.spend(100, thisMonth(3))
	w.expectAlerts("80:800")
	last := w.spend(100, thisMonth(4))
	w.expectAlerts("80:800 100:1000")

	// Falling below and rising again is not news.
	w.save(events.Transaction{ID: last, Version: 1, Deleted: true})
	w.spend(150, thisMonth(5))
	w.expectAlerts("80:800 100:1000")

	// A new limit is a new budget. The next month starts from zero.
	w.limit(1200)
	w.spend(1, thisMonth(6))
	w.expectAlerts("80:800 100:1000 80:1051")
	next, _ := time.Parse(time.DateOnly, thisMonth(1))
	w.spend(5000, next.AddDate(0, 1, 0).Format(time.DateOnly))
	w.expectAlerts("80:800 100:1000 80:1051 100:5000")
}

func TestAJumpGivesOneAlert(t *testing.T) {
	w := newWorld(t)
	w.limit(1000)
	big := w.spend(3000, thisMonth(1))
	w.expectAlerts("100:3000")
	w.save(events.Transaction{ID: big, Version: 1, Type: "EXPENSE", CategoryID: &w.food, Amount: 850, Date: thisMonth(1)})
	w.expectAlerts("100:3000")
}

func TestNoAlertsForMonthsBeforeTheBudget(t *testing.T) {
	w := newWorld(t)
	w.limit(1000)
	w.spend(5000, "2020-01-15")
	w.expectAlerts("")
}

func TestUsersAreSeparate(t *testing.T) {
	w := newWorld(t)
	w.limit(1000)
	w.spend(1000, thisMonth(1))
	budi := uuid.NewString()
	ctx := t.Context()
	// Someone else's category ID does not help.
	if err := w.store.SetBudget(ctx, budi, w.food, 1); !errors.Is(err, budgets.ErrCategory) {
		t.Errorf("SetBudget: error = %v", err)
	}
	if err := w.store.DeleteBudget(ctx, budi, w.food); !errors.Is(err, budgets.ErrNotFound) {
		t.Errorf("DeleteBudget: error = %v", err)
	}
	mine, err := w.store.Alerts(ctx, w.user, true)
	if err != nil || len(mine) != 1 {
		t.Fatalf("alerts = %+v, error = %v", mine, err)
	}
	if err := w.store.MarkAlertRead(ctx, budi, mine[0].ID); !errors.Is(err, budgets.ErrNotFound) {
		t.Errorf("MarkAlertRead: error = %v", err)
	}
	theirs, err1 := w.store.Budgets(ctx, budi, time.Now())
	alerts, err2 := w.store.Alerts(ctx, budi, false)
	if len(theirs) != 0 || len(alerts) != 0 || errors.Join(err1, err2) != nil {
		t.Errorf("budi sees %+v and %+v, errors = %v, %v", theirs, alerts, err1, err2)
	}
	// An expense of another user with the same category ID does not count.
	w.save(events.Transaction{ID: uuid.NewString(), UserID: budi, Type: "EXPENSE", CategoryID: &w.food, Amount: 7, Date: thisMonth(1)})
	w.expectSpent(thisMonth(1)[:7], 1000)

	for range 2 { // reading twice is fine
		if err := w.store.MarkAlertRead(ctx, w.user, mine[0].ID); err != nil {
			t.Errorf("MarkAlertRead: %v", err)
		}
	}
	if unread, err := w.store.Alerts(ctx, w.user, true); err != nil || len(unread) != 0 {
		t.Errorf("unread = %+v, error = %v", unread, err)
	}
	if err := w.store.DeleteBudget(ctx, w.user, w.food); err != nil {
		t.Error(err)
	}
	w.expectAlerts("")
}

func TestWhichCategoriesCanHaveABudget(t *testing.T) {
	w := newWorld(t)
	salary, old := uuid.NewString(), uuid.NewString()
	w.category(events.Category{ID: salary, UserID: w.user, Name: "Salary", Kind: "INCOME"})
	w.category(events.Category{ID: old, UserID: w.user, Name: "Old", Kind: "EXPENSE", Archived: true})
	for name, id := range map[string]string{"income": salary, "archived": old, "unknown": uuid.NewString()} {
		if err := w.store.SetBudget(t.Context(), w.user, id, 1); !errors.Is(err, budgets.ErrCategory) {
			t.Errorf("%s: error = %v, want ErrCategory", name, err)
		}
	}
}

func TestOnlyAnOutageCountsAsUnavailable(t *testing.T) {
	w := newWorld(t)
	bad := events.Transaction{ID: "not a uuid", UserID: w.user, Type: "TRANSFER", Amount: 1, Date: "2026-12-01"}
	if err := w.store.SaveTransaction(t.Context(), bad); err == nil || errors.Is(err, events.ErrUnavailable) {
		t.Errorf("wrong data: error = %v", err)
	}
	down, err := pgxpool.New(t.Context(), "postgres://nobody@127.0.0.1:1/none")
	if err != nil {
		t.Fatal(err)
	}
	defer down.Close()
	if err := NewStore(down).SaveCategory(t.Context(), events.Category{ID: w.food, UserID: w.user}); !errors.Is(err, events.ErrUnavailable) {
		t.Errorf("database down: error = %v, want ErrUnavailable", err)
	}
}
