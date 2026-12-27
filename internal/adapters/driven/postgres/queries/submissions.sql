-- name: CreateSubmission :one
-- Checks that the problem is published and inserts in one statement (SPEC-F06
-- FR-03, FR-05). No row is returned when the problem is missing or a draft.
INSERT INTO submissions (user_id, problem_id, source_code)
SELECT @user_id::uuid, p.id, @source_code::text
FROM problems p
WHERE p.id = @problem_id
  AND p.status = 'published'
RETURNING id, problem_id, state, verdict, created_at, updated_at;
