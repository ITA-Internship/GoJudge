-- +goose Up
CREATE TABLE submission_outbox (
    id            UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    submission_id UUID        NOT NULL REFERENCES submissions (id) ON DELETE CASCADE,
    problem_id    UUID        NOT NULL,
    user_id       UUID        NOT NULL,
    submitted_at  TIMESTAMPTZ NOT NULL,
    status        TEXT        NOT NULL DEFAULT 'PENDING',
    attempts      INTEGER     NOT NULL DEFAULT 0,
    next_retry_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    last_error    TEXT,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    published_at  TIMESTAMPTZ,
    CONSTRAINT submission_outbox_status_chk CHECK (status IN ('PENDING', 'PUBLISHED', 'FAILED')),
    CONSTRAINT submission_outbox_attempts_chk CHECK (attempts >= 0),
    CONSTRAINT submission_outbox_one_per_submission UNIQUE (submission_id)
);

CREATE INDEX submission_outbox_poll_idx
    ON submission_outbox (next_retry_at, created_at)
    WHERE status = 'PENDING';

-- +goose Down
DROP TABLE IF EXISTS submission_outbox;
