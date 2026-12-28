-- name: InsertUserIfNotExists :exec
INSERT INTO users (auth_subject, email, display_name)
VALUES ($1, $2, $3)
ON CONFLICT (auth_subject) DO NOTHING;

-- name: GetUserByAuthSubject :one
SELECT id, email, display_name, role
FROM users
WHERE auth_subject = $1;

-- name: RefreshUserProfile :exec
UPDATE users
SET email        = COALESCE($2, email),
    display_name = COALESCE($3, display_name),
    updated_at   = now()
WHERE id = $1
  AND (
       ($2::text IS NOT NULL AND email IS DISTINCT FROM $2)
    OR ($3::text IS NOT NULL AND display_name IS DISTINCT FROM $3)
  );

-- name: GetUserByID :one
SELECT id, email, display_name, role
FROM users
WHERE id = $1;