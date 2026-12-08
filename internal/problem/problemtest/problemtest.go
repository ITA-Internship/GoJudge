// Package problemtest provides test doubles and a shared behaviour suite
// for package problem. It is a normal (non _test) package so that later
// work items, for example the F02-02 catalogue endpoint, can reuse the
// doubles in their own tests. Production code must not import it.
package problemtest

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"

	"github.com/ITA-Internship/GoJudge/internal/problem"
)

// ErrStoreDown is a generic store failure used by the doubles.
var ErrStoreDown = errors.New("problemtest: store failed")

// compareOrder orders summaries as SPEC-F02 FR-08 does: difficulty, then
// title, then ID, ascending. It compares titles byte by byte, so fixtures
// shared with PostgreSQL use titles whose order is the same in every
// collation (see RunStoreSuite).
func compareOrder(a problem.Summary, b problem.Cursor) int {
	return cmp.Or(
		cmp.Compare(a.Difficulty, b.Difficulty),
		cmp.Compare(a.Title, b.Title),
		cmp.Compare(a.ID, b.ID),
	)
}

// FakeStore is an in-memory problem.Store that follows the Store contract:
// published only, FR-08 order, keyset start after the cursor, limit. It is
// safe for concurrent use. The zero value is not usable; use NewFakeStore.
type FakeStore struct {
	mu       sync.Mutex
	problems []problem.Problem
	nextID   int
}

// NewFakeStore returns an empty FakeStore.
func NewFakeStore() *FakeStore { return &FakeStore{} }

// InsertProblem stores p with a generated ID. IDs grow in creation order
// and compare as strings in the same order.
func (s *FakeStore) InsertProblem(ctx context.Context, p problem.NewProblem) (problem.Problem, error) {
	if err := ctx.Err(); err != nil {
		return problem.Problem{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.nextID++
	stored := problem.Problem{
		ID:         fmt.Sprintf("fake-%06d", s.nextID),
		Title:      p.Title,
		Difficulty: p.Difficulty,
		Status:     p.Status,
	}
	s.problems = append(s.problems, stored)
	return stored, nil
}

// ListPublishedProblems implements the Store contract in memory.
func (s *FakeStore) ListPublishedProblems(ctx context.Context, after *problem.Cursor, limit int) ([]problem.Summary, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	var out []problem.Summary
	for _, p := range s.problems {
		if p.Status != problem.StatusPublished {
			continue
		}
		sum := problem.Summary{ID: p.ID, Title: p.Title, Difficulty: p.Difficulty}
		if after != nil && compareOrder(sum, *after) <= 0 {
			continue
		}
		out = append(out, sum)
	}
	slices.SortFunc(out, func(a, b problem.Summary) int { return compareOrder(a, problem.CursorOf(b)) })
	if len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

// StubStore is a problem.Store whose answers are set by the test. A nil
// function returns ErrStoreDown.
type StubStore struct {
	InsertFn func(ctx context.Context, p problem.NewProblem) (problem.Problem, error)
	ListFn   func(ctx context.Context, after *problem.Cursor, limit int) ([]problem.Summary, error)

	mu          sync.Mutex
	insertCalls int
	listCalls   int
}

// InsertProblem calls InsertFn.
func (s *StubStore) InsertProblem(ctx context.Context, p problem.NewProblem) (problem.Problem, error) {
	s.mu.Lock()
	s.insertCalls++
	s.mu.Unlock()
	if s.InsertFn == nil {
		return problem.Problem{}, ErrStoreDown
	}
	return s.InsertFn(ctx, p)
}

// ListPublishedProblems calls ListFn.
func (s *StubStore) ListPublishedProblems(ctx context.Context, after *problem.Cursor, limit int) ([]problem.Summary, error) {
	s.mu.Lock()
	s.listCalls++
	s.mu.Unlock()
	if s.ListFn == nil {
		return nil, ErrStoreDown
	}
	return s.ListFn(ctx, after, limit)
}

// InsertCalls returns how many times InsertProblem was called.
func (s *StubStore) InsertCalls() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.insertCalls
}

// ListCalls returns how many times ListPublishedProblems was called.
func (s *StubStore) ListCalls() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.listCalls
}

// BlockingStore is a problem.Store that never answers: every call waits
// until its context is done and returns the context error. It simulates a
// storage call that exceeds the deadline (FR-13, SPEC-F02 AC-06).
type BlockingStore struct{}

// InsertProblem blocks until ctx is done.
func (BlockingStore) InsertProblem(ctx context.Context, _ problem.NewProblem) (problem.Problem, error) {
	<-ctx.Done()
	return problem.Problem{}, ctx.Err()
}

// ListPublishedProblems blocks until ctx is done.
func (BlockingStore) ListPublishedProblems(ctx context.Context, _ *problem.Cursor, _ int) ([]problem.Summary, error) {
	<-ctx.Done()
	return nil, ctx.Err()
}

// Summaries returns n summaries with IDs "s-001", "s-002", ... in the FR-08
// order. Useful as StubStore answers.
func Summaries(n int) []problem.Summary {
	out := make([]problem.Summary, n)
	for i := range out {
		out[i] = problem.Summary{
			ID:         fmt.Sprintf("s-%03d", i+1),
			Title:      fmt.Sprintf("P%03d", i+1),
			Difficulty: 800,
		}
	}
	return out
}
