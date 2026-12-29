//go:build integration

// Package testdb gives integration tests an isolated PostgreSQL schema.
package testdb

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ITA-Internship/GoJudge/internal/adapters/driven/postgres"
)

const (
	dsnEnv = "TEST_DATABASE_URL"

	setupTimeout = 30 * time.Second
	dropTimeout  = 5 * time.Second
)

// New creates an empty, migrated schema for one test and returns a pool that
// works inside it. The schema is dropped when the test ends.
func New(t *testing.T) *pgxpool.Pool {
	t.Helper()

	base := strings.TrimSpace(os.Getenv(dsnEnv))
	if base == "" {
		t.Fatalf("%s is required for integration tests", dsnEnv)
	}
	u, err := url.Parse(base)
	if err != nil {
		// The parse error repeats the DSN, which contains the password.
		t.Fatalf("%s is not a valid URL", dsnEnv)
	}
	// The suffix check protects a real database from test runs.
	if !strings.HasSuffix(u.Path, "_test") {
		t.Fatalf("%s must point to a database ending in _test", dsnEnv)
	}

	ctx, cancel := context.WithTimeout(t.Context(), setupTimeout)
	defer cancel()

	admin, err := postgres.NewPool(ctx, postgres.Config{DSN: base})
	if err != nil {
		t.Fatalf("connect to test database: %v", err)
	}
	t.Cleanup(admin.Close)

	// Test packages run in parallel against one database, so the name is random.
	var suffix [8]byte
	if _, err := rand.Read(suffix[:]); err != nil {
		t.Fatalf("generate schema name: %v", err)
	}
	schema := "test_" + hex.EncodeToString(suffix[:])
	if _, err := admin.Exec(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatalf("create schema %s: %v", schema, err)
	}
	t.Cleanup(func() {
		// t.Context is already cancelled during cleanup.
		dropCtx, cancel := context.WithTimeout(context.Background(), dropTimeout)
		defer cancel()
		if _, err := admin.Exec(dropCtx, "DROP SCHEMA "+schema+" CASCADE"); err != nil {
			t.Errorf("drop schema %s: %v", schema, err)
		}
	})

	// search_path makes every connection work inside the new schema.
	q := u.Query()
	q.Set("search_path", schema)
	u.RawQuery = q.Encode()

	if err := postgres.Migrate(ctx, u.String(), migrationsDir(t), "up", nil); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}

	pool, err := postgres.NewPool(ctx, postgres.Config{DSN: u.String()})
	if err != nil {
		t.Fatalf("connect to schema %s: %v", schema, err)
	}
	t.Cleanup(pool.Close)
	return pool
}

// migrationsDir finds the migrations from the module root, so that a test in
// any package can use New.
func migrationsDir(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatalf("get working directory: %v", err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return filepath.Join(dir, "migrations")
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("go.mod not found in any parent directory")
		}
		dir = parent
	}
}
