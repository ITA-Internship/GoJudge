package rabbitmq

import (
	"context"
	"testing"
	"time"

	"github.com/ITA-Internship/GoJudge/internal/ports"
	"github.com/google/uuid"
)

func TestPublisher_PublishValidation(t *testing.T) {
	t.Parallel()

	validID := uuid.New()
	canceledCtx, cancel := context.WithCancel(context.Background())
	cancel()
	validTime := time.Now().UTC()

	tests := []struct {
		name  string
		ctx   context.Context
		event ports.SubmissionDispatchEvent
	}{
		{
			name: "canceled context",
			ctx:  canceledCtx,
			event: ports.SubmissionDispatchEvent{
				SubmissionID: validID,
				ProblemID:    validID,
				UserID:       validID,
				SubmittedAt:  validTime,
			},
		},
		{
			name: "missing submission_id",
			ctx:  context.Background(),
			event: ports.SubmissionDispatchEvent{
				ProblemID:   validID,
				UserID:      validID,
				SubmittedAt: validTime,
			},
		},
		{
			name: "missing problem_id",
			ctx:  context.Background(),
			event: ports.SubmissionDispatchEvent{
				SubmissionID: validID,
				UserID:       validID,
				SubmittedAt:  validTime,
			},
		},
		{
			name: "missing user_id",
			ctx:  context.Background(),
			event: ports.SubmissionDispatchEvent{
				SubmissionID: validID,
				ProblemID:    validID,
				SubmittedAt:  validTime,
			},
		},
		{
			name: "missing submitted_at",
			ctx:  context.Background(),
			event: ports.SubmissionDispatchEvent{
				SubmissionID: validID,
				ProblemID:    validID,
				UserID:       validID,
			},
		},
		{
			name:  "all ids nil",
			ctx:   context.Background(),
			event: ports.SubmissionDispatchEvent{},
		},
	}

	p := &Publisher{}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			err := p.Publish(tc.ctx, tc.event)
			if err == nil {
				t.Fatalf("expected error for %q, got nil", tc.name)
			}
		})
	}
}

func TestDeclareTopology_InvalidURL(t *testing.T) {
	t.Parallel()

	if err := DeclareTopology("invalid-amqp-url"); err == nil {
		t.Fatal("expected error for invalid AMQP URL, got nil")
	}
}

func TestNewPublisher_InvalidURL(t *testing.T) {
	t.Parallel()

	pub, err := NewPublisher("invalid-amqp-url", nil)
	if err == nil {
		_ = pub.Close()
		t.Fatal("expected error for invalid AMQP URL, got nil")
	}
}
