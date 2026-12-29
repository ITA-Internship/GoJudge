package dispatch

import (
	"context"
	"log/slog"
	"time"

	"github.com/ITA-Internship/GoJudge/internal/domain/submission"
	"github.com/ITA-Internship/GoJudge/internal/ports"
	"github.com/ITA-Internship/GoJudge/internal/retry"
	"github.com/cenkalti/backoff/v3"
)

type Relay struct {
	outbox    submission.OutboxRepository
	publisher ports.SubmissionEventPublisher
	txManager ports.Manager
	cfg       Config
	logger    *slog.Logger
	now       func() time.Time
}

func NewRelay(
	outbox submission.OutboxRepository,
	publisher ports.SubmissionEventPublisher,
	txManager ports.Manager,
	cfg Config,
	logger *slog.Logger,
) *Relay {
	if outbox == nil || publisher == nil || txManager == nil {
		panic("dispatch: NewRelay: nil dependency")
	}
	MakeValid(&cfg)
	if logger == nil {
		logger = slog.Default()
	}

	return &Relay{
		outbox:    outbox,
		publisher: publisher,
		txManager: txManager,
		cfg:       cfg,
		logger:    logger,
		now:       func() time.Time { return time.Now().UTC() },
	}
}

func (r *Relay) Run(ctx context.Context) error {
	ticker := time.NewTicker(r.cfg.PollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			if _, err := r.ProcessOnce(ctx); err != nil && ctx.Err() == nil {
				r.logger.Error("outbox relay batch failed", "error", err)
			}
		}
	}
}

func (r *Relay) ProcessOnce(ctx context.Context) (int, error) {
	processed := 0
	err := r.txManager.WithinTx(ctx, func(txCtx context.Context) error {
		events, err := r.outbox.ClaimPending(txCtx, r.now(), r.cfg.BatchSize)
		if err != nil {
			return err
		}

		for _, e := range events {
			processed++
			_, pubErr := retry.Do(txCtx, r.cfg.PublishRetry, func(attemptCtx context.Context) (struct{}, error) {
				return struct{}{}, r.publisher.Publish(attemptCtx, e.Event)
			})
			if pubErr == nil {
				if err := r.outbox.MarkPublished(txCtx, e.ID, r.now()); err != nil {
					return err
				}
				continue
			}

			nextAttempt := e.Attempts + 1
			if nextAttempt >= r.cfg.MaxAttempts {
				r.logger.Error("outbox event exhausted retries",
					"outbox_id", e.ID,
					"submission_id", e.Event.SubmissionID,
					"attempts", nextAttempt,
					"error", pubErr,
				)
				if err := r.outbox.MarkFailed(txCtx, e.ID, pubErr.Error()); err != nil {
					return err
				}
				continue
			}

			nextRetry := r.now().Add(r.calcBackoff(e.Attempts))
			r.logger.Warn("outbox event publish failed, scheduled retry",
				"outbox_id", e.ID,
				"submission_id", e.Event.SubmissionID,
				"attempt", nextAttempt,
				"next_retry_at", nextRetry,
				"error", pubErr,
			)
			if err := r.outbox.MarkRetry(txCtx, e.ID, nextRetry, pubErr.Error()); err != nil {
				return err
			}
		}

		return nil
	})
	return processed, err
}

func (r *Relay) calcBackoff(attempts int) time.Duration {
	bo := backoff.NewExponentialBackOff()
	bo.InitialInterval = r.cfg.BaseBackoff
	bo.MaxInterval = r.cfg.MaxBackoff
	bo.Reset()

	var delay time.Duration
	for range attempts + 1 {
		delay = bo.NextBackOff()
	}
	return delay
}
