//go:build integration

// PostgreSQL integration tests for F02-01 (S3-08 AC-01, AC-02, AC-03, AC-06,
// AC-07, AC-09; SPEC-F02 §10: AC-01 and AC-09 at the integration level).
//
// Run: TEST_DATABASE_URL=postgres://.../gojudge_test go test -race -tags=integration ./internal/adapters/driven/postgres/...
package postgres_test

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/ITA-Internship/GoJudge/internal/application/catalogue"
	"github.com/ITA-Internship/GoJudge/internal/domain/problem"
	"github.com/ITA-Internship/GoJudge/internal/domain/problem/problemtest"
)

// The PostgreSQL adapter passes the same problem.Repository contract as the
// in-memory FakeRepository: persistence, published only, FR-08 order,
// keyset start after the cursor, limit, empty results.
func TestProblemRepository_Contract(t *testing.T) {
	problemtest.RunRepositoryContract(t, func(t *testing.T) problem.Repository {
		repo, _ := setupMigratedProblemsRepo(t)
		return repo
	})
}

// FR-13, SPEC-F02 AC-06: unreachable storage is ErrUnavailable (503), and no
// data is returned with the error.
func TestProblemRepository_UnavailableWhenPoolClosed(t *testing.T) {
	repo, pool := setupMigratedProblemsRepo(t)
	pool.Close()
	ctx := t.Context()

	got, err := repo.ListPublished(ctx, nil, 10)
	if !errors.Is(err, problem.ErrUnavailable) {
		t.Fatalf("ListPublished: err = %v, want ErrUnavailable", err)
	}
	if got != nil {
		t.Fatalf("ListPublished returned data on failure: %+v", got)
	}

	after := &problem.Cursor{Difficulty: 800, Title: "Alpha"}
	if _, err := repo.ListPublished(ctx, after, 10); !errors.Is(err, problem.ErrUnavailable) {
		t.Fatalf("ListPublished after cursor: err = %v, want ErrUnavailable", err)
	}

	stored, err := repo.Create(ctx, problem.NewProblem{Title: "T", Difficulty: 800, Status: problem.StatusDraft})
	if !errors.Is(err, problem.ErrUnavailable) {
		t.Fatalf("Create: err = %v, want ErrUnavailable", err)
	}
	if stored != (problem.Problem{}) {
		t.Fatalf("Create returned data on failure: %+v", stored)
	}
}

// The caller went away: context.Canceled stays detectable and is not
// reported as unavailable storage.
func TestProblemRepository_CanceledContext(t *testing.T) {
	repo, _ := setupMigratedProblemsRepo(t)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	_, err := repo.ListPublished(ctx, nil, 10)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v, want context.Canceled", err)
	}
	if errors.Is(err, problem.ErrUnavailable) {
		t.Fatalf("err = %v, must not be ErrUnavailable", err)
	}
}

// An exceeded deadline is ErrUnavailable (FR-13).
func TestProblemRepository_DeadlineExceeded(t *testing.T) {
	repo, _ := setupMigratedProblemsRepo(t)
	ctx, cancel := context.WithTimeout(t.Context(), time.Nanosecond)
	defer cancel()
	<-ctx.Done()

	_, err := repo.ListPublished(ctx, nil, 10)
	if !errors.Is(err, problem.ErrUnavailable) {
		t.Fatalf("err = %v, want ErrUnavailable", err)
	}
}

// A row rejected by a CHECK constraint of the schema is an invalid problem,
// not unavailable storage, and nothing is stored.
func TestProblemRepository_CheckViolationIsInvalidProblem(t *testing.T) {
	repo, _ := setupMigratedProblemsRepo(t)

	_, err := repo.Create(t.Context(), problem.NewProblem{Title: "Too Easy", Difficulty: 1, Status: problem.StatusPublished})
	if !errors.Is(err, problem.ErrInvalidProblem) {
		t.Fatalf("err = %v, want ErrInvalidProblem", err)
	}
	if errors.Is(err, problem.ErrUnavailable) {
		t.Fatalf("err = %v, must not be ErrUnavailable", err)
	}

	got, err := repo.ListPublished(t.Context(), nil, 10)
	if err != nil {
		t.Fatalf("ListPublished: %v", err)
	}
	if len(got) != 0 {
		t.Fatalf("rejected problem was stored: %+v", got)
	}
}

// SPEC-F02 AC-09 through the application service on real PostgreSQL:
// 25 published problems and some drafts, pages of 10, 10 and 5, every
// problem once, in the FR-08 order.
func TestCatalogueService_PagesOnPostgres(t *testing.T) {
	repo, _ := setupMigratedProblemsRepo(t)
	svc := catalogue.NewService(repo)
	ctx := t.Context()

	for i := 1; i <= 25; i++ {
		in := problem.NewProblem{Title: fmt.Sprintf("P%02d", i), Difficulty: 800 + int32(i%3)*100, Status: problem.StatusPublished}
		if _, err := svc.Create(ctx, in); err != nil {
			t.Fatalf("Create %q: %v", in.Title, err)
		}
		if i%5 == 0 {
			if _, err := svc.Create(ctx, problem.NewProblem{Title: fmt.Sprintf("D%02d", i), Difficulty: 800, Status: problem.StatusDraft}); err != nil {
				t.Fatalf("Create draft: %v", err)
			}
		}
	}

	var sizes []int
	var all []problem.Summary
	req := catalogue.PageRequest{Limit: 10}
	for range 10 {
		page, err := svc.ListPublished(ctx, req)
		if err != nil {
			t.Fatalf("ListPublished: %v", err)
		}
		sizes = append(sizes, len(page.Problems))
		all = append(all, page.Problems...)
		if page.Next == nil {
			break
		}
		req.After = page.Next
	}
	if !slices.Equal(sizes, []int{10, 10, 5}) {
		t.Fatalf("page sizes = %v, want [10 10 5]", sizes)
	}

	whole, err := svc.ListPublished(ctx, catalogue.PageRequest{Limit: catalogue.MaxPageSize})
	if err != nil {
		t.Fatalf("ListPublished: %v", err)
	}
	if !slices.Equal(all, whole.Problems) {
		t.Fatal("paged list differs from the single-page list")
	}
	for i := 1; i < len(all); i++ {
		prev, cur := all[i-1], all[i]
		if cur.Difficulty < prev.Difficulty || (cur.Difficulty == prev.Difficulty && cur.Title <= prev.Title) {
			t.Fatalf("not in FR-08 order at %d: %+v then %+v", i, prev, cur)
		}
	}
}
