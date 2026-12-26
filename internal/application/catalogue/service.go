// Package catalogue is the application service of F02-01 (S3-08): problem
// persistence and the published-only catalogue query of SPEC-F02
// (specs/features/F02-problem-catalogue.md).
//
// It sits between the driving adapters (the F02-02 HTTP handler) and the
// problem.Repository driven port (the PostgreSQL adapter). It owns the
// feature rules: validation on create, page limits, one-row look-ahead for
// the next cursor (FR-09), the repository deadline and the error
// classification (FR-13).
//
// The title search (FR-11) arrives here already parsed as a
// problem.TitleSearch and is passed to the repository.
//
// Not in this package (SPEC-F02 §6): page_size normalisation, page-token
// encoding, parsing of the q parameter and the cache. They belong to the
// F02-02 HTTP adapter.
package catalogue

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/ITA-Internship/GoJudge/internal/domain/problem"
)

// Page size limits of SPEC-F02 FR-09. F02-02 turns an unset or zero
// page_size into DefaultPageSize, lowers larger values to MaxPageSize and
// rejects negative ones; the service accepts only 1..MaxPageSize.
const (
	DefaultPageSize = 20
	MaxPageSize     = 100
)

// QueryTimeout is the deadline of one repository call (FR-13, NFR-05). The
// API sets it on the request context (SPEC-F02 §6); the service applies it
// as well, so the bound holds for every caller. An earlier deadline of the
// caller's context still wins.
const QueryTimeout = 2 * time.Second

// ErrInvalidPageRequest means the PageRequest is outside the service limits.
// It is a caller bug: F02-02 validates page_size first (FR-10).
var ErrInvalidPageRequest = errors.New("invalid page request")

// PageRequest selects one catalogue page.
type PageRequest struct {
	// After is the cursor from the previous Page.Next, or nil for the first
	// page.
	After *problem.Cursor
	// Limit is the page size, 1..MaxPageSize.
	Limit int
	// Search is the title search (FR-11). The zero value lists every
	// published problem. A cursor is only meaningful with the same Search
	// it was issued for; F02-02 binds page tokens to Search.Key().
	Search problem.TitleSearch
}

// Page is one catalogue page.
type Page struct {
	// Problems holds at most Limit entries in the FR-08 order. It is never
	// nil on success, so an empty catalogue is encoded as [] (FR-12).
	Problems []problem.Summary
	// Next is the cursor for the next page, or nil on the last page. F02-02
	// turns nil into an empty next_page_token (FR-09).
	Next *problem.Cursor
}

// Service implements F02-01 on top of the problem.Repository port.
type Service struct {
	repo    problem.Repository
	timeout time.Duration
}

// NewService returns a Service that uses repo. It panics on a nil repo,
// because that is a wiring bug, not a runtime condition.
func NewService(repo problem.Repository) *Service {
	if repo == nil {
		panic("catalogue: NewService: nil problem.Repository")
	}
	return &Service{repo: repo, timeout: QueryTimeout}
}

// Create validates p and persists it (S3-08 AC-01).
//
// A validation failure wraps problem.ErrInvalidProblem, and the repository
// is not called. A repository failure is returned with a zero Problem, so a
// failed write never looks like a success.
func (s *Service) Create(ctx context.Context, p problem.NewProblem) (problem.Problem, error) {
	if err := p.Validate(); err != nil {
		return problem.Problem{}, fmt.Errorf("catalogue: create: %w", err)
	}

	ctx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()

	stored, err := s.repo.Create(ctx, p)
	if err != nil {
		return problem.Problem{}, fmt.Errorf("catalogue: create: %w", classify(err))
	}
	return stored, nil
}

// ListPublished returns one page of published problems in the FR-08 order
// (FR-01, FR-02, FR-08, FR-09), restricted to req.Search when it is set
// (FR-11).
//
// It reads one row more than req.Limit to know whether another page exists
// (SPEC-F02 §6). Next is set only when that extra row exists, so the last
// page always has Next == nil, also when it is exactly full.
//
// Empty result: a non-nil empty slice and Next == nil, no error (FR-12).
//
// Failure: a zero Page and an error, never an empty or partial list
// (FR-13). errors.Is(err, problem.ErrUnavailable) is true when the storage
// is unreachable or the deadline was exceeded (503); otherwise the error is
// unexpected (500). context.Canceled (the caller went away) is returned as
// is, not as ErrUnavailable.
func (s *Service) ListPublished(ctx context.Context, req PageRequest) (Page, error) {
	if req.Limit < 1 || req.Limit > MaxPageSize {
		return Page{}, fmt.Errorf("catalogue: list published: %w: limit %d is outside 1..%d",
			ErrInvalidPageRequest, req.Limit, MaxPageSize)
	}

	ctx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()

	// #nosec G115 -- req.Limit is checked to be within 1..MaxPageSize above.
	rows, err := s.list(ctx, req.Search, req.After, int32(req.Limit+1))
	if err != nil {
		return Page{}, fmt.Errorf("catalogue: list published: %w", classify(err))
	}

	page := Page{Problems: make([]problem.Summary, 0, min(len(rows), req.Limit))}
	if len(rows) > req.Limit {
		rows = rows[:req.Limit]
		next := problem.CursorOf(rows[len(rows)-1])
		page.Next = &next
	}
	page.Problems = append(page.Problems, rows...)
	return page, nil
}

// list calls the repository method for the search: SearchPublished for a
// title search, ListPublished for none (FR-11).
func (s *Service) list(ctx context.Context, search problem.TitleSearch, after *problem.Cursor, limit int32) ([]problem.Summary, error) {
	if search.IsZero() {
		return s.repo.ListPublished(ctx, after, limit)
	}
	return s.repo.SearchPublished(ctx, search, after, limit)
}

// classify marks an exceeded deadline as problem.ErrUnavailable (FR-13).
// Errors the repository already marked keep their mark; other errors are
// left unchanged.
func classify(err error) error {
	if errors.Is(err, context.DeadlineExceeded) && !errors.Is(err, problem.ErrUnavailable) {
		return fmt.Errorf("%w: %w", problem.ErrUnavailable, err)
	}
	return err
}
