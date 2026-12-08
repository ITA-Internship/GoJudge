//go:build integration

package postgres_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ITA-Internship/GoJudge/internal/adapters/driven/postgres"
	"github.com/jackc/pgx/v5/pgxpool"
)

func migrationsPath(t *testing.T) string {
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

func resetDatabaseSchema(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := pool.Exec(ctx, `
		DROP SCHEMA public CASCADE;
		CREATE SCHEMA public;
	`)
	if err != nil {
		t.Fatalf("reset public schema: %v", err)
	}
}

func TestMigrate_ValidationErrors(t *testing.T) {
	dsn := os.Getenv(testDBEnv)
	if dsn == "" {
		t.Fatalf("%s environment variable is required", testDBEnv)
	}

	emptyDir := t.TempDir()
	realDir := migrationsPath(t)

	tests := []struct {
		name        string
		dsn         string
		dir         string
		command     string
		wantErrIs   error
		wantErrText string
	}{
		{
			name:      "empty DSN returns ErrEmptyDSN",
			dsn:       "",
			dir:       realDir,
			command:   "up",
			wantErrIs: postgres.ErrEmptyDSN,
		},
		{
			name:      "empty dir path returns ErrNoMigrations",
			dsn:       dsn,
			dir:       "",
			command:   "up",
			wantErrIs: postgres.ErrNoMigrations,
		},
		{
			name:      "directory without sql files returns ErrNoMigrations",
			dsn:       dsn,
			dir:       emptyDir,
			command:   "up",
			wantErrIs: postgres.ErrNoMigrations,
		},
		{
			name:        "unknown command returns descriptive error",
			dsn:         dsn,
			dir:         realDir,
			command:     "sideways",
			wantErrText: "unknown migrate command",
		},
		{
			name:        "unreachable database returns error",
			dsn:         "postgres://user:pass@127.0.0.1:59999/nonexistent?sslmode=disable",
			dir:         realDir,
			command:     "up",
			wantErrText: "postgres:",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancel()

			err := postgres.Migrate(ctx, tc.dsn, tc.dir, tc.command, nil)
			if err == nil {
				t.Fatal("expected error, got nil")
			}

			if tc.wantErrIs != nil && !errors.Is(err, tc.wantErrIs) {
				t.Fatalf("got err %v, want errors.Is(_, %v)", err, tc.wantErrIs)
			}
			if tc.wantErrText != "" && !strings.Contains(err.Error(), tc.wantErrText) {
				t.Fatalf("got err %q, want substring %q", err.Error(), tc.wantErrText)
			}
		})
	}
}
