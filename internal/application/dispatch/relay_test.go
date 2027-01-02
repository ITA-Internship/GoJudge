package dispatch

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"

	"github.com/ITA-Internship/GoJudge/internal/domain/submission"
	"github.com/ITA-Internship/GoJudge/internal/retry"
)

func testConfig() Config {
	return Config{
		PollInterval: 10 * time.Millisecond,
		BatchSize:    10,
		MaxAttempts:  3,
		BaseBackoff:  1 * time.Second,
		MaxBackoff:   10 * time.Second,
		PublishRetry: retry.Config{
			MaxRetries: 0,
		},
	}
}

func sampleEvent(attempts int) submission.OutboxEvent {
	return submission.OutboxEvent{
		ID: uuid.New(),
		Event: submission.SubmissionDispatchEvent{
			SubmissionID: uuid.New(),
			ProblemID:    uuid.New(),
			UserID:       uuid.New(),
			SubmittedAt:  time.Date(2026, 12, 29, 10, 0, 0, 0, time.UTC),
		},
		Attempts: attempts,
	}
}

func passthroughTx(tx *MockManager) {
	tx.EXPECT().WithinTx(mock.Anything, mock.Anything).
		RunAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
			return fn(ctx)
		})
}

func TestRelay_ProcessOnce(t *testing.T) {
	fixedNow := time.Date(2026, 12, 29, 12, 0, 0, 0, time.UTC)
	pubErr := errors.New("broker unavailable")
	dbErr := errors.New("db write failed")

	tests := []struct {
		name          string
		events        []submission.OutboxEvent
		claimErr      error
		setup         func(outbox *MockOutboxRepository, pub *MockSubmissionEventPublisher, events []submission.OutboxEvent)
		wantProcessed int
		wantErr       error
	}{
		{
			name:   "empty batch does nothing",
			events: nil,
			setup:  func(*MockOutboxRepository, *MockSubmissionEventPublisher, []submission.OutboxEvent) {},
		},
		{
			name:     "claim error is returned",
			claimErr: dbErr,
			setup:    func(*MockOutboxRepository, *MockSubmissionEventPublisher, []submission.OutboxEvent) {},
			wantErr:  dbErr,
		},
		{
			name:   "publish succeeds marks published",
			events: []submission.OutboxEvent{sampleEvent(0)},
			setup: func(outbox *MockOutboxRepository, pub *MockSubmissionEventPublisher, events []submission.OutboxEvent) {
				e := events[0]
				pub.EXPECT().Publish(mock.Anything, e.Event).Return(nil)
				outbox.EXPECT().MarkPublished(mock.Anything, e.ID, fixedNow).Return(nil)
			},
			wantProcessed: 1,
		},
		{
			name:   "publish fails before max attempts schedules retry",
			events: []submission.OutboxEvent{sampleEvent(0)},
			setup: func(outbox *MockOutboxRepository, pub *MockSubmissionEventPublisher, events []submission.OutboxEvent) {
				e := events[0]
				pub.EXPECT().Publish(mock.Anything, e.Event).Return(pubErr)
				outbox.EXPECT().MarkRetry(
					mock.Anything,
					e.ID,
					mock.MatchedBy(func(next time.Time) bool { return next.After(fixedNow) }),
					pubErr.Error(),
				).Return(nil)
			},
			wantProcessed: 1,
		},
		{
			name:   "publish fails at max attempts marks failed",
			events: []submission.OutboxEvent{sampleEvent(2)},
			setup: func(outbox *MockOutboxRepository, pub *MockSubmissionEventPublisher, events []submission.OutboxEvent) {
				e := events[0]
				pub.EXPECT().Publish(mock.Anything, e.Event).Return(pubErr)
				outbox.EXPECT().MarkFailed(mock.Anything, e.ID, pubErr.Error()).Return(nil)
			},
			wantProcessed: 1,
		},
		{
			name:   "mark published error aborts batch",
			events: []submission.OutboxEvent{sampleEvent(0), sampleEvent(0)},
			setup: func(outbox *MockOutboxRepository, pub *MockSubmissionEventPublisher, events []submission.OutboxEvent) {
				e := events[0]
				pub.EXPECT().Publish(mock.Anything, e.Event).Return(nil)
				outbox.EXPECT().MarkPublished(mock.Anything, e.ID, fixedNow).Return(dbErr)
			},
			wantProcessed: 1,
			wantErr:       dbErr,
		},
		{
			name:   "mark retry error aborts batch",
			events: []submission.OutboxEvent{sampleEvent(0), sampleEvent(0)},
			setup: func(outbox *MockOutboxRepository, pub *MockSubmissionEventPublisher, events []submission.OutboxEvent) {
				e := events[0]
				pub.EXPECT().Publish(mock.Anything, e.Event).Return(pubErr)
				outbox.EXPECT().MarkRetry(mock.Anything, e.ID, mock.Anything, pubErr.Error()).Return(dbErr)
			},
			wantProcessed: 1,
			wantErr:       dbErr,
		},
		{
			name:   "mark failed error aborts batch",
			events: []submission.OutboxEvent{sampleEvent(2), sampleEvent(2)},
			setup: func(outbox *MockOutboxRepository, pub *MockSubmissionEventPublisher, events []submission.OutboxEvent) {
				e := events[0]
				pub.EXPECT().Publish(mock.Anything, e.Event).Return(pubErr)
				outbox.EXPECT().MarkFailed(mock.Anything, e.ID, pubErr.Error()).Return(dbErr)
			},
			wantProcessed: 1,
			wantErr:       dbErr,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			outbox := NewMockOutboxRepository(t)
			pub := NewMockSubmissionEventPublisher(t)
			tx := NewMockManager(t)

			passthroughTx(tx)
			outbox.EXPECT().ClaimPending(mock.Anything, fixedNow, testConfig().BatchSize).Return(tc.events, tc.claimErr)
			tc.setup(outbox, pub, tc.events)

			relay := NewRelay(outbox, pub, tx, testConfig(), nil)
			relay.now = func() time.Time { return fixedNow }

			got, err := relay.ProcessOnce(t.Context())
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("err = %v, want %v", err, tc.wantErr)
			}
			if got != tc.wantProcessed {
				t.Fatalf("processed = %d, want %d", got, tc.wantProcessed)
			}
		})
	}
}

func TestRelay_RunStopsOnContextCancel(t *testing.T) {
	outbox := NewMockOutboxRepository(t)
	pub := NewMockSubmissionEventPublisher(t)
	tx := NewMockManager(t)

	relay := NewRelay(outbox, pub, tx, testConfig(), nil)

	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	if err := relay.Run(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("Run err = %v, want context.Canceled", err)
	}
}
