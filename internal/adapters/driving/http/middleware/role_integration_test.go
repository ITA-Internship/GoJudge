//go:build integration

package middleware_test

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/ITA-Internship/GoJudge/internal/adapters/driven/postgres"
	"github.com/ITA-Internship/GoJudge/internal/adapters/driven/userbridge"
	"github.com/ITA-Internship/GoJudge/internal/adapters/driving/http/middleware"
	"github.com/ITA-Internship/GoJudge/internal/core/auth"
	"github.com/ITA-Internship/GoJudge/internal/core/user"
	"github.com/ITA-Internship/GoJudge/internal/observability"
	"github.com/ITA-Internship/GoJudge/test/integration/testdb"
)

// subjectValidator accepts any token and returns a fixed subject, so that the
// token and the subject can be looked for in the logs separately.
type subjectValidator string

func (s subjectValidator) ValidateToken(context.Context, string) (user.IdentityClaims, error) {
	return user.IdentityClaims{Subject: string(s)}, nil
}

// TestRequireRole_RoleFromPostgres checks SPEC-F01 FR-11/FR-12 end to end:
// the role comes from PostgreSQL on every request, so promoting a user in the
// database changes the next response without a new token. Each denial is logged
// with the stored user ID and without the token (AC-19).
func TestRequireRole_RoleFromPostgres(t *testing.T) {
	const (
		token   = "secret-token"
		subject = "auth0|integration-role-check"
	)
	pool := testdb.New(t)

	svc, err := auth.NewService(subjectValidator(subject), user.NewUserProvisioner(userbridge.New(postgres.NewUserRepository(pool))))
	if err != nil {
		t.Fatalf("create auth service: %v", err)
	}

	var logs bytes.Buffer
	logger := observability.NewLogger(&logs, slog.LevelDebug)
	ok := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })
	handler := middleware.Authenticate(svc, logger)(middleware.RequireRole(logger, user.RoleAdministrator)(ok))

	call := func() int {
		logs.Reset()
		req := httptest.NewRequest(http.MethodGet, "/admin", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		return rec.Code
	}

	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()

	// The first request provisions the user with the default learner role.
	if got := call(); got != http.StatusForbidden {
		t.Fatalf("new learner: status = %d, want %d", got, http.StatusForbidden)
	}
	var userID string
	if err := pool.QueryRow(ctx, `SELECT id::text FROM users WHERE auth_subject = $1`, subject).Scan(&userID); err != nil {
		t.Fatalf("read user ID: %v", err)
	}
	assertDenialLogged(t, logs.String(), userID, token, subject)

	setRole := func(role user.Role) {
		t.Helper()
		tag, err := pool.Exec(ctx, `UPDATE users SET role = $1 WHERE id = $2`, string(role), userID)
		if err != nil {
			t.Fatalf("set role %s: %v", role, err)
		}
		if tag.RowsAffected() != 1 {
			t.Fatalf("set role %s: %d rows updated, want 1", role, tag.RowsAffected())
		}
	}

	setRole(user.RoleAdministrator)
	if got := call(); got != http.StatusOK {
		t.Fatalf("promoted administrator: status = %d, want %d", got, http.StatusOK)
	}
	if logs.Len() != 0 {
		t.Errorf("allowed request was logged as a denial: %s", logs.String())
	}

	setRole(user.RoleLearner)
	if got := call(); got != http.StatusForbidden {
		t.Fatalf("demoted learner: status = %d, want %d", got, http.StatusForbidden)
	}
	assertDenialLogged(t, logs.String(), userID, token, subject)
}

// assertDenialLogged expects exactly one log line: a role_not_allowed denial of
// userID that contains none of secrets.
func assertDenialLogged(t *testing.T, logs, userID string, secrets ...string) {
	t.Helper()

	var entry map[string]any
	if err := json.Unmarshal([]byte(logs), &entry); err != nil {
		t.Fatalf("want one JSON log line, got %q: %v", logs, err)
	}
	if got := entry["reason_code"]; got != middleware.ReasonRoleNotAllowed {
		t.Errorf("reason_code = %v, want %q", got, middleware.ReasonRoleNotAllowed)
	}
	if got := entry["user_id"]; got != userID {
		t.Errorf("user_id = %v, want %q", got, userID)
	}
	for _, secret := range secrets {
		if strings.Contains(logs, secret) {
			t.Errorf("log contains %q: %s", secret, logs)
		}
	}
}
