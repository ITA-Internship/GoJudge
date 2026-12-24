package rabbitmq

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"time"

	"github.com/ITA-Internship/GoJudge/internal/domain/submission"
	"github.com/ITA-Internship/GoJudge/internal/ports"
	"github.com/ThreeDotsLabs/watermill"
	wmamqp "github.com/ThreeDotsLabs/watermill-amqp/v3/pkg/amqp"
	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/google/uuid"
)

var _ ports.SubmissionEventPublisher = (*SubmissionEventPublisher)(nil)

const (
	SchemaVersion       = 1
	MetadataIdempotency = "idempotency_key"
)

type submissionDispatchPayload struct {
	SchemaVersion int    `json:"schema_version"`
	SubmissionID  string `json:"submission_id"`
	ProblemID     string `json:"problem_id"`
	UserID        string `json:"user_id"`
	SubmittedAt   string `json:"submitted_at"`
}

type SubmissionEventPublisher struct {
	pub *wmamqp.Publisher
}

func NewSubmissionEventPublisher(amqpURL string, logger watermill.LoggerAdapter) (*SubmissionEventPublisher, error) {
	if logger == nil {
		logger = watermill.NopLogger{}
	}

	if err := DeclareTopology(amqpURL); err != nil {
		return nil, fmt.Errorf("declare topology: %w", err)
	}

	cfg := wmamqp.NewDurableQueueConfig(amqpURL)
	cfg.Exchange.GenerateName = func(topic string) string {
		return ""
	}
	cfg.Publish.GenerateRoutingKey = func(topic string) string {
		return topic
	}
	cfg.Publish.ConfirmDelivery = true

	pub, err := wmamqp.NewPublisher(cfg, logger)
	if err != nil {
		if _, ok := errors.AsType[*url.Error](err); ok {
			return nil, errors.New("create watermill amqp publisher: invalid AMQP URL")
		}
		return nil, fmt.Errorf("create watermill amqp publisher: %w", err)
	}

	return &SubmissionEventPublisher{pub: pub}, nil
}

func (p *SubmissionEventPublisher) Publish(ctx context.Context, event submission.SubmissionDispatchEvent) error {
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("publish aborted: %w", err)
	}

	if event.SubmissionID == uuid.Nil || event.ProblemID == uuid.Nil || event.UserID == uuid.Nil {
		return fmt.Errorf("invalid dispatch event: submission_id, problem_id, and user_id are required")
	}

	submittedAt := event.SubmittedAt
	if submittedAt.IsZero() {
		return fmt.Errorf("invalid dispatch event: submitted_at is required")
	}

	if p == nil || p.pub == nil {
		return fmt.Errorf("publisher is not initialized")
	}
	payload := submissionDispatchPayload{
		SchemaVersion: SchemaVersion,
		SubmissionID:  event.SubmissionID.String(),
		ProblemID:     event.ProblemID.String(),
		UserID:        event.UserID.String(),
		SubmittedAt:   submittedAt.UTC().Format(time.RFC3339),
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal dispatch payload: %w", err)
	}

	msg := message.NewMessage(watermill.NewUUID(), body)
	msg.SetContext(ctx)
	msg.Metadata.Set(MetadataIdempotency, event.SubmissionID.String())

	if err := p.pub.Publish(DispatchQueueName, msg); err != nil {
		return fmt.Errorf("publish to %s: %w", DispatchQueueName, err)
	}

	return nil
}

func (p *SubmissionEventPublisher) Close() error {
	if p == nil || p.pub == nil {
		return nil
	}
	return p.pub.Close()
}
