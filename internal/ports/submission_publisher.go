package ports

import (
	"context"

	"github.com/ITA-Internship/GoJudge/internal/domain/submission"
)

type SubmissionEventPublisher interface {
	Publish(ctx context.Context, event submission.SubmissionDispatchEvent) error
	Close() error
}
