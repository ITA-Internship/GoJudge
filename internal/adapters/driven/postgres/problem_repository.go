package postgres

import (
	"context"
	"fmt"

	"github.com/ITA-Internship/GoJudge/internal/adapters/driven/postgres/sqlcgen"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PublishedProblem struct {
	ID         uuid.UUID
	Title      string
	Difficulty int32
}

type ProblemRepository struct {
	q *sqlcgen.Queries
}

func NewProblemRepository(pool *pgxpool.Pool) *ProblemRepository {
	return &ProblemRepository{
		q: sqlcgen.New(pool),
	}
}

func (r *ProblemRepository) ListPublished(ctx context.Context) ([]PublishedProblem, error) {
	rows, err := r.q.ListPublishedProblems(ctx)
	if err != nil {
		return nil, fmt.Errorf("postgres: list published problems: %w", err)
	}

	problems := make([]PublishedProblem, 0, len(rows))
	for _, row := range rows {
		problems = append(problems, PublishedProblem{ID: row.ID, Title: row.Title, Difficulty: row.Difficulty})
	}

	return problems, nil
}
