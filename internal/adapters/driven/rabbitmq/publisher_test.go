package rabbitmq

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/ITA-Internship/GoJudge/internal/domain/submission"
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
		event submission.SubmissionDispatchEvent
	}{
		{
			name: "canceled context",
			ctx:  canceledCtx,
			event: submission.SubmissionDispatchEvent{
				SubmissionID: validID,
				ProblemID:    validID,
				UserID:       validID,
				SubmittedAt:  validTime,
			},
		},
		{
			name: "missing submission_id",
			ctx:  context.Background(),
			event: submission.SubmissionDispatchEvent{
				ProblemID:   validID,
				UserID:      validID,
				SubmittedAt: validTime,
			},
		},
		{
			name: "missing problem_id",
			ctx:  context.Background(),
			event: submission.SubmissionDispatchEvent{
				SubmissionID: validID,
				UserID:       validID,
				SubmittedAt:  validTime,
			},
		},
		{
			name: "missing user_id",
			ctx:  context.Background(),
			event: submission.SubmissionDispatchEvent{
				SubmissionID: validID,
				ProblemID:    validID,
				SubmittedAt:  validTime,
			},
		},
		{
			name: "missing submitted_at",
			ctx:  context.Background(),
			event: submission.SubmissionDispatchEvent{
				SubmissionID: validID,
				ProblemID:    validID,
				UserID:       validID,
			},
		},
		{
			name:  "all ids nil",
			ctx:   context.Background(),
			event: submission.SubmissionDispatchEvent{},
		},
	}

	p := &SubmissionEventPublisher{}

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

func TestPublisher_Uninitialized(t *testing.T) {
	t.Parallel()

	validEvent := submission.SubmissionDispatchEvent{
		SubmissionID: uuid.New(),
		ProblemID:    uuid.New(),
		UserID:       uuid.New(),
		SubmittedAt:  time.Now().UTC(),
	}

	var nilPub *SubmissionEventPublisher
	if err := nilPub.Publish(context.Background(), validEvent); err == nil {
		t.Fatal("expected error calling Publish on nil publisher, got nil")
	}
	if err := nilPub.Close(); err != nil {
		t.Fatalf("expected nil error closing nil publisher, got %v", err)
	}

	zeroPub := &SubmissionEventPublisher{}
	if err := zeroPub.Publish(context.Background(), validEvent); err == nil {
		t.Fatal("expected error calling Publish on zero-value publisher, got nil")
	}
	if err := zeroPub.Close(); err != nil {
		t.Fatalf("expected nil error closing zero-value publisher, got %v", err)
	}
}

func TestInvalidURL_DoesNotLeakCredentials(t *testing.T) {
	t.Parallel()

	const badURL = "amqp://user:supersecret@:badport"

	err := DeclareTopology(badURL)
	if err == nil {
		t.Fatal("expected error from DeclareTopology, got nil")
	}
	if strings.Contains(err.Error(), "supersecret") {
		t.Fatalf("DeclareTopology error leaked credentials: %v", err)
	}

	pub, err := NewSubmissionEventPublisher(badURL, nil)
	if err == nil {
		_ = pub.Close()
		t.Fatal("expected error from NewSubmissionEventPublisher, got nil")
	}
	if strings.Contains(err.Error(), "supersecret") {
		t.Fatalf("NewSubmissionEventPublisher error leaked credentials: %v", err)
	}
}

func TestDeclareTopology_ConnectionRefused(t *testing.T) {
	t.Parallel()

	if err := DeclareTopology("amqp://127.0.0.1:1/"); err == nil {
		t.Fatal("expected connection error from DeclareTopology, got nil")
	}
}
