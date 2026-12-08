//go:build integration

// PostgreSQL integration tests for F02-01 (S3-08 AC-09; SPEC-F02 §10:
// AC-01 and AC-09 at the integration level).
//
// Run: go test -race -tags=integration ./internal/problem/...
// Normal CI (`go test ./...`) does not build this file.
//
// BLOCKED(INF-05): the scenarios are complete. They need two hooks that
// only exist once Pair D delivers the INF-05 data-access layer and the
// problems table of CON-05 §5.8. Until then every test is skipped. To
// finish the work:
//
//  1. newPostgresStore: open a pgx pool to the integration-test database
//     (connection string from an environment variable, never hard-coded),
//     apply the migrations with the ADR-003 tool, empty the problems table,
//     and return the INF-05 adapter that implements problem.Store.
//  2. newUnreachableStore: the same adapter over a database that cannot be
//     reached, for example a pool that is already closed. The adapter must
//     report it as problem.ErrUnavailable (Store contract).
//  3. Add a CI job that starts PostgreSQL and runs `-tags=integration`.
//     Agree it with the owner of .github/workflows/ci.yml.
package problem_test

import (
	"context"
	"errors"
	"testing"

	"github.com/ITA-Internship/GoJudge/internal/problem"
	"github.com/ITA-Internship/GoJudge/internal/problem/problemtest"
)

const blockedReason = "BLOCKED(INF-05): PostgreSQL problem Store (INF-05) and the CON-05 §5.8 problems table are not available yet"

// newPostgresStore returns the INF-05 PostgreSQL Store over an empty,
// migrated problems table.
func newPostgresStore(t *testing.T) problem.Store {
	t.Helper()
	// BLOCKED(INF-05): replace with the real adapter, for example:
	//   pool := openTestPool(t)          // pgxpool from env; t.Cleanup(pool.Close)
	//   applyMigrations(t, pool)         // ADR-003 tool
	//   truncateProblems(t, pool)        // empty table for this test
	//   return problemstore.New(pool)    // INF-05 adapter implementing problem.Store
	t.Skip(blockedReason)
	return nil
}

// newUnreachableStore returns the PostgreSQL Store over a database that
// cannot be reached.
func newUnreachableStore(t *testing.T) problem.Store {
	t.Helper()
	// BLOCKED(INF-05): for example the adapter over a pool closed with
	// pool.Close() before the call.
	t.Skip(blockedReason)
	return nil
}

// Same SPEC-F02 scenarios as the unit tests, on real PostgreSQL: published
// only (AC-01), FR-08 order, pages (AC-09), empty catalogue (AC-05).
func TestIntegration_Repository(t *testing.T) {
	problemtest.RunStoreSuite(t, newPostgresStore)
}

// FR-13, SPEC-F02 AC-06: storage unavailable is ErrUnavailable (503) with no
// list.
func TestIntegration_StorageUnavailable(t *testing.T) {
	repo := problem.NewRepository(newUnreachableStore(t))

	page, err := repo.ListPublished(context.Background(), problem.PageRequest{Limit: problem.DefaultPageSize})
	if !errors.Is(err, problem.ErrUnavailable) {
		t.Fatalf("ListPublished: err = %v, want ErrUnavailable", err)
	}
	if page.Problems != nil || page.Next != nil {
		t.Fatalf("ListPublished returned data on failure: %+v", page)
	}

	stored, err := repo.Create(context.Background(), problem.NewProblem{Title: "T", Status: problem.StatusDraft})
	if !errors.Is(err, problem.ErrUnavailable) {
		t.Fatalf("Create: err = %v, want ErrUnavailable", err)
	}
	if stored != (problem.Problem{}) {
		t.Fatalf("Create returned data on failure: %+v", stored)
	}
}

// The adapter keeps context.Canceled detectable (Store contract).
func TestIntegration_Canceled(t *testing.T) {
	repo := problem.NewRepository(newPostgresStore(t))
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := repo.ListPublished(ctx, problem.PageRequest{Limit: problem.DefaultPageSize})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v, want context.Canceled", err)
	}
}
