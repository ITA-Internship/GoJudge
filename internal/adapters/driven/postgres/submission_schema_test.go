//go:build integration

package postgres_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// seedUserAndProblem inserts one user and one published problem.
func seedUserAndProblem(t *testing.T, pool *pgxpool.Pool) (userID, problemID uuid.UUID) {
	t.Helper()

	err := pool.QueryRow(t.Context(),
		`INSERT INTO users (auth_subject) VALUES ($1) RETURNING id`,
		"test|"+uuid.NewString(),
	).Scan(&userID)
	if err != nil {
		t.Fatalf("seed user: %v", err)
	}

	err = pool.QueryRow(t.Context(),
		`INSERT INTO problems (title, difficulty, status) VALUES ('Two Sum', 800, 'published') RETURNING id`,
	).Scan(&problemID)
	if err != nil {
		t.Fatalf("seed problem: %v", err)
	}
	return userID, problemID
}

// assertConstraint checks that err is a violation of the named constraint.
// An empty name means that no error is expected.
func assertConstraint(t *testing.T, err error, want string) {
	t.Helper()

	if want == "" {
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		return
	}
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) {
		t.Fatalf("err = %v, want violation of %s", err, want)
	}
	if pgErr.ConstraintName != want {
		t.Fatalf("constraint = %q, want %q", pgErr.ConstraintName, want)
	}
}

func TestSubmissionsSchema_Checks(t *testing.T) {
	_, pool := setupMigratedProblemsRepo(t)

	const (
		sizeChk    = "submissions_source_code_size_chk"
		attemptChk = "submissions_attempt_chk"
		stateChk   = "submissions_state_verdict_chk"
	)
	verdict := func(v string) *string { return &v }

	tests := []struct {
		name    string
		source  string
		state   string
		verdict *string
		attempt int
		want    string
	}{
		{name: "queued", source: "x", state: "QUEUED"},
		{name: "running", source: "x", state: "RUNNING", attempt: 1},
		{name: "cancelled", source: "x", state: "CANCELLED"},
		{name: "completed accepted", source: "x", state: "COMPLETED", verdict: verdict("ACCEPTED"), attempt: 1},
		{name: "failed internal error", source: "x", state: "FAILED", verdict: verdict("INTERNAL_ERROR"), attempt: 3},
		{name: "source of 65536 bytes", source: strings.Repeat("x", 65536), state: "QUEUED"},

		{name: "empty source", source: "", state: "QUEUED", want: sizeChk},
		{name: "source of 65537 bytes", source: strings.Repeat("x", 65537), state: "QUEUED", want: sizeChk},
		{name: "size is in bytes, not characters", source: strings.Repeat("ї", 32769), state: "QUEUED", want: sizeChk},
		{name: "negative attempt", source: "x", state: "QUEUED", attempt: -1, want: attemptChk},
		{name: "queued with verdict", source: "x", state: "QUEUED", verdict: verdict("ACCEPTED"), want: stateChk},
		{name: "cancelled with verdict", source: "x", state: "CANCELLED", verdict: verdict("INTERNAL_ERROR"), want: stateChk},
		{name: "completed without verdict", source: "x", state: "COMPLETED", want: stateChk},
		{name: "failed without verdict", source: "x", state: "FAILED", want: stateChk},
		{name: "failed with test verdict", source: "x", state: "FAILED", verdict: verdict("WRONG_ANSWER"), want: stateChk},
		{name: "unknown state", source: "x", state: "PENDING", want: stateChk},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// A new user and problem per case keep the unique index out of the way.
			userID, problemID := seedUserAndProblem(t, pool)

			_, err := pool.Exec(t.Context(),
				`INSERT INTO submissions (user_id, problem_id, source_code, state, verdict, attempt)
				 VALUES ($1, $2, $3, $4, $5, $6)`,
				userID, problemID, tc.source, tc.state, tc.verdict, tc.attempt,
			)
			assertConstraint(t, err, tc.want)
		})
	}
}

func TestSubmissionsSchema_OneActivePerUserAndProblem(t *testing.T) {
	_, pool := setupMigratedProblemsRepo(t)
	userID, problemID := seedUserAndProblem(t, pool)

	insert := func() error {
		_, err := pool.Exec(t.Context(),
			`INSERT INTO submissions (user_id, problem_id, source_code) VALUES ($1, $2, 'x')`,
			userID, problemID,
		)
		return err
	}
	const activeIdx = "submissions_one_active_per_user_problem"

	assertConstraint(t, insert(), "")
	assertConstraint(t, insert(), activeIdx) // the first one is QUEUED

	if _, err := pool.Exec(t.Context(), `UPDATE submissions SET state = 'RUNNING'`); err != nil {
		t.Fatalf("set RUNNING: %v", err)
	}
	assertConstraint(t, insert(), activeIdx)

	if _, err := pool.Exec(t.Context(), `UPDATE submissions SET state = 'COMPLETED', verdict = 'ACCEPTED'`); err != nil {
		t.Fatalf("set COMPLETED: %v", err)
	}
	assertConstraint(t, insert(), "") // a finished submission does not block a new one
}

func TestSubmissionsSchema_ParentsCannotBeDeleted(t *testing.T) {
	_, pool := setupMigratedProblemsRepo(t)
	userID, problemID := seedUserAndProblem(t, pool)

	if _, err := pool.Exec(t.Context(),
		`INSERT INTO submissions (user_id, problem_id, source_code) VALUES ($1, $2, 'x')`,
		userID, problemID,
	); err != nil {
		t.Fatalf("seed submission: %v", err)
	}

	_, err := pool.Exec(t.Context(), `DELETE FROM users WHERE id = $1`, userID)
	assertConstraint(t, err, "submissions_user_id_fkey")

	_, err = pool.Exec(t.Context(), `DELETE FROM problems WHERE id = $1`, problemID)
	assertConstraint(t, err, "submissions_problem_id_fkey")
}
