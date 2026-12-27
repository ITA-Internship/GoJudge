-- +goose Up
-- SPEC-F02 §7.2 IDX-01: published-only catalogue list in the FR-08 order
-- (difficulty, title, id), with keyset pages, without a sort step.
CREATE INDEX problems_catalogue_idx ON problems (difficulty, title, id)
WHERE status = 'published';

-- +goose Down
DROP INDEX IF EXISTS problems_catalogue_idx;
