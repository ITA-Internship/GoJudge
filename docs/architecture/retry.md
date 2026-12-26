# Retries and backoff

Package: `internal/retry`. It wraps `github.com/cenkalti/backoff/v5` to provide reusable bounded retries with exponential backoff, random jitter, and per-attempt timeouts for outbound HTTP clients and driven adapters.

## Architectural boundary

`internal/retry` is a pure infrastructure package alongside `internal/httpserver` and `internal/observability`. It must stay independent of business logic and never import `internal/domain`, `internal/core`, or `internal/application`.

## What the package provides

| Symbol | Purpose |
|---|---|
| `Config` | Configures retry count, per-attempt timeout, and backoff intervals. |
| `Do[T any](ctx, cfg, fn) (T, error)` | Runs `fn` until it succeeds, retries are exhausted, or `ctx` is done. |

### `Config` fields

| Field | Meaning |
|---|---|
| `MaxRetries` | Maximum number of retry attempts after the initial call (`0` runs once, `3` runs up to 4 times). Negative values are treated as `0`. |
| `AttemptTimeout` | Optional timeout applied to each individual attempt via `context.WithTimeout`. When `<= 0`, the caller's `ctx` is passed through unchanged. |
| `InitialInterval` | Initial exponential backoff interval. When `<= 0`, retries run without delay (`backoff.ZeroBackOff`), which is useful in unit tests. |
| `MaxInterval` | Optional upper cap on the backoff retry interval. When `<= 0`, `cenkalti/backoff/v5`'s default cap (60s) applies. |

## Behaviour

- If `fn` is `nil`, `Do` returns an error immediately.
- If `ctx` is already cancelled or expired before the first attempt, `Do` returns `ctx.Err()` without calling `fn`.
- When `InitialInterval > 0`, `Do` uses `backoff.NewExponentialBackOff()`, which applies exponential growth (`Multiplier = 1.5`) and random jitter (`RandomizationFactor = 0.5`, i.e. ±50%) out of the box to avoid synchronized retry bursts across instances.
- `backoff.WithMaxElapsedTime(0)` disables the library's hidden 15-minute total-time cap so retry duration is bounded explicitly by `MaxRetries`, `AttemptTimeout`, and the caller's `ctx`.
- Context cancellation interrupts both an in-flight attempt and any backoff wait immediately.
- To abort retries immediately on a non-retryable error (for example, HTTP 4xx), wrap the error with `backoff.Permanent(err)` inside `fn`.

## Usage example

```go
keys, err := retry.Do(ctx, retry.Config{
	MaxRetries:      3,
	AttemptTimeout:  5 * time.Second,
	InitialInterval: 100 * time.Millisecond,
}, func(attemptCtx context.Context) (any, error) {
	return fetcher(attemptCtx)
})
```

Current consumer: `internal/adapters/driven/auth0` (`JWKSProvider.fetchWithRetry`).

## Tests

Unit tests live in `internal/retry/retry_test.go` and run with `go test -race ./internal/retry/...`.
