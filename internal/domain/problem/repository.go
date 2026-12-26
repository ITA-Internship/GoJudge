package problem

import "context"

// Repository is the driven port for problem storage (F02-01). The
// PostgreSQL adapter is internal/adapters/driven/postgres.ProblemRepository.
//
// Implementations must:
//   - return a non-nil error and no data when an operation failed;
//   - wrap connection and availability failures so that
//     errors.Is(err, ErrUnavailable) is true;
//   - wrap a rejected input so that errors.Is(err, ErrInvalidProblem) is true;
//   - keep context.Canceled and context.DeadlineExceeded detectable with
//     errors.Is.
type Repository interface {
	// Create stores p and returns the stored problem with its generated ID.
	Create(ctx context.Context, p NewProblem) (Problem, error)

	// ListPublished returns at most limit published problems in the FR-08
	// order (difficulty, title, ID ascending), starting strictly after the
	// cursor, or from the start when after is nil. Drafts are never returned
	// (FR-01, FR-02). No rows is a non-nil empty slice, not an error (FR-12).
	ListPublished(ctx context.Context, after *Cursor, limit int32) ([]Summary, error)

	// SearchPublished is ListPublished restricted to the problems whose
	// title matches search (FR-11, TitleSearch.Matches), in the same FR-08
	// order and with the same cursor and limit rules (F02-02). search must
	// not be the zero TitleSearch; callers use ListPublished for no search.
	SearchPublished(ctx context.Context, search TitleSearch, after *Cursor, limit int32) ([]Summary, error)
}
