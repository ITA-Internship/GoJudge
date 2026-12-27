-- +goose Up
CREATE TABLE submissions (
    id          UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id     UUID        NOT NULL REFERENCES users (id) ON DELETE RESTRICT,
    problem_id  UUID        NOT NULL REFERENCES problems (id) ON DELETE RESTRICT,
    source_code TEXT        NOT NULL,
    state       TEXT        NOT NULL DEFAULT 'QUEUED',
    verdict     TEXT,
    attempt     INTEGER     NOT NULL DEFAULT 0,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT submissions_source_code_size_chk CHECK (octet_length(source_code) BETWEEN 1 AND 65536),
    CONSTRAINT submissions_attempt_chk          CHECK (attempt >= 0),
    CONSTRAINT submissions_state_verdict_chk    CHECK (
         (state IN ('QUEUED', 'RUNNING', 'CANCELLED') AND verdict IS NULL)
      OR (state = 'COMPLETED' AND verdict IS NOT NULL AND verdict IN (
            'ACCEPTED', 'WRONG_ANSWER', 'COMPILATION_ERROR', 'RUNTIME_ERROR',
            'TIME_LIMIT_EXCEEDED', 'MEMORY_LIMIT_EXCEEDED', 'OUTPUT_LIMIT_EXCEEDED'))
      OR (state = 'FAILED' AND verdict IS NOT NULL AND verdict = 'INTERNAL_ERROR')
    )
);

CREATE UNIQUE INDEX submissions_one_active_per_user_problem
    ON submissions (user_id, problem_id)
    WHERE state IN ('QUEUED', 'RUNNING');

-- +goose Down
DROP TABLE IF EXISTS submissions;
