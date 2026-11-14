package db

import (
	"context"

	"github.com/google/uuid"
)

const createTile = `
INSERT INTO tiles (workspace_id, section_id, title, description, classification, position)
VALUES ($1, $2, $3, $4, $5,
  COALESCE((SELECT MAX(position) FROM tiles WHERE workspace_id = $1 AND section_id IS NOT DISTINCT FROM $2), 0) + 1000)
RETURNING id, workspace_id, section_id, title, description, classification, status, position, created_at, updated_at
`

func (q *Queries) CreateTile(ctx context.Context, workspaceID uuid.UUID, sectionID *uuid.UUID, title, description string, classification TileClassification) (Tile, error) {
	row := q.pool.QueryRow(ctx, createTile, workspaceID, sectionID, title, description, classification)
	var t Tile
	err := row.Scan(&t.ID, &t.WorkspaceID, &t.SectionID, &t.Title, &t.Description, &t.Classification, &t.Status, &t.Position, &t.CreatedAt, &t.UpdatedAt)
	return t, err
}

const listTilesByWorkspace = `
SELECT id, workspace_id, section_id, title, description, classification, status, position, created_at, updated_at
FROM tiles WHERE workspace_id = $1 ORDER BY position ASC
`

func (q *Queries) ListTilesByWorkspace(ctx context.Context, workspaceID uuid.UUID) ([]Tile, error) {
	rows, err := q.pool.Query(ctx, listTilesByWorkspace, workspaceID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var tiles []Tile
	for rows.Next() {
		var t Tile
		if err := rows.Scan(&t.ID, &t.WorkspaceID, &t.SectionID, &t.Title, &t.Description, &t.Classification, &t.Status, &t.Position, &t.CreatedAt, &t.UpdatedAt); err != nil {
			return nil, err
		}
		tiles = append(tiles, t)
	}
	return tiles, rows.Err()
}

const getTile = `
SELECT id, workspace_id, section_id, title, description, classification, status, position, created_at, updated_at
FROM tiles WHERE id = $1 AND workspace_id = $2
`

func (q *Queries) GetTile(ctx context.Context, id, workspaceID uuid.UUID) (Tile, error) {
	row := q.pool.QueryRow(ctx, getTile, id, workspaceID)
	var t Tile
	err := row.Scan(&t.ID, &t.WorkspaceID, &t.SectionID, &t.Title, &t.Description, &t.Classification, &t.Status, &t.Position, &t.CreatedAt, &t.UpdatedAt)
	return t, err
}

const updateTile = `
UPDATE tiles SET title = $1, description = $2, classification = $3, status = $4, updated_at = NOW()
WHERE id = $5 AND workspace_id = $6
RETURNING id, workspace_id, section_id, title, description, classification, status, position, created_at, updated_at
`

func (q *Queries) UpdateTile(ctx context.Context, title, description string, classification TileClassification, status TileStatus, id, workspaceID uuid.UUID) (Tile, error) {
	row := q.pool.QueryRow(ctx, updateTile, title, description, classification, status, id, workspaceID)
	var t Tile
	err := row.Scan(&t.ID, &t.WorkspaceID, &t.SectionID, &t.Title, &t.Description, &t.Classification, &t.Status, &t.Position, &t.CreatedAt, &t.UpdatedAt)
	return t, err
}

const moveTile = `
UPDATE tiles SET section_id = $1, position = $2, updated_at = NOW()
WHERE id = $3 AND workspace_id = $4
`

func (q *Queries) MoveTile(ctx context.Context, sectionID *uuid.UUID, position float64, id, workspaceID uuid.UUID) error {
	_, err := q.pool.Exec(ctx, moveTile, sectionID, position, id, workspaceID)
	return err
}

const deleteTile = `DELETE FROM tiles WHERE id = $1 AND workspace_id = $2`

func (q *Queries) DeleteTile(ctx context.Context, id, workspaceID uuid.UUID) error {
	result, err := q.pool.Exec(ctx, deleteTile, id, workspaceID)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
