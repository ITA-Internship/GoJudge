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
	//
	// TODO(F02-02): the title-search condition (FR-11) is added here.
	ListPublished(ctx context.Context, after *Cursor, limit int32) ([]Summary, error)
}
