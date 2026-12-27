package postgres

import (
	"context"
	"fmt"

	"github.com/ITA-Internship/GoJudge/internal/adapters/driven/postgres/sqlcgen"
	"github.com/ITA-Internship/GoJudge/internal/domain/problem"
	"github.com/jackc/pgx/v5/pgxpool"
)

var _ problem.Repository = (*ProblemRepository)(nil)

// ProblemRepository implements problem.Repository on the problems table
// (F02-01, SPEC-F02 §6).
type ProblemRepository struct {
	pool *pgxpool.Pool
}

func NewProblemRepository(pool *pgxpool.Pool) *ProblemRepository {
	return &ProblemRepository{
		pool: pool,
	}
}

func (r *ProblemRepository) Create(ctx context.Context, p problem.NewProblem) (problem.Problem, error) {
	q := querier(ctx, r.pool)

	row, err := q.InsertProblem(ctx, sqlcgen.InsertProblemParams{
		Title:      p.Title,
		Difficulty: p.Difficulty,
		Status:     string(p.Status),
	})
	if err != nil {
		return problem.Problem{}, fmt.Errorf("postgres: insert problem: %w", mapProblemError(err))
	}

	return problem.Problem{
		ID:         row.ID,
		Title:      row.Title,
		Difficulty: row.Difficulty,
		Status:     problem.Status(row.Status),
	}, nil
}

func (r *ProblemRepository) ListPublished(ctx context.Context, after *problem.Cursor, limit int32) ([]problem.Summary, error) {
	q := querier(ctx, r.pool)

	if after == nil {
		rows, err := q.ListPublishedProblems(ctx, limit)
		if err != nil {
			return nil, fmt.Errorf("postgres: list published problems: %w", mapProblemError(err))
		}
		return toSummaries(rows, func(r sqlcgen.ListPublishedProblemsRow) problem.Summary {
			return problem.Summary{ID: r.ID, Title: r.Title, Difficulty: r.Difficulty}
		}), nil
	}

	rows, err := q.ListPublishedProblemsAfter(ctx, sqlcgen.ListPublishedProblemsAfterParams{
		AfterDifficulty: after.Difficulty,
		AfterTitle:      after.Title,
		AfterID:         after.ID,
		RowLimit:        limit,
	})
	if err != nil {
		return nil, fmt.Errorf("postgres: list published problems after cursor: %w", mapProblemError(err))
	}
	return toSummaries(rows, func(r sqlcgen.ListPublishedProblemsAfterRow) problem.Summary {
		return problem.Summary{ID: r.ID, Title: r.Title, Difficulty: r.Difficulty}
	}), nil
}

// toSummaries maps sqlc rows to domain summaries. The result is never nil,
// so an empty catalogue is an empty slice (FR-12).
func toSummaries[R any](rows []R, toSummary func(R) problem.Summary) []problem.Summary {
	out := make([]problem.Summary, 0, len(rows))
	for _, row := range rows {
		out = append(out, toSummary(row))
	}
	return out
}

// mapProblemError marks storage failures with the problem domain errors
// (problem.Repository contract, SPEC-F02 FR-13):
//   - unavailable storage → problem.ErrUnavailable;
//   - a CHECK constraint violation → problem.ErrInvalidProblem;
//   - anything else, context.Canceled included, is returned unchanged.
func mapProblemError(err error) error {
	switch {
	case isUnavailable(err):
		return fmt.Errorf("%w: %w", problem.ErrUnavailable, err)
	case isCheckViolation(err):
		return fmt.Errorf("%w: %w", problem.ErrInvalidProblem, err)
	default:
		return err
	}
}
