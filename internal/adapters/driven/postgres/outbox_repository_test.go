//go:build integration

package postgres_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ITA-Internship/GoJudge/internal/adapters/driven/postgres"
	"github.com/ITA-Internship/GoJudge/internal/domain/submission"
)

type outboxTestEnv struct {
	pool    *pgxpool.Pool
	tx      *postgres.TxManager
	subRepo *postgres.SubmissionRepository
	outRepo *postgres.OutboxRepository
	userID  uuid.UUID
	probID  uuid.UUID
}

func setupMigratedOutboxEnv(t *testing.T) *outboxTestEnv {
	t.Helper()

	adminPool := SetupTestPool(t)
	baseDSN := testDatabaseDSN(t)
	dsn := setupIsolatedSchema(t, adminPool, baseDSN)

	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()

	if err := postgres.Migrate(ctx, dsn, migrationsPath(t), "up", nil); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}

	pool, err := postgres.NewPool(ctx, postgres.Config{
		DSN:            dsn,
		MaxConns:       4,
		MinConns:       1,
		ConnectTimeout: 3 * time.Second,
	})
	if err != nil {
		t.Fatalf("initialize isolated test pool: %v", err)
	}
	t.Cleanup(pool.Close)

	var userID, probID uuid.UUID
	if err := pool.QueryRow(ctx,
		`INSERT INTO users (auth_subject, email) VALUES ($1, $2) RETURNING id`,
		"outbox-test-sub-"+uuid.NewString(),
		"outbox-test-"+uuid.NewString()+"@example.com",
	).Scan(&userID); err != nil {
		t.Fatalf("seed user: %v", err)
	}
	if err := pool.QueryRow(ctx,
		`INSERT INTO problems (title, difficulty, status) VALUES ($1, $2, $3) RETURNING id`,
		"Outbox Test Problem", 800, "published",
	).Scan(&probID); err != nil {
		t.Fatalf("seed problem: %v", err)
	}

	return &outboxTestEnv{
		pool:    pool,
		tx:      postgres.NewTxManager(pool),
		subRepo: postgres.NewSubmissionRepository(pool),
		outRepo: postgres.NewOutboxRepository(pool),
		userID:  userID,
		probID:  probID,
	}
}

func seedSubmission(t *testing.T, ctx context.Context, env *outboxTestEnv) submission.Submission {
	t.Helper()
	created, err := env.subRepo.Create(ctx, submission.NewSubmission{
		UserID:     env.userID,
		ProblemID:  env.probID,
		SourceCode: "package main\n",
	})
	if err != nil {
		t.Fatalf("seed submission: %v", err)
	}
	return created
}

func TestOutboxRepository_EnqueueAndClaimPending(t *testing.T) {
	env := setupMigratedOutboxEnv(t)

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	sub := seedSubmission(t, ctx, env)
	event := submission.SubmissionDispatchEvent{
		SubmissionID: sub.ID,
		ProblemID:    sub.ProblemID,
		UserID:       env.userID,
		SubmittedAt:  sub.CreatedAt,
	}

	if err := env.outRepo.Enqueue(ctx, event); err != nil {
		t.Fatalf("Enqueue: %v", err)
	}

	if err := env.outRepo.Enqueue(ctx, event); err == nil {
		t.Fatal("expected unique violation on duplicate submission_id, got nil")
	}

	var claimed []submission.OutboxEvent
	err := env.tx.WithinTx(ctx, func(txCtx context.Context) error {
		var err error
		claimed, err = env.outRepo.ClaimPending(txCtx, time.Now().UTC().Add(time.Second), 10)
		return err
	})
	if err != nil {
		t.Fatalf("ClaimPending: %v", err)
	}
	if len(claimed) != 1 {
		t.Fatalf("claimed %d events, want 1", len(claimed))
	}
	if claimed[0].Event.SubmissionID != sub.ID || claimed[0].Attempts != 0 {
		t.Fatalf("unexpected claimed event: %+v", claimed[0])
	}
}

func TestOutboxRepository_ClaimPendingSkipsLocked(t *testing.T) {
	env := setupMigratedOutboxEnv(t)

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	sub := seedSubmission(t, ctx, env)
	if err := env.outRepo.Enqueue(ctx, submission.SubmissionDispatchEvent{
		SubmissionID: sub.ID,
		ProblemID:    sub.ProblemID,
		UserID:       env.userID,
		SubmittedAt:  sub.CreatedAt,
	}); err != nil {
		t.Fatalf("Enqueue: %v", err)
	}

	now := time.Now().UTC().Add(time.Second)

	err := env.tx.WithinTx(ctx, func(tx1 context.Context) error {
		first, err := env.outRepo.ClaimPending(tx1, now, 10)
		if err != nil {
			return err
		}
		if len(first) != 1 {
			t.Fatalf("tx1 claimed %d events, want 1", len(first))
		}

		tx2, err := env.pool.Begin(ctx)
		if err != nil {
			return err
		}
		defer func() { _ = tx2.Rollback(ctx) }()

		rows, err := tx2.Query(ctx,
			`SELECT id FROM submission_outbox
			 WHERE status = 'PENDING' AND next_retry_at <= $1
			 ORDER BY next_retry_at, created_at
			 LIMIT $2
			 FOR UPDATE SKIP LOCKED`,
			now, 10,
		)
		if err != nil {
			return err
		}
		defer rows.Close()

		if rows.Next() {
			t.Fatal("tx2 must skip locked row, but received one")
		}
		return rows.Err()
	})
	if err != nil {
		t.Fatalf("WithinTx: %v", err)
	}
}

func TestOutboxRepository_StatusTransitions(t *testing.T) {
	env := setupMigratedOutboxEnv(t)

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	sub := seedSubmission(t, ctx, env)
	if err := env.outRepo.Enqueue(ctx, submission.SubmissionDispatchEvent{
		SubmissionID: sub.ID,
		ProblemID:    sub.ProblemID,
		UserID:       env.userID,
		SubmittedAt:  sub.CreatedAt,
	}); err != nil {
		t.Fatalf("Enqueue: %v", err)
	}

	claimed, err := env.outRepo.ClaimPending(ctx, time.Now().UTC().Add(time.Second), 10)
	if err != nil || len(claimed) != 1 {
		t.Fatalf("ClaimPending: len=%d err=%v", len(claimed), err)
	}
	id := claimed[0].ID

	future := time.Now().UTC().Add(1 * time.Minute)
	if err := env.outRepo.MarkRetry(ctx, id, future, "temporary error"); err != nil {
		t.Fatalf("MarkRetry: %v", err)
	}

	var status string
	var attempts int
	var lastErr *string
	if err := env.pool.QueryRow(ctx,
		`SELECT status, attempts, last_error FROM submission_outbox WHERE id = $1`, id,
	).Scan(&status, &attempts, &lastErr); err != nil {
		t.Fatalf("query after MarkRetry: %v", err)
	}
	if status != "PENDING" || attempts != 1 || lastErr == nil || *lastErr != "temporary error" {
		t.Fatalf("after MarkRetry: status=%s attempts=%d last_error=%v", status, attempts, lastErr)
	}

	empty, err := env.outRepo.ClaimPending(ctx, time.Now().UTC(), 10)
	if err != nil {
		t.Fatalf("ClaimPending future check: %v", err)
	}
	if len(empty) != 0 {
		t.Fatalf("expected 0 events before next_retry_at, got %d", len(empty))
	}

	pubTime := time.Now().UTC()
	if err := env.outRepo.MarkPublished(ctx, id, pubTime); err != nil {
		t.Fatalf("MarkPublished: %v", err)
	}

	var publishedAt *time.Time
	if err := env.pool.QueryRow(ctx,
		`SELECT status, published_at, last_error FROM submission_outbox WHERE id = $1`, id,
	).Scan(&status, &publishedAt, &lastErr); err != nil {
		t.Fatalf("query after MarkPublished: %v", err)
	}
	if status != "PUBLISHED" || publishedAt == nil || lastErr != nil {
		t.Fatalf("after MarkPublished: status=%s published_at=%v last_error=%v", status, publishedAt, lastErr)
	}

	if err := env.outRepo.MarkFailed(ctx, id, "fatal error"); err != nil {
		t.Fatalf("MarkFailed: %v", err)
	}
	if err := env.pool.QueryRow(ctx,
		`SELECT status, attempts, last_error FROM submission_outbox WHERE id = $1`, id,
	).Scan(&status, &attempts, &lastErr); err != nil {
		t.Fatalf("query after MarkFailed: %v", err)
	}
	if status != "FAILED" || attempts != 2 || lastErr == nil || *lastErr != "fatal error" {
		t.Fatalf("after MarkFailed: status=%s attempts=%d last_error=%v", status, attempts, lastErr)
	}
}

func TestOutboxRepository_TxRollbackOnError(t *testing.T) {
	env := setupMigratedOutboxEnv(t)

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	forcedErr := errors.New("simulated error after insert")
	err := env.tx.WithinTx(ctx, func(txCtx context.Context) error {
		sub, err := env.subRepo.Create(txCtx, submission.NewSubmission{
			UserID:     env.userID,
			ProblemID:  env.probID,
			SourceCode: "package main\n",
		})
		if err != nil {
			return err
		}
		if err := env.outRepo.Enqueue(txCtx, submission.SubmissionDispatchEvent{
			SubmissionID: sub.ID,
			ProblemID:    sub.ProblemID,
			UserID:       env.userID,
			SubmittedAt:  sub.CreatedAt,
		}); err != nil {
			return err
		}
		return forcedErr
	})
	if !errors.Is(err, forcedErr) {
		t.Fatalf("err = %v, want %v", err, forcedErr)
	}

	var subCount, outCount int
	if err := env.pool.QueryRow(ctx, `SELECT count(*) FROM submissions`).Scan(&subCount); err != nil {
		t.Fatalf("count submissions: %v", err)
	}
	if err := env.pool.QueryRow(ctx, `SELECT count(*) FROM submission_outbox`).Scan(&outCount); err != nil {
		t.Fatalf("count submission_outbox: %v", err)
	}
	if subCount != 0 || outCount != 0 {
		t.Fatalf("expected rollback (0/0), got submissions=%d outbox=%d", subCount, outCount)
	}
}

func TestOutboxRepository_DatabaseFailurePropagation(t *testing.T) {
	dsn := testDatabaseDSN(t)

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	pool, err := postgres.NewPool(ctx, postgres.Config{DSN: dsn})
	if err != nil {
		t.Fatalf("new pool: %v", err)
	}
	repo := postgres.NewOutboxRepository(pool)
	pool.Close()

	if _, err := repo.ClaimPending(ctx, time.Now().UTC(), 10); err == nil {
		t.Fatal("expected explicit error from ClaimPending when DB is down, got nil")
	}
}
