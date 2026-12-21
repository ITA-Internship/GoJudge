package ports

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type SubmissionDispatchEvent struct {
	SubmissionID uuid.UUID
	ProblemID    uuid.UUID
	UserID       uuid.UUID
	SubmittedAt  time.Time
}

type SubmittedPublisher interface {
	Publish(ctx context.Context, msg SubmissionDispatchEvent) error
	Close() error
}
