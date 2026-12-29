//go:build integration

package postgres_test

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ITA-Internship/GoJudge/internal/adapters/driven/postgres"
	"github.com/ITA-Internship/GoJudge/internal/domain/submission"
)

const testSource = "package main\n"

func countSubmissions(t *testing.T, pool *pgxpool.Pool) int {
	t.Helper()

	var n int
	if err := pool.QueryRow(t.Context(), `SELECT count(*) FROM submissions`).Scan(&n); err != nil {
		t.Fatalf("count submissions: %v", err)
	}
	return n
}

func TestSubmissionRepository_CreateStoresQueued(t *testing.T) {
	_, pool := setupMigratedProblemsRepo(t)
	repo := postgres.NewSubmissionRepository(pool)
	userID, problemID := seedUserAndProblem(t, pool)

	got, err := repo.Create(t.Context(), submission.NewSubmission{
		UserID: userID, ProblemID: problemID, SourceCode: testSource,
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if got.ID == uuid.Nil || got.ProblemID != problemID || got.State != submission.StateQueued ||
		got.Verdict != nil || got.CreatedAt.IsZero() || got.UpdatedAt.IsZero() {
		t.Fatalf("unexpected submission: %+v", got)
	}

	var (
		owner         uuid.UUID
		source, state string
		verdict       *string
	)
	err = pool.QueryRow(t.Context(),
		`SELECT user_id, source_code, state, verdict FROM submissions WHERE id = $1`, got.ID,
	).Scan(&owner, &source, &state, &verdict)
	if err != nil {
		t.Fatalf("read stored submission: %v", err)
	}
	if owner != userID || source != testSource || state != "QUEUED" || verdict != nil {
		t.Fatalf("stored owner=%s source=%q state=%s verdict=%v", owner, source, state, verdict)
	}
}

func TestSubmissionRepository_ProblemNotAvailable(t *testing.T) {
	_, pool := setupMigratedProblemsRepo(t)
	repo := postgres.NewSubmissionRepository(pool)
	userID, draftID := seedUserAndProblem(t, pool)
	if _, err := pool.Exec(t.Context(), `UPDATE problems SET status = 'draft' WHERE id = $1`, draftID); err != nil {
		t.Fatalf("unpublish problem: %v", err)
	}

	for name, problemID := range map[string]uuid.UUID{"draft": draftID, "missing": uuid.New()} {
		t.Run(name, func(t *testing.T) {
			_, err := repo.Create(t.Context(), submission.NewSubmission{
				UserID: userID, ProblemID: problemID, SourceCode: testSource,
			})
			if !errors.Is(err, submission.ErrProblemNotFound) {
				t.Fatalf("err = %v, want ErrProblemNotFound", err)
			}
		})
	}
	if n := countSubmissions(t, pool); n != 0 {
		t.Fatalf("stored %d submissions, want 0", n)
	}
}

// Concurrent requests for the same user and problem store one submission.
func TestSubmissionRepository_ConcurrentCreateStoresOne(t *testing.T) {
	_, pool := setupMigratedProblemsRepo(t)
	repo := postgres.NewSubmissionRepository(pool)
	userID, problemID := seedUserAndProblem(t, pool)

	const requests = 8
	errs := make([]error, requests)
	var wg sync.WaitGroup
	for i := range requests {
		wg.Go(func() {
			_, errs[i] = repo.Create(t.Context(), submission.NewSubmission{
				UserID: userID, ProblemID: problemID, SourceCode: testSource,
			})
		})
	}
	wg.Wait()

	created := 0
	for _, err := range errs {
		switch {
		case err == nil:
			created++
		case !errors.Is(err, submission.ErrAlreadyActive):
			t.Errorf("err = %v, want ErrAlreadyActive", err)
		}
	}
	if n := countSubmissions(t, pool); created != 1 || n != 1 {
		t.Fatalf("created = %d, stored = %d, want 1 and 1", created, n)
	}
}

// The insert joins an outer transaction and is rolled back with it (DEC-12).
func TestSubmissionRepository_JoinsTransaction(t *testing.T) {
	_, pool := setupMigratedProblemsRepo(t)
	repo := postgres.NewSubmissionRepository(pool)
	userID, problemID := seedUserAndProblem(t, pool)
	errBoom := errors.New("boom")

	err := postgres.NewTxManager(pool).WithinTx(t.Context(), func(ctx context.Context) error {
		if _, err := repo.Create(ctx, submission.NewSubmission{
			UserID: userID, ProblemID: problemID, SourceCode: testSource,
		}); err != nil {
			return err
		}
		return errBoom
	})
	if !errors.Is(err, errBoom) {
		t.Fatalf("err = %v, want errBoom", err)
	}
	if n := countSubmissions(t, pool); n != 0 {
		t.Fatalf("stored %d submissions after rollback, want 0", n)
	}
}

func TestSubmissionRepository_Failures(t *testing.T) {
	_, pool := setupMigratedProblemsRepo(t)
	repo := postgres.NewSubmissionRepository(pool)
	userID, problemID := seedUserAndProblem(t, pool)
	in := submission.NewSubmission{UserID: userID, ProblemID: problemID, SourceCode: testSource}

	canceled, cancel := context.WithCancel(t.Context())
	cancel()
	_, err := repo.Create(canceled, in)
	if !errors.Is(err, context.Canceled) || errors.Is(err, submission.ErrUnavailable) {
		t.Fatalf("canceled: err = %v, want only context.Canceled", err)
	}

	pool.Close()
	if _, err := repo.Create(t.Context(), in); !errors.Is(err, submission.ErrUnavailable) {
		t.Fatalf("closed pool: err = %v, want ErrUnavailable", err)
	}
}

// A blocked insert ends at the repository deadline and is reported as
// unavailable storage, not as an unknown error.
func TestSubmissionRepository_DeadlineIsUnavailable(t *testing.T) {
	_, pool := setupMigratedProblemsRepo(t)
	repo := postgres.NewSubmissionRepository(pool)
	userID, problemID := seedUserAndProblem(t, pool)

	tx, err := pool.Begin(t.Context())
	if err != nil {
		t.Fatalf("begin: %v", err)
	}
	defer func() { _ = tx.Rollback(context.Background()) }()
	if _, err := tx.Exec(t.Context(), `LOCK TABLE submissions IN ACCESS EXCLUSIVE MODE`); err != nil {
		t.Fatalf("lock submissions: %v", err)
	}

	_, err = repo.Create(t.Context(), submission.NewSubmission{
		UserID: userID, ProblemID: problemID, SourceCode: testSource,
	})
	if !errors.Is(err, submission.ErrUnavailable) {
		t.Fatalf("err = %v, want ErrUnavailable", err)
	}
}
