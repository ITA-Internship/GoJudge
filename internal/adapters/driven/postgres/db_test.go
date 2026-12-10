//go:build integration

package postgres_test

import (
	"context"
	"errors"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/ITA-Internship/GoJudge/internal/adapters/driven/postgres"
	"github.com/jackc/pgx/v5/pgxpool"
)

const testDBEnv = "TEST_DATABASE_URL"

func testDatabaseDSN(t *testing.T) string {
	t.Helper()

	dsn := strings.TrimSpace(os.Getenv(testDBEnv))
	if dsn == "" {
		t.Fatalf("%s environment variable is required for integration tests", testDBEnv)
	}

	parsed, err := url.Parse(dsn)
	if err != nil {
		t.Fatalf("invalid %s: %v", testDBEnv, err)
	}

	dbName := strings.TrimPrefix(parsed.Path, "/")
	if dbName == "" || !strings.HasSuffix(dbName, "_test") {
		t.Fatalf(
			"refusing to run destructive integration tests against database %q: target database name must end with \"_test\"",
			dbName,
		)
	}

	return dsn
}

func SetupTestPool(t *testing.T) *pgxpool.Pool {
	t.Helper()

	dsn := testDatabaseDSN(t)
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	pool, err := postgres.NewPool(ctx, postgres.Config{
		DSN:            dsn,
		MaxConns:       4,
		MinConns:       1,
		ConnectTimeout: 3 * time.Second,
	})
	if err != nil {
		t.Fatalf("failed to initialize test postgres pool: %v", err)
	}

	t.Cleanup(pool.Close)

	return pool
}

func TestConnectionNoSchema(t *testing.T) {
	pool := SetupTestPool(t)

	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()

	var result int
	err := pool.QueryRow(ctx, `SELECT 1`).Scan(&result)
	if err != nil {
		t.Fatalf("expected SELECT 1 to succeed on no schema DB, got %v", err)
	}
	if result != 1 {
		t.Fatalf("expected result 1 got %d", result)
	}
}

func TestConnectionFailure(t *testing.T) {
	t.Run("empty DSN", func(t *testing.T) {
		t.Parallel()

		ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
		defer cancel()

		pool, err := postgres.NewPool(ctx, postgres.Config{DSN: ""})
		if pool != nil {
			pool.Close()
		}
		if !errors.Is(err, postgres.ErrEmptyDSN) {
			t.Fatalf("expected ErrEmptyDSN, got %v", err)
		}
	})

	t.Run("unreachable host", func(t *testing.T) {
		t.Parallel()

		ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
		defer cancel()

		pool, err := postgres.NewPool(ctx, postgres.Config{
			DSN:            "postgres://user:pass@127.0.0.1:59999/nonexistent?sslmode=disable",
			ConnectTimeout: 500 * time.Millisecond,
		})
		if err == nil {
			pool.Close()
			t.Fatal("expected connection error for unreachable host, got nil")
		}
	})
}
