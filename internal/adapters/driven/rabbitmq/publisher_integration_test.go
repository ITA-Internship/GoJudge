//go:build integration

package rabbitmq

import (
	"context"
	"encoding/json"
	"os"
	"testing"
	"time"

	"github.com/ITA-Internship/GoJudge/internal/domain/submission"
	"github.com/ThreeDotsLabs/watermill"
	wmamqp "github.com/ThreeDotsLabs/watermill-amqp/v3/pkg/amqp"
	"github.com/google/uuid"
	amqp "github.com/rabbitmq/amqp091-go"
)

func getTestAMQPURL(t *testing.T) string {
	t.Helper()
	if u := os.Getenv("TEST_RABBITMQ_URL"); u != "" {
		return u
	}
	return "amqp://guest:guest@localhost:5672/"
}

func purgeQueue(t *testing.T, amqpURL, queue string) {
	t.Helper()

	conn, err := amqp.Dial(amqpURL)
	if err != nil {
		t.Fatalf("dial rabbitmq: %v", err)
	}
	defer conn.Close()

	ch, err := conn.Channel()
	if err != nil {
		t.Fatalf("open channel: %v", err)
	}
	defer ch.Close()

	if _, err := ch.QueuePurge(queue, false); err != nil {
		t.Fatalf("purge queue %s: %v", queue, err)
	}
}

func TestPublisher_PublishAndContract(t *testing.T) {
	amqpURL := getTestAMQPURL(t)

	if err := DeclareTopology(amqpURL); err != nil {
		t.Fatalf("first DeclareTopology failed: %v", err)
	}
	if err := DeclareTopology(amqpURL); err != nil {
		t.Fatalf("second DeclareTopology failed: %v", err)
	}

	purgeQueue(t, amqpURL, DispatchQueueName)

	pub, err := NewSubmissionEventPublisher(amqpURL, watermill.NopLogger{})
	if err != nil {
		t.Fatalf("NewPublisher failed: %v", err)
	}
	t.Cleanup(func() {
		_ = pub.Close()
	})

	subCfg := wmamqp.NewDurableQueueConfig(amqpURL)
	subCfg.Exchange.GenerateName = func(string) string { return "" }
	subCfg.Queue.Arguments = amqp.Table{
		"x-dead-letter-exchange": DeadLetterExchange,
	}
	sub, err := wmamqp.NewSubscriber(subCfg, watermill.NopLogger{})
	if err != nil {
		t.Fatalf("NewSubscriber failed: %v", err)
	}
	t.Cleanup(func() {
		_ = sub.Close()
	})

	msgs, err := sub.Subscribe(t.Context(), DispatchQueueName)
	if err != nil {
		t.Fatalf("Subscribe failed: %v", err)
	}

	fixedTime := time.Date(2026, 11, 17, 10, 10, 10, 0, time.UTC)

	tests := []struct {
		name  string
		event submission.SubmissionDispatchEvent
	}{
		{
			name: "explicit UTC timestamp",
			event: submission.SubmissionDispatchEvent{
				SubmissionID: uuid.New(),
				ProblemID:    uuid.New(),
				UserID:       uuid.New(),
				SubmittedAt:  fixedTime,
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()

			if err := pub.Publish(ctx, tc.event); err != nil {
				t.Fatalf("Publish failed: %v", err)
			}

			select {
			case msg := <-msgs:
				defer msg.Ack()

				if got := msg.Metadata.Get(MetadataIdempotency); got != tc.event.SubmissionID.String() {
					t.Errorf("metadata %s = %q, want %q", MetadataIdempotency, got, tc.event.SubmissionID.String())
				}

				var raw map[string]any
				if err := json.Unmarshal(msg.Payload, &raw); err != nil {
					t.Fatalf("unmarshal raw json: %v", err)
				}
				if len(raw) != 5 {
					t.Errorf("expected exactly 5 JSON fields per CON-02, got %d: %v", len(raw), raw)
				}

				var payload submissionDispatchPayload
				if err := json.Unmarshal(msg.Payload, &payload); err != nil {
					t.Fatalf("unmarshal payload: %v", err)
				}

				if payload.SchemaVersion != SchemaVersion {
					t.Errorf("schema_version = %d, want %d", payload.SchemaVersion, SchemaVersion)
				}
				if payload.SubmissionID != tc.event.SubmissionID.String() {
					t.Errorf("submission_id = %q, want %q", payload.SubmissionID, tc.event.SubmissionID.String())
				}
				if payload.ProblemID != tc.event.ProblemID.String() {
					t.Errorf("problem_id = %q, want %q", payload.ProblemID, tc.event.ProblemID.String())
				}
				if payload.UserID != tc.event.UserID.String() {
					t.Errorf("user_id = %q, want %q", payload.UserID, tc.event.UserID.String())
				}

				expectedTS := tc.event.SubmittedAt.UTC().Format(time.RFC3339)
				if payload.SubmittedAt != expectedTS {
					t.Errorf("submitted_at = %q, want %q", payload.SubmittedAt, expectedTS)
				}

			case <-ctx.Done():
				t.Fatalf("timed out waiting for message on %s", DispatchQueueName)
			}
		})
	}
}

func TestPublisher_PublishFailures(t *testing.T) {
	amqpURL := getTestAMQPURL(t)

	pub, err := NewSubmissionEventPublisher(amqpURL, watermill.NopLogger{})
	if err != nil {
		t.Fatalf("NewPublisher failed: %v", err)
	}
	if err := pub.Close(); err != nil {
		t.Fatalf("Close failed: %v", err)
	}

	err = pub.Publish(context.Background(), submission.SubmissionDispatchEvent{
		SubmissionID: uuid.New(),
		ProblemID:    uuid.New(),
		UserID:       uuid.New(),
		SubmittedAt:  time.Now().UTC(),
	})
	if err == nil {
		t.Fatal("expected error when publishing through a closed publisher, got nil")
	}

	conn, err := amqp.Dial(amqpURL)
	if err != nil {
		t.Fatalf("dial rabbitmq: %v", err)
	}
	defer func() { _ = conn.Close() }()

	ch, err := conn.Channel()
	if err != nil {
		t.Fatalf("open channel: %v", err)
	}
	defer func() { _ = ch.Close() }()

	if err := ch.ExchangeDelete(DeadLetterExchange, false, false); err != nil {
		t.Fatalf("delete exchange: %v", err)
	}
	t.Cleanup(func() {
		cleanConn, err := amqp.Dial(amqpURL)
		if err != nil {
			return
		}
		defer func() { _ = cleanConn.Close() }()

		cleanCh, err := cleanConn.Channel()
		if err != nil {
			return
		}
		defer func() { _ = cleanCh.Close() }()

		_ = cleanCh.ExchangeDelete(DeadLetterExchange, false, false)
		_ = DeclareTopology(amqpURL)
	})

	if err := ch.ExchangeDeclare(DeadLetterExchange, amqp.ExchangeDirect, true, false, false, false, nil); err != nil {
		t.Fatalf("declare conflicting exchange: %v", err)
	}
	if err := DeclareTopology(amqpURL); err == nil {
		t.Fatal("expected error from DeclareTopology on conflicting exchange type, got nil")
	}
}

func TestPublisher_DoesNotRedeclareQueue(t *testing.T) {
	amqpURL := getTestAMQPURL(t)

	conn, err := amqp.Dial(amqpURL)
	if err != nil {
		t.Fatalf("dial rabbitmq: %v", err)
	}
	defer func() { _ = conn.Close() }()

	ch, err := conn.Channel()
	if err != nil {
		t.Fatalf("open channel: %v", err)
	}
	defer func() { _ = ch.Close() }()

	if _, err := ch.QueueDelete(DispatchQueueName, false, false, false); err != nil {
		t.Fatalf("delete queue %s: %v", DispatchQueueName, err)
	}
	if err := ch.ExchangeDelete(DeadLetterExchange, false, false); err != nil {
		t.Fatalf("delete exchange %s: %v", DeadLetterExchange, err)
	}

	// Start the publisher without calling DeclareTopology explicitly.
	pub, err := NewSubmissionEventPublisher(amqpURL, watermill.NopLogger{})
	if err != nil {
		t.Fatalf("NewSubmissionEventPublisher failed without prior DeclareTopology: %v", err)
	}
	t.Cleanup(func() {
		_ = pub.Close()
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := pub.Publish(ctx, submission.SubmissionDispatchEvent{
		SubmissionID: uuid.New(),
		ProblemID:    uuid.New(),
		UserID:       uuid.New(),
		SubmittedAt:  time.Now().UTC(),
	}); err != nil {
		t.Fatalf("Publish failed: %v", err)
	}

	_, err = ch.QueueDeclarePassive(DispatchQueueName, true, false, false, false, nil)
	if err != nil {
		t.Fatalf("expected queue %s to exist after NewSubmissionEventPublisher: %v", DispatchQueueName, err)
	}
}
