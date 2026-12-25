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
