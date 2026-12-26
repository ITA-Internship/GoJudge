package retry

import (
	"context"
	"errors"
	"time"

	"github.com/cenkalti/backoff/v5"
)

// Config configures bounded retries with exponential backoff and per-attempt timeouts.
type Config struct {
	MaxRetries      int
	AttemptTimeout  time.Duration
	InitialInterval time.Duration
	MaxInterval     time.Duration
}

// Do runs fn until it succeeds, retries are exhausted, or ctx is done.
func Do[T any](ctx context.Context, cfg Config, fn func(context.Context) (T, error)) (T, error) {
	var zero T
	if fn == nil {
		return zero, errors.New("retry: operation is required")
	}
	if err := ctx.Err(); err != nil {
		return zero, err
	}

	var bo backoff.BackOff
	if cfg.InitialInterval <= 0 {
		bo = &backoff.ZeroBackOff{}
	} else {
		exp := backoff.NewExponentialBackOff()
		exp.InitialInterval = cfg.InitialInterval
		if cfg.MaxInterval > 0 {
			exp.MaxInterval = cfg.MaxInterval
		}
		bo = exp
	}

	var maxTries uint = 1
	if cfg.MaxRetries > 0 {
		maxTries += uint(cfg.MaxRetries)
	}

	op := func() (T, error) {
		if cfg.AttemptTimeout <= 0 {
			return fn(ctx)
		}
		attemptCtx, cancel := context.WithTimeout(ctx, cfg.AttemptTimeout)
		defer cancel()
		return fn(attemptCtx)
	}

	return backoff.Retry(
		ctx,
		op,
		backoff.WithBackOff(bo),
		backoff.WithMaxTries(maxTries),
		backoff.WithMaxElapsedTime(0),
	)
}
