-- name: EnqueueOutboxEvent :exec
INSERT INTO submission_outbox (submission_id, problem_id, user_id, submitted_at)
VALUES ($1, $2, $3, $4);

-- name: ClaimPendingOutboxEvents :many
SELECT id, submission_id, problem_id, user_id, submitted_at, attempts
FROM submission_outbox
WHERE status = 'PENDING' AND next_retry_at <= sqlc.arg(now)
ORDER BY next_retry_at, created_at
LIMIT sqlc.arg(batch_size)
FOR UPDATE SKIP LOCKED;

-- name: MarkOutboxPublished :exec
UPDATE submission_outbox
SET status = 'PUBLISHED', published_at = sqlc.arg(published_at), last_error = NULL
WHERE id = sqlc.arg(id);

-- name: MarkOutboxRetry :exec
UPDATE submission_outbox
SET attempts = attempts + 1, next_retry_at = sqlc.arg(next_retry_at), last_error = sqlc.arg(last_error)
WHERE id = sqlc.arg(id);

-- name: MarkOutboxFailed :exec
UPDATE submission_outbox
SET status = 'FAILED', attempts = attempts + 1, last_error = sqlc.arg(last_error)
WHERE id = sqlc.arg(id);