//go:build integration

package postgres_test

import (
	"bytes"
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
	return filepath.Join("..", "..", "..", "..", "migrations")
}

func resetDatabaseSchema(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, _ = pool.Exec(ctx, `DROP TABLE IF EXISTS users, roles, goose_db_version`)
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

func TestMigrate_CommandsLifecycle(t *testing.T) {
	dsn := os.Getenv(testDBEnv)
	if dsn == "" {
		t.Fatalf("%s environment variable is required", testDBEnv)
	}

	pool := SetupTestPool(t)
	resetDatabaseSchema(t, pool)
	t.Cleanup(func() { resetDatabaseSchema(t, pool) })

	dir := migrationsPath(t)

	steps := []struct {
		name            string
		command         string
		wantOutSubstr   string
		wantTablesExist bool
	}{
		{
			name:            "up applies all migrations",
			command:         "up",
			wantTablesExist: true,
		},
		{
			name:            "status reports applied migration",
			command:         "status",
			wantOutSubstr:   "applied",
			wantTablesExist: true,
		},
		{
			name:            "down rolls back migration cleanly",
			command:         "down",
			wantTablesExist: false,
		},
	}

	for _, step := range steps {
		t.Run(step.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
			defer cancel()

			var out bytes.Buffer
			if err := postgres.Migrate(ctx, dsn, dir, step.command, &out); err != nil {
				t.Fatalf("Migrate(%q) failed: %v", step.command, err)
			}

			if step.wantOutSubstr != "" && !strings.Contains(out.String(), step.wantOutSubstr) {
				t.Errorf("Migrate(%q) output = %q, want substring %q", step.command, out.String(), step.wantOutSubstr)
			}

			var usersExists, rolesExists bool
			err := pool.QueryRow(ctx, `
				SELECT
					to_regclass('public.users') IS NOT NULL,
					to_regclass('public.roles') IS NOT NULL
			`).Scan(&usersExists, &rolesExists)
			if err != nil {
				t.Fatalf("check tables existence: %v", err)
			}

			if usersExists != step.wantTablesExist || rolesExists != step.wantTablesExist {
				t.Errorf("after %q: usersExists=%v, rolesExists=%v, want %v",
					step.command, usersExists, rolesExists, step.wantTablesExist)
			}
		})
	}
}
