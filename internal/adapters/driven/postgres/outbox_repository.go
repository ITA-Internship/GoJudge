package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/ITA-Internship/GoJudge/internal/adapters/driven/postgres/sqlcgen"
	"github.com/ITA-Internship/GoJudge/internal/domain/submission"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

var _ submission.OutboxRepository = (*OutboxRepository)(nil)

type OutboxRepository struct {
	pool *pgxpool.Pool
}

func NewOutboxRepository(p *pgxpool.Pool) *OutboxRepository {
	return &OutboxRepository{
		pool: p,
	}
}

func (r *OutboxRepository) Enqueue(ctx context.Context, event submission.SubmissionDispatchEvent) error {
	q := querier(ctx, r.pool)

	err := q.EnqueueOutboxEvent(ctx, sqlcgen.EnqueueOutboxEventParams{
		SubmissionID: event.SubmissionID,
		ProblemID:    event.ProblemID,
		UserID:       event.UserID,
		SubmittedAt:  event.SubmittedAt,
	})
	if err != nil {
		return fmt.Errorf("postgres: enqueue outbox event: %w", mapSubmissionError(err))
	}
	return nil
}

func (r *OutboxRepository) ClaimPending(ctx context.Context, now time.Time, batchSize int32) ([]submission.OutboxEvent, error) {
	q := querier(ctx, r.pool)

	rows, err := q.ClaimPendingOutboxEvents(ctx, sqlcgen.ClaimPendingOutboxEventsParams{
		Now:       now,
		BatchSize: batchSize,
	})
	if err != nil {
		return nil, fmt.Errorf("postgres: claim pending outbox event: %w", err)
	}

	events := make([]submission.OutboxEvent, len(rows))
	for i, row := range rows {
		events[i] = submission.OutboxEvent{
			ID: row.ID,
			Event: submission.SubmissionDispatchEvent{
				SubmissionID: row.SubmissionID,
				ProblemID:    row.ProblemID,
				UserID:       row.UserID,
				SubmittedAt:  row.SubmittedAt,
			},
			Attempts: int(row.Attempts),
		}
	}
	return events, nil
}

func (r *OutboxRepository) MarkPublished(ctx context.Context, id uuid.UUID, publishedAt time.Time) error {
	q := querier(ctx, r.pool)

	err := q.MarkOutboxPublished(ctx, sqlcgen.MarkOutboxPublishedParams{
		ID:          id,
		PublishedAt: &publishedAt,
	})
	if err != nil {
		return fmt.Errorf("postgres: mark outbox published: %w", err)
	}
	return nil
}

func (r *OutboxRepository) MarkRetry(ctx context.Context, id uuid.UUID, nextRetryAt time.Time, lastErr string) error {
	q := querier(ctx, r.pool)

	err := q.MarkOutboxRetry(ctx, sqlcgen.MarkOutboxRetryParams{
		ID:          id,
		NextRetryAt: nextRetryAt,
		LastError:   &lastErr,
	})
	if err != nil {
		return fmt.Errorf("postgres: mark outbox retry: %w", err)
	}
	return nil
}

func (r *OutboxRepository) MarkFailed(ctx context.Context, id uuid.UUID, lastErr string) error {
	q := querier(ctx, r.pool)

	err := q.MarkOutboxFailed(ctx, sqlcgen.MarkOutboxFailedParams{
		ID:        id,
		LastError: &lastErr,
	})
	if err != nil {
		return fmt.Errorf("postgres: mark outbox failed: %w", err)
	}
	return nil
}
