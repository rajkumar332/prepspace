package db

import (
	"context"

	"github.com/google/uuid"
)

const createSection = `
INSERT INTO sections (workspace_id, name, position)
VALUES ($1, $2, COALESCE((SELECT MAX(position) FROM sections WHERE workspace_id = $1), 0) + 1000)
RETURNING id, workspace_id, name, position, collapsed, created_at, updated_at
`

func (q *Queries) CreateSection(ctx context.Context, workspaceID uuid.UUID, name string) (Section, error) {
	row := q.pool.QueryRow(ctx, createSection, workspaceID, name)
	var s Section
	err := row.Scan(&s.ID, &s.WorkspaceID, &s.Name, &s.Position, &s.Collapsed, &s.CreatedAt, &s.UpdatedAt)
	return s, err
}

const listSectionsByWorkspace = `
SELECT id, workspace_id, name, position, collapsed, created_at, updated_at
FROM sections WHERE workspace_id = $1 ORDER BY position ASC
`

func (q *Queries) ListSectionsByWorkspace(ctx context.Context, workspaceID uuid.UUID) ([]Section, error) {
	rows, err := q.pool.Query(ctx, listSectionsByWorkspace, workspaceID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var sections []Section
	for rows.Next() {
		var s Section
		if err := rows.Scan(&s.ID, &s.WorkspaceID, &s.Name, &s.Position, &s.Collapsed, &s.CreatedAt, &s.UpdatedAt); err != nil {
			return nil, err
		}
		sections = append(sections, s)
	}
	return sections, rows.Err()
}

const getSection = `
SELECT id, workspace_id, name, position, collapsed, created_at, updated_at
FROM sections WHERE id = $1
`

func (q *Queries) GetSection(ctx context.Context, id uuid.UUID) (Section, error) {
	row := q.pool.QueryRow(ctx, getSection, id)
	var s Section
	err := row.Scan(&s.ID, &s.WorkspaceID, &s.Name, &s.Position, &s.Collapsed, &s.CreatedAt, &s.UpdatedAt)
	return s, err
}

const updateSection = `
UPDATE sections SET name = $1, collapsed = $2, updated_at = NOW()
WHERE id = $3 AND workspace_id = $4
RETURNING id, workspace_id, name, position, collapsed, created_at, updated_at
`

func (q *Queries) UpdateSection(ctx context.Context, name string, collapsed bool, id, workspaceID uuid.UUID) (Section, error) {
	row := q.pool.QueryRow(ctx, updateSection, name, collapsed, id, workspaceID)
	var s Section
	err := row.Scan(&s.ID, &s.WorkspaceID, &s.Name, &s.Position, &s.Collapsed, &s.CreatedAt, &s.UpdatedAt)
	return s, err
}

const updateSectionPosition = `UPDATE sections SET position = $1, updated_at = NOW() WHERE id = $2 AND workspace_id = $3`

func (q *Queries) UpdateSectionPosition(ctx context.Context, position float64, id, workspaceID uuid.UUID) error {
	_, err := q.pool.Exec(ctx, updateSectionPosition, position, id, workspaceID)
	return err
}

const deleteSection = `DELETE FROM sections WHERE id = $1 AND workspace_id = $2`

func (q *Queries) DeleteSection(ctx context.Context, id, workspaceID uuid.UUID) error {
	result, err := q.pool.Exec(ctx, deleteSection, id, workspaceID)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
