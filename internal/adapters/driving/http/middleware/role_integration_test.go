//go:build integration

package middleware_test

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ITA-Internship/GoJudge/internal/adapters/driven/postgres"
	"github.com/ITA-Internship/GoJudge/internal/adapters/driven/userbridge"
	"github.com/ITA-Internship/GoJudge/internal/adapters/driving/http/middleware"
	"github.com/ITA-Internship/GoJudge/internal/core/auth"
	"github.com/ITA-Internship/GoJudge/internal/core/user"
)

const testDBEnv = "TEST_DATABASE_URL"

// subjectValidator accepts any token and uses the token itself as the subject,
// so a test chooses the caller by the Bearer value it sends.
type subjectValidator struct{}

func (subjectValidator) ValidateToken(_ context.Context, rawToken string) (user.IdentityClaims, error) {
	return user.IdentityClaims{Subject: rawToken}, nil
}

// TestRequireRole_RoleFromPostgres checks SPEC-F01 FR-11/FR-12 end to end:
// the role comes from PostgreSQL on every request, so promoting a user in the
// database changes the next response without a new token.
func TestRequireRole_RoleFromPostgres(t *testing.T) {
	pool := setupMigratedPool(t)

	svc, err := auth.NewService(subjectValidator{}, user.NewUserProvisioner(userbridge.New(postgres.NewUserRepository(pool))))
	if err != nil {
		t.Fatalf("create auth service: %v", err)
	}

	ok := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })
	logger := slog.New(slog.DiscardHandler)
	handler := middleware.Authenticate(svc, logger)(middleware.RequireRole(logger, user.RoleAdministrator)(ok))

	const subject = "auth0|integration-role-check"
	call := func() int {
		req := httptest.NewRequest(http.MethodGet, "/admin", nil)
		req.Header.Set("Authorization", "Bearer "+subject)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		return rec.Code
	}

	// First request provisions the user with the default learner role.
	if got := call(); got != http.StatusForbidden {
		t.Fatalf("new learner: status = %d, want %d", got, http.StatusForbidden)
	}

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	tag, err := pool.Exec(ctx, `UPDATE users SET role = 'administrator' WHERE auth_subject = $1`, subject)
	if err != nil {
		t.Fatalf("promote user: %v", err)
	}
	if tag.RowsAffected() != 1 {
		t.Fatalf("promote user: %d rows updated, want 1", tag.RowsAffected())
	}

	if got := call(); got != http.StatusOK {
		t.Fatalf("promoted administrator: status = %d, want %d", got, http.StatusOK)
	}

	if _, err := pool.Exec(ctx, `UPDATE users SET role = 'learner' WHERE auth_subject = $1`, subject); err != nil {
		t.Fatalf("demote user: %v", err)
	}
	if got := call(); got != http.StatusForbidden {
		t.Fatalf("demoted learner: status = %d, want %d", got, http.StatusForbidden)
	}
}

// setupMigratedPool returns a pool on a fresh schema with all migrations
// applied. The schema is dropped when the test ends.
func setupMigratedPool(t *testing.T) *pgxpool.Pool {
	t.Helper()

	baseDSN := strings.TrimSpace(os.Getenv(testDBEnv))
	if baseDSN == "" {
		t.Fatalf("%s environment variable is required for integration tests", testDBEnv)
	}
	u, err := url.Parse(baseDSN)
	if err != nil {
		t.Fatalf("invalid %s: %v", testDBEnv, err)
	}
	if name := strings.TrimPrefix(u.Path, "/"); !strings.HasSuffix(name, "_test") {
		t.Fatalf("refusing to run against database %q: name must end with \"_test\"", name)
	}

	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()

	admin, err := postgres.NewPool(ctx, postgres.Config{DSN: baseDSN, MaxConns: 2, ConnectTimeout: 3 * time.Second})
	if err != nil {
		t.Fatalf("connect to test database: %v", err)
	}
	t.Cleanup(admin.Close)

	var suffix [6]byte
	if _, err := rand.Read(suffix[:]); err != nil {
		t.Fatalf("generate schema suffix: %v", err)
	}
	schema := "test_authz_" + hex.EncodeToString(suffix[:])
	quoted := pgx.Identifier{schema}.Sanitize()
	if _, err := admin.Exec(ctx, fmt.Sprintf(`CREATE SCHEMA %s`, quoted)); err != nil {
		t.Fatalf("create schema: %v", err)
	}
	t.Cleanup(func() {
		dropCtx, dropCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer dropCancel()
		if _, err := admin.Exec(dropCtx, fmt.Sprintf(`DROP SCHEMA IF EXISTS %s CASCADE`, quoted)); err != nil {
			t.Errorf("drop schema %s: %v", schema, err)
		}
	})

	q := u.Query()
	q.Set("search_path", schema)
	u.RawQuery = q.Encode()
	dsn := u.String()

	if err := postgres.Migrate(ctx, dsn, migrationsDir(t), "up", nil); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}

	pool, err := postgres.NewPool(ctx, postgres.Config{DSN: dsn, MaxConns: 4, ConnectTimeout: 3 * time.Second})
	if err != nil {
		t.Fatalf("connect to test schema: %v", err)
	}
	t.Cleanup(pool.Close)
	return pool
}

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
