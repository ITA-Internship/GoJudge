-- name: InsertProblem :one
INSERT INTO problems (title, difficulty, status)
VALUES (@title, @difficulty, @status)
RETURNING id, title, difficulty, status;

-- name: ListPublishedProblems :many
-- First catalogue page: SPEC-F02 FR-01, FR-08.
SELECT id, title, difficulty
FROM problems
WHERE status = 'published'
ORDER BY difficulty, title, id
LIMIT @row_limit;

-- name: ListPublishedProblemsAfter :many
-- Next catalogue page, strictly after the keyset cursor: SPEC-F02 FR-08, FR-09.
SELECT id, title, difficulty
FROM problems
WHERE status = 'published'
  AND (difficulty, title, id) > (@after_difficulty::integer, @after_title::text, @after_id::uuid)
ORDER BY difficulty, title, id
LIMIT @row_limit;

-- name: SearchPublishedProblems :many
-- First page of a title search: SPEC-F02 FR-01, FR-08, FR-11.
-- @search is a tsquery built by the adapter from letters and digits only.
SELECT id, title, difficulty
FROM problems
WHERE status = 'published'
  AND to_tsvector('simple', title) @@ to_tsquery('simple', @search::text)
ORDER BY difficulty, title, id
LIMIT @row_limit;

-- name: SearchPublishedProblemsAfter :many
-- Next page of a title search, strictly after the keyset cursor:
-- SPEC-F02 FR-08, FR-09, FR-11.
SELECT id, title, difficulty
FROM problems
WHERE status = 'published'
  AND to_tsvector('simple', title) @@ to_tsquery('simple', @search::text)
  AND (difficulty, title, id) > (@after_difficulty::integer, @after_title::text, @after_id::uuid)
ORDER BY difficulty, title, id
LIMIT @row_limit;
