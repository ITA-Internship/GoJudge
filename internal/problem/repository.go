package problem

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// Page size limits of SPEC-F02 FR-09. The API (F02-02) turns an unset or
// zero page_size into DefaultPageSize, lowers larger values to MaxPageSize
// and rejects negative ones; the repository only accepts 1..MaxPageSize.
const (
	DefaultPageSize = 20
	MaxPageSize     = 100
)

// QueryTimeout is the deadline of one repository call (FR-13, NFR-05). The
// API sets it on the request context (SPEC-F02 §6); the repository applies
// it as well, so the bound holds for every caller. An earlier deadline of
// the caller's context still wins.
const QueryTimeout = 2 * time.Second

var (
	// ErrUnavailable means the problem storage could not answer: it is
	// unreachable, or the QueryTimeout deadline was exceeded. F02-02 maps it
	// to 503 service_unavailable; any other error maps to 500 (FR-13).
	ErrUnavailable = errors.New("problem storage unavailable")

	// ErrInvalidPageRequest means the PageRequest is outside the repository
	// limits. It is a caller bug: F02-02 validates page_size first (FR-10).
	ErrInvalidPageRequest = errors.New("invalid page request")
)

// Store is the data-access capability the problem repository needs. Pair D
// provides the PostgreSQL implementation (INF-05) on the CON-05 §5.8 table.
//
// Store implementations must:
//   - return a non-nil error and no data when the operation failed;
//   - wrap connection and availability failures so that
//     errors.Is(err, ErrUnavailable) is true, for example
//     fmt.Errorf("%w: %w", problem.ErrUnavailable, err);
//   - keep context.Canceled and context.DeadlineExceeded detectable with
//     errors.Is.
type Store interface {
	// InsertProblem stores p and returns the stored problem with its ID.
	InsertProblem(ctx context.Context, p NewProblem) (Problem, error)

	// ListPublishedProblems returns at most limit published problems in the
	// FR-08 order (difficulty, title, ID ascending), starting strictly after
	// the cursor, or from the start when after is nil. Drafts are never
	// returned (FR-01, FR-02). No rows is not an error.
	//
	// SQL sketch: SPEC-F02 §6, "Repository query", served by index IDX-01.
	// The comparison (difficulty, title, id) > (cursor) must use the same
	// collation as ORDER BY, so that no row is skipped or repeated.
	//
	// TODO(F02-02): the title-search condition (FR-11) is added here with
	// F02-02, as an extra parameter.
	ListPublishedProblems(ctx context.Context, after *Cursor, limit int) ([]Summary, error)
}

// PageRequest selects one catalogue page.
type PageRequest struct {
	// After is the cursor from the previous Page.Next, or nil for the first
	// page.
	After *Cursor
	// Limit is the page size, 1..MaxPageSize.
	Limit int
}

// Page is one catalogue page.
type Page struct {
	// Problems holds at most Limit entries in the FR-08 order. It is never
	// nil on success, so an empty catalogue is encoded as [] (FR-12).
	Problems []Summary
	// Next is the cursor for the next page, or nil on the last page. F02-02
	// turns nil into an empty next_page_token (FR-09).
	Next *Cursor
}

// Repository implements F02-01 on top of a Store.
type Repository struct {
	store   Store
	timeout time.Duration
}

// NewRepository returns a Repository that uses store. It panics on a nil
// store, because that is a wiring bug, not a runtime condition.
func NewRepository(store Store) *Repository {
	if store == nil {
		panic("problem: NewRepository: nil Store")
	}
	return &Repository{store: store, timeout: QueryTimeout}
}

// Create validates p and persists it (S3-08 AC-01).
//
// A validation failure wraps ErrInvalidProblem and the Store is not called.
// A Store failure is returned wrapped together with a zero Problem, so a
// failed write never looks like a success.
func (r *Repository) Create(ctx context.Context, p NewProblem) (Problem, error) {
	if err := p.validate(); err != nil {
		return Problem{}, fmt.Errorf("problem: create: %w", err)
	}

	ctx, cancel := context.WithTimeout(ctx, r.timeout)
	defer cancel()

	stored, err := r.store.InsertProblem(ctx, p)
	if err != nil {
		return Problem{}, fmt.Errorf("problem: create: %w", classify(err))
	}
	return stored, nil
}

// ListPublished returns one page of published problems in the FR-08 order
// (FR-01, FR-02, FR-08, FR-09).
//
// It reads one row more than req.Limit to know whether another page exists
// (SPEC-F02 §6). Next is set only when that extra row exists, so the last
// page always has Next == nil, also when it is exactly full.
//
// Empty result: a non-nil empty slice and Next == nil, no error (FR-12).
//
// Failure: a zero Page and an error, never an empty or partial list
// (FR-13). errors.Is(err, ErrUnavailable) is true when the storage is
// unreachable or the deadline was exceeded (503); otherwise the error is
// unexpected (500). context.Canceled (the caller went away) is returned as
// is, not as ErrUnavailable.
func (r *Repository) ListPublished(ctx context.Context, req PageRequest) (Page, error) {
	if req.Limit < 1 || req.Limit > MaxPageSize {
		return Page{}, fmt.Errorf("problem: list published: %w: limit %d is outside 1..%d",
			ErrInvalidPageRequest, req.Limit, MaxPageSize)
	}

	ctx, cancel := context.WithTimeout(ctx, r.timeout)
	defer cancel()

	rows, err := r.store.ListPublishedProblems(ctx, req.After, req.Limit+1)
	if err != nil {
		return Page{}, fmt.Errorf("problem: list published: %w", classify(err))
	}

	page := Page{Problems: make([]Summary, 0, min(len(rows), req.Limit))}
	if len(rows) > req.Limit {
		rows = rows[:req.Limit]
		next := CursorOf(rows[len(rows)-1])
		page.Next = &next
	}
	page.Problems = append(page.Problems, rows...)
	return page, nil
}

// classify marks an exceeded deadline as ErrUnavailable (FR-13). Errors the
// Store already marked keep their mark; other errors are left unchanged.
func classify(err error) error {
	if errors.Is(err, context.DeadlineExceeded) && !errors.Is(err, ErrUnavailable) {
		return fmt.Errorf("%w: %w", ErrUnavailable, err)
	}
	return err
}
