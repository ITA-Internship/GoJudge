package postgres

import (
	"context"
	"fmt"

	"github.com/ITA-Internship/GoJudge/internal/domain/problem"
	"github.com/jackc/pgx/v5/pgxpool"
)

var _ problem.Repository = (*ProblemRepository)(nil)

type ProblemRepository struct {
	pool *pgxpool.Pool
}

func NewProblemRepository(pool *pgxpool.Pool) *ProblemRepository {
	return &ProblemRepository{
		pool: pool,
	}
}

func (r *ProblemRepository) ListPublished(ctx context.Context) ([]problem.Problem, error) {
	q := querier(ctx, r.pool)

	rows, err := q.ListPublishedProblems(ctx)
	if err != nil {
		return nil, fmt.Errorf("postgres: list published problems: %w", err)
	}

	problems := make([]problem.Problem, 0, len(rows))
	for _, row := range rows {
		problems = append(problems, problem.Problem{ID: row.ID, Title: row.Title, Difficulty: row.Difficulty})
	}

	return problems, nil
}
