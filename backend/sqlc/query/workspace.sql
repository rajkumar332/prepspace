-- name: CreateWorkspace :one
INSERT INTO workspaces (user_id, name, description)
VALUES ($1, $2, $3)
RETURNING id, user_id, name, description, created_at, updated_at;

-- name: GetWorkspace :one
SELECT id, user_id, name, description, created_at, updated_at
FROM workspaces
WHERE id = $1 AND user_id = $2;

-- name: ListWorkspacesByUser :many
SELECT id, user_id, name, description, created_at, updated_at
FROM workspaces
WHERE user_id = $1
ORDER BY created_at DESC;

-- name: UpdateWorkspace :one
UPDATE workspaces
SET name = $1, description = $2, updated_at = NOW()
WHERE id = $3 AND user_id = $4
RETURNING id, user_id, name, description, created_at, updated_at;

-- name: DeleteWorkspace :exec
DELETE FROM workspaces WHERE id = $1 AND user_id = $2;
