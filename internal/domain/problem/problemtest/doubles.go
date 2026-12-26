// Package problemtest provides test doubles for the problem.Repository port
// and a contract suite that every implementation must pass. It is a normal
// (non _test) package so that later work items, for example the F02-02
// catalogue endpoint, can reuse it. Production code must not import it.
package problemtest

import (
	"bytes"
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"

	"github.com/ITA-Internship/GoJudge/internal/domain/problem"
	"github.com/google/uuid"
)

// ErrStoreDown is a generic repository failure used by the doubles.
var ErrStoreDown = errors.New("problemtest: repository failed")

var (
	_ problem.Repository = (*FakeRepository)(nil)
	_ problem.Repository = (*StubRepository)(nil)
	_ problem.Repository = BlockingRepository{}
)

// compareOrder orders as SPEC-F02 FR-08 does: difficulty, then title, then
// ID, ascending. Titles are compared byte by byte and IDs as 16 bytes, the
// way PostgreSQL compares uuid. Fixtures shared with PostgreSQL use titles
// whose order is the same in every collation (see RunRepositoryContract).
func compareOrder(a, b problem.Cursor) int {
	return cmp.Or(
		cmp.Compare(a.Difficulty, b.Difficulty),
		cmp.Compare(a.Title, b.Title),
		bytes.Compare(a.ID[:], b.ID[:]),
	)
}

// FakeRepository is an in-memory problem.Repository that follows the port
// contract: published only, FR-08 order, keyset start after the cursor,
// limit, and the FR-11 title search. It is safe for concurrent use. Use NewFakeRepository.
type FakeRepository struct {
	mu       sync.Mutex
	problems []problem.Problem
}

// NewFakeRepository returns an empty FakeRepository.
func NewFakeRepository() *FakeRepository { return &FakeRepository{} }

// Create stores p with a random UUID, like gen_random_uuid() in PostgreSQL.
func (r *FakeRepository) Create(ctx context.Context, p problem.NewProblem) (problem.Problem, error) {
	if err := ctx.Err(); err != nil {
		return problem.Problem{}, err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	stored := problem.Problem{
		ID:         uuid.New(),
		Title:      p.Title,
		Difficulty: p.Difficulty,
		Status:     p.Status,
	}
	r.problems = append(r.problems, stored)
	return stored, nil
}

// ListPublished implements the port contract in memory.
func (r *FakeRepository) ListPublished(ctx context.Context, after *problem.Cursor, limit int32) ([]problem.Summary, error) {
	return r.list(ctx, problem.TitleSearch{}, after, limit)
}

// SearchPublished implements the port contract in memory, with the FR-11
// rule of problem.TitleSearch.Matches.
func (r *FakeRepository) SearchPublished(ctx context.Context, search problem.TitleSearch, after *problem.Cursor, limit int32) ([]problem.Summary, error) {
	if search.IsZero() {
		return nil, errors.New("problemtest: SearchPublished called with an empty title search")
	}
	return r.list(ctx, search, after, limit)
}

// list is ListPublished with a title filter; the zero search matches all.
func (r *FakeRepository) list(ctx context.Context, search problem.TitleSearch, after *problem.Cursor, limit int32) ([]problem.Summary, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	r.mu.Lock()
	defer r.mu.Unlock()

	out := make([]problem.Summary, 0)
	for _, p := range r.problems {
		if p.Status != problem.StatusPublished || !search.Matches(p.Title) {
			continue
		}
		s := problem.Summary{ID: p.ID, Title: p.Title, Difficulty: p.Difficulty}
		if after != nil && compareOrder(problem.CursorOf(s), *after) <= 0 {
			continue
		}
		out = append(out, s)
	}
	slices.SortFunc(out, func(a, b problem.Summary) int {
		return compareOrder(problem.CursorOf(a), problem.CursorOf(b))
	})
	if limit >= 0 && len(out) > int(limit) {
		out = out[:limit]
	}
	return out, nil
}

// StubRepository is a problem.Repository whose answers are set by the test.
// A nil function returns ErrStoreDown.
type StubRepository struct {
	CreateFn func(ctx context.Context, p problem.NewProblem) (problem.Problem, error)
	ListFn   func(ctx context.Context, after *problem.Cursor, limit int32) ([]problem.Summary, error)
	SearchFn func(ctx context.Context, search problem.TitleSearch, after *problem.Cursor, limit int32) ([]problem.Summary, error)

	mu          sync.Mutex
	createCalls int
	listCalls   int
	searchCalls int
}

// Create calls CreateFn.
func (r *StubRepository) Create(ctx context.Context, p problem.NewProblem) (problem.Problem, error) {
	r.mu.Lock()
	r.createCalls++
	r.mu.Unlock()
	if r.CreateFn == nil {
		return problem.Problem{}, ErrStoreDown
	}
	return r.CreateFn(ctx, p)
}

// ListPublished calls ListFn.
func (r *StubRepository) ListPublished(ctx context.Context, after *problem.Cursor, limit int32) ([]problem.Summary, error) {
	r.mu.Lock()
	r.listCalls++
	r.mu.Unlock()
	if r.ListFn == nil {
		return nil, ErrStoreDown
	}
	return r.ListFn(ctx, after, limit)
}

// SearchPublished calls SearchFn.
func (r *StubRepository) SearchPublished(ctx context.Context, search problem.TitleSearch, after *problem.Cursor, limit int32) ([]problem.Summary, error) {
	r.mu.Lock()
	r.searchCalls++
	r.mu.Unlock()
	if r.SearchFn == nil {
		return nil, ErrStoreDown
	}
	return r.SearchFn(ctx, search, after, limit)
}

// CreateCalls returns how many times Create was called.
func (r *StubRepository) CreateCalls() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.createCalls
}

// ListCalls returns how many times ListPublished was called.
func (r *StubRepository) ListCalls() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.listCalls
}

// SearchCalls returns how many times SearchPublished was called.
func (r *StubRepository) SearchCalls() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.searchCalls
}

// BlockingRepository never answers: every call waits until its context is
// done and returns the context error. It simulates a storage call that
// exceeds the deadline (FR-13, SPEC-F02 AC-06).
type BlockingRepository struct{}

// Create blocks until ctx is done.
func (BlockingRepository) Create(ctx context.Context, _ problem.NewProblem) (problem.Problem, error) {
	<-ctx.Done()
	return problem.Problem{}, ctx.Err()
}

// ListPublished blocks until ctx is done.
func (BlockingRepository) ListPublished(ctx context.Context, _ *problem.Cursor, _ int32) ([]problem.Summary, error) {
	<-ctx.Done()
	return nil, ctx.Err()
}

// SearchPublished blocks until ctx is done.
func (BlockingRepository) SearchPublished(ctx context.Context, _ problem.TitleSearch, _ *problem.Cursor, _ int32) ([]problem.Summary, error) {
	<-ctx.Done()
	return nil, ctx.Err()
}

// Summaries returns n published summaries in the FR-08 order: one
// difficulty, titles "P001", "P002", ... and random IDs. Useful as
// StubRepository answers.
func Summaries(n int) []problem.Summary {
	out := make([]problem.Summary, n)
	for i := range out {
		out[i] = problem.Summary{
			ID:         uuid.New(),
			Title:      fmt.Sprintf("P%03d", i+1),
			Difficulty: 800,
		}
	}
	return out
}
