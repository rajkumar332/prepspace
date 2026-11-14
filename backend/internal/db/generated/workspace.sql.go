package db

import (
	"context"

	"github.com/google/uuid"
)

const createWorkspace = `
INSERT INTO workspaces (user_id, name, description)
VALUES ($1, $2, $3)
RETURNING id, user_id, name, description, created_at, updated_at
`

func (q *Queries) CreateWorkspace(ctx context.Context, userID uuid.UUID, name, description string) (Workspace, error) {
	row := q.pool.QueryRow(ctx, createWorkspace, userID, name, description)
	var w Workspace
	err := row.Scan(&w.ID, &w.UserID, &w.Name, &w.Description, &w.CreatedAt, &w.UpdatedAt)
	return w, err
}

const getWorkspace = `
SELECT id, user_id, name, description, created_at, updated_at
FROM workspaces
WHERE id = $1 AND user_id = $2
`

func (q *Queries) GetWorkspace(ctx context.Context, id, userID uuid.UUID) (Workspace, error) {
	row := q.pool.QueryRow(ctx, getWorkspace, id, userID)
	var w Workspace
	err := row.Scan(&w.ID, &w.UserID, &w.Name, &w.Description, &w.CreatedAt, &w.UpdatedAt)
	return w, err
}

const listWorkspacesByUser = `
SELECT id, user_id, name, description, created_at, updated_at
FROM workspaces
WHERE user_id = $1
ORDER BY created_at DESC
`

func (q *Queries) ListWorkspacesByUser(ctx context.Context, userID uuid.UUID) ([]Workspace, error) {
	rows, err := q.pool.Query(ctx, listWorkspacesByUser, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var workspaces []Workspace
	for rows.Next() {
		var w Workspace
		if err := rows.Scan(&w.ID, &w.UserID, &w.Name, &w.Description, &w.CreatedAt, &w.UpdatedAt); err != nil {
			return nil, err
		}
		workspaces = append(workspaces, w)
	}
	return workspaces, rows.Err()
}

const updateWorkspace = `
UPDATE workspaces
SET name = $1, description = $2, updated_at = NOW()
WHERE id = $3 AND user_id = $4
RETURNING id, user_id, name, description, created_at, updated_at
`

func (q *Queries) UpdateWorkspace(ctx context.Context, name, description string, id, userID uuid.UUID) (Workspace, error) {
	row := q.pool.QueryRow(ctx, updateWorkspace, name, description, id, userID)
	var w Workspace
	err := row.Scan(&w.ID, &w.UserID, &w.Name, &w.Description, &w.CreatedAt, &w.UpdatedAt)
	return w, err
}

const deleteWorkspace = `DELETE FROM workspaces WHERE id = $1 AND user_id = $2`

func (q *Queries) DeleteWorkspace(ctx context.Context, id, userID uuid.UUID) error {
	result, err := q.pool.Exec(ctx, deleteWorkspace, id, userID)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
