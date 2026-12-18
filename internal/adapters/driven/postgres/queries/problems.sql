-- name: ListPublishedProblems :many
SELECT id, title, difficulty 
FROM problems 
WHERE status = 'published';