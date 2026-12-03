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
SET email = $2, display_name = $3, updated_at = NOW()
WHERE id = $1 AND (email IS DISTINCT FROM $2 OR display_name IS DISTINCT FROM $3);

-- name: GetUserByID :one
SELECT id, email, display_name, role
FROM users
WHERE id = $1;