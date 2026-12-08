-- +goose Up
CREATE TABLE problems (
    id         UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    title      TEXT        NOT NULL,
    difficulty INTEGER     NOT NULL,
    status     TEXT        NOT NULL DEFAULT 'draft',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT problems_title_chk        CHECK (title ~ '[^\t\n\v\f\r \u0085\u00A0\u1680\u2000-\u200A\u2028\u2029\u202F\u205F\u3000]' AND char_length(title) <= 120),
    CONSTRAINT problems_difficulty_range CHECK (difficulty BETWEEN 800 AND 3500),
    CONSTRAINT problems_status_chk       CHECK (status IN ('draft', 'published'))
);

CREATE INDEX problems_status_idx ON problems(status);
-- +goose Down
DROP INDEX IF EXISTS problems_status_idx;
DROP TABLE IF EXISTS problems;
