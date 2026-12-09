-- +goose Up
CREATE TABLE problems (
    id         UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    title      TEXT        NOT NULL,
    difficulty INTEGER     NOT NULL,
    status     TEXT        NOT NULL DEFAULT 'draft',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT problems_title_chk        CHECK (char_length(btrim(title)) BETWEEN 1 AND 120),
    CONSTRAINT problems_difficulty_range CHECK (difficulty BETWEEN 800 AND 3500),
    CONSTRAINT problems_status_chk       CHECK (status IN ('draft', 'published'))
);

CREATE INDEX problems_published_idx ON problems (id)
INCLUDE (title, difficulty)
WHERE status = 'published';
-- +goose Down
DROP INDEX IF EXISTS problems_published_idx;
DROP TABLE IF EXISTS problems;
