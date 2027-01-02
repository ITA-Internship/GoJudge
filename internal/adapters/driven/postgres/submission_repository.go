package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ITA-Internship/GoJudge/internal/adapters/driven/postgres/sqlcgen"
	"github.com/ITA-Internship/GoJudge/internal/domain/submission"
)

var _ submission.Repository = (*SubmissionRepository)(nil)

// oneActiveSubmissionIndex allows one QUEUED or RUNNING submission per user
// and problem (CON-05 6.2).
const oneActiveSubmissionIndex = "submissions_one_active_per_user_problem"

// createSubmissionTimeout is the deadline of one Create call. An earlier
// deadline of the caller still wins.
const createSubmissionTimeout = 2 * time.Second

// SubmissionRepository implements submission.Repository on the submissions
// table (F06-01).
type SubmissionRepository struct {
	pool *pgxpool.Pool
}

// NewSubmissionRepository returns a SubmissionRepository that uses pool.
func NewSubmissionRepository(pool *pgxpool.Pool) *SubmissionRepository {
	return &SubmissionRepository{pool: pool}
}

// Create implements submission.Repository. It joins the transaction of
// TxManager when ctx carries one, so the dispatch mechanism of DEC-12 can
// later write in the same transaction.
func (r *SubmissionRepository) Create(ctx context.Context, n submission.NewSubmission) (submission.Submission, error) {
	ctx, cancel := context.WithTimeout(ctx, createSubmissionTimeout)
	defer cancel()

	row, err := querier(ctx, r.pool).CreateSubmission(ctx, sqlcgen.CreateSubmissionParams{
		UserID:     n.UserID,
		ProblemID:  n.ProblemID,
		SourceCode: n.SourceCode,
	})
	if err != nil {
		return submission.Submission{}, fmt.Errorf("postgres: create submission: %w", mapSubmissionError(err))
	}

	return submission.Submission{
		ID:        row.ID,
		ProblemID: row.ProblemID,
		State:     submission.State(row.State),
		Verdict:   (*submission.Verdict)(row.Verdict),
		CreatedAt: row.CreatedAt,
		UpdatedAt: row.UpdatedAt,
	}, nil
}

// mapSubmissionError marks known failures with the submission domain errors.
// Other errors, context.Canceled included, are returned unchanged.
func mapSubmissionError(err error) error {
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return submission.ErrProblemNotFound
	case isUniqueViolation(err, oneActiveSubmissionIndex):
		return submission.ErrAlreadyActive
	case isUnavailable(err):
		return fmt.Errorf("%w: %w", submission.ErrUnavailable, err)
	default:
		return err
	}
}
