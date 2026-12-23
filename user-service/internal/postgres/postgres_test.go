package postgres

import (
	"context"
	"crypto/rand"
	"errors"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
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

func TestMigrateCanRunTwice(t *testing.T) {
	pool := newTestPool(t)
	first, err := Migrate(t.Context(), pool)
	if err != nil {
		t.Fatal(err)
	}
	if first == 0 {
		t.Error("the first run should apply migrations")
	}
	second, err := Migrate(t.Context(), pool)
	if err != nil {
		t.Fatal(err)
	}
	if second != 0 {
		t.Errorf("the second run applied %d migrations, want 0", second)
	}
}

func TestUsersTableRules(t *testing.T) {
	pool := newTestPool(t)
	if _, err := Migrate(t.Context(), pool); err != nil {
		t.Fatal(err)
	}
	insert := func(email, currency string) error {
		_, err := pool.Exec(t.Context(), `
			INSERT INTO users (email, display_name, password_hash, currency, timezone)
			VALUES ($1, 'Ana', 'hash', $2, 'Asia/Jakarta')`, email, currency)
		return err
	}
	if err := insert("ana@example.com", "IDR"); err != nil {
		t.Fatalf("a valid user was refused: %v", err)
	}

	const uniqueViolation, checkViolation = "23505", "23514"
	tests := []struct{ name, email, currency, code string }{
		{"duplicate email", "ana@example.com", "IDR", uniqueViolation},
		{"upper case email", "Budi@example.com", "IDR", checkViolation},
		{"invalid currency", "budi@example.com", "rupiah", checkViolation},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var pgErr *pgconn.PgError
			if err := insert(tt.email, tt.currency); !errors.As(err, &pgErr) || pgErr.Code != tt.code {
				t.Errorf("error = %v, want code %s", err, tt.code)
			}
		})
	}
}

func TestConnectFailsWhenDatabaseIsUnreachable(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	// Port 1 is never a PostgreSQL server.
	pool, err := Connect(ctx, "postgres://nobody:hunter2@127.0.0.1:1/none?sslmode=disable")
	if err == nil {
		pool.Close()
		t.Fatal("expected an error")
	}
	if strings.Contains(err.Error(), "hunter2") {
		t.Error("the error message contains the password")
	}
}
