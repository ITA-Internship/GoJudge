package submission

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type OutboxRepository interface {
	Enqueue(ctx context.Context, event SubmissionDispatchEvent) error
	ClaimPending(ctx context.Context, now time.Time, batchSize int32) ([]OutboxEvent, error)

	MarkPublished(ctx context.Context, id uuid.UUID, publishedAt time.Time) error
	MarkRetry(ctx context.Context, id uuid.UUID, nextRetryAt time.Time, lastErr string) error
	MarkFailed(ctx context.Context, id uuid.UUID, lastErr string) error
}
