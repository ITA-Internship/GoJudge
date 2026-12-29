//go:build integration

package api_test

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ITA-Internship/GoJudge/internal/adapters/driven/postgres"
)

// newTestDatabase creates an empty, migrated schema for one test and returns a
// pool that works inside it. The schema is dropped when the test ends.
func newTestDatabase(t *testing.T) *pgxpool.Pool {
	t.Helper()
	base := os.Getenv("TEST_DATABASE_URL")
	u, err := url.Parse(base)
	// The suffix check protects a real database from test runs.
	if err != nil || !strings.HasSuffix(u.Path, "_test") {
		t.Fatal("TEST_DATABASE_URL must point to a database ending in _test")
	}

	admin, err := postgres.NewPool(t.Context(), postgres.Config{DSN: base})
	if err != nil {
		t.Fatalf("connect to test database: %v", err)
	}
	t.Cleanup(admin.Close)

	schema := fmt.Sprintf("test_%d", time.Now().UnixNano())
	if _, err := admin.Exec(t.Context(), "CREATE SCHEMA "+schema); err != nil {
		t.Fatalf("create schema %s: %v", schema, err)
	}
	t.Cleanup(func() {
		// t.Context is already cancelled during cleanup.
		if _, err := admin.Exec(context.Background(), "DROP SCHEMA "+schema+" CASCADE"); err != nil {
			t.Errorf("drop schema %s: %v", schema, err)
		}
	})

	// search_path makes every connection work inside the new schema.
	q := u.Query()
	q.Set("search_path", schema)
	u.RawQuery = q.Encode()

	if err := postgres.Migrate(t.Context(), u.String(), "../../../migrations", "up", nil); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}

	pool, err := postgres.NewPool(t.Context(), postgres.Config{DSN: u.String()})
	if err != nil {
		t.Fatalf("connect to schema %s: %v", schema, err)
	}
	t.Cleanup(pool.Close)
	return pool
}
