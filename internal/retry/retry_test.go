package retry

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestDo_NilOperation(t *testing.T) {
	_, err := Do[int](context.Background(), Config{}, nil)
	if err == nil {
		t.Fatal("Do() error = nil, want error for nil operation")
	}
}

func TestDo_CancelledContextSkipsOperation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	calls := 0
	_, err := Do(ctx, Config{MaxRetries: 3}, func(context.Context) (string, error) {
		calls++
		return "ok", nil
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Do() error = %v, want context.Canceled", err)
	}
	if calls != 0 {
		t.Fatalf("operation calls = %d, want 0", calls)
	}
}

func TestDo_SucceedsOnFirstAttempt(t *testing.T) {
	calls := 0
	got, err := Do(context.Background(), Config{MaxRetries: 3}, func(context.Context) (string, error) {
		calls++
		return "value", nil
	})
	if err != nil {
		t.Fatalf("Do() error = %v, want nil", err)
	}
	if got != "value" {
		t.Fatalf("Do() = %q, want %q", got, "value")
	}
	if calls != 1 {
		t.Fatalf("calls = %d, want 1", calls)
	}
}

func TestDo_RetriesTransientFailuresUntilSuccess(t *testing.T) {
	transientErr := errors.New("temporary upstream failure")
	calls := 0

	got, err := Do(context.Background(), Config{
		MaxRetries:      3,
		InitialInterval: time.Millisecond,
		MaxInterval:     5 * time.Millisecond,
	}, func(context.Context) (int, error) {
		calls++
		if calls < 3 {
			return 0, transientErr
		}
		return 42, nil
	})
	if err != nil {
		t.Fatalf("Do() error = %v, want nil", err)
	}
	if got != 42 {
		t.Fatalf("Do() = %d, want 42", got)
	}
	if calls != 3 {
		t.Fatalf("calls = %d, want 3", calls)
	}
}

func TestDo_StopsAfterMaxRetries(t *testing.T) {
	wantErr := errors.New("persistent failure")
	calls := 0

	_, err := Do(context.Background(), Config{
		MaxRetries:      2,
		InitialInterval: 0,
	}, func(context.Context) (string, error) {
		calls++
		return "", wantErr
	})
	if !errors.Is(err, wantErr) {
		t.Fatalf("Do() error = %v, want %v", err, wantErr)
	}
	if calls != 3 {
		t.Fatalf("calls = %d, want 3 (1 initial + 2 retries)", calls)
	}
}

func TestDo_ZeroMaxRetriesRunsOnce(t *testing.T) {
	wantErr := errors.New("fail once")
	calls := 0

	_, err := Do(context.Background(), Config{MaxRetries: 0}, func(context.Context) (string, error) {
		calls++
		return "", wantErr
	})
	if !errors.Is(err, wantErr) {
		t.Fatalf("Do() error = %v, want %v", err, wantErr)
	}
	if calls != 1 {
		t.Fatalf("calls = %d, want 1", calls)
	}
}

func TestDo_EnforcesPerAttemptTimeout(t *testing.T) {
	calls := 0
	_, err := Do(context.Background(), Config{
		MaxRetries:      1,
		AttemptTimeout:  20 * time.Millisecond,
		InitialInterval: 0,
	}, func(ctx context.Context) (string, error) {
		calls++
		<-ctx.Done()
		return "", ctx.Err()
	})
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("Do() error = %v, want context.DeadlineExceeded", err)
	}
	if calls != 2 {
		t.Fatalf("calls = %d, want 2 (each attempt gets its own timeout)", calls)
	}
}

func TestDo_ContextCancelAbortsBackoffWait(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	calls := 0
	start := time.Now()
	_, err := Do(ctx, Config{
		MaxRetries:      5,
		InitialInterval: 5 * time.Second,
	}, func(context.Context) (string, error) {
		calls++
		go func() {
			time.Sleep(20 * time.Millisecond)
			cancel()
		}()
		return "", errors.New("boom")
	})
	elapsed := time.Since(start)

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Do() error = %v, want context.Canceled", err)
	}
	if calls != 1 {
		t.Fatalf("calls = %d, want 1", calls)
	}
	if elapsed > time.Second {
		t.Fatalf("elapsed = %v, expected prompt cancellation during backoff wait", elapsed)
	}
}
