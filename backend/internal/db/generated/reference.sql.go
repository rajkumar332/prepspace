package db

import (
	"context"

	"github.com/google/uuid"
)

const createReference = `
INSERT INTO tile_references (tile_id, url, title, description, source)
VALUES ($1, $2, $3, $4, $5)
RETURNING id, tile_id, url, title, description, source, important, reviewed, created_at, updated_at
`

func (q *Queries) CreateReference(ctx context.Context, tileID uuid.UUID, url, title, description, source string) (TileReference, error) {
	row := q.pool.QueryRow(ctx, createReference, tileID, url, title, description, source)
	var r TileReference
	err := row.Scan(&r.ID, &r.TileID, &r.URL, &r.Title, &r.Description, &r.Source, &r.Important, &r.Reviewed, &r.CreatedAt, &r.UpdatedAt)
	return r, err
}

const getReference = `
SELECT id, tile_id, url, title, description, source, important, reviewed, created_at, updated_at
FROM tile_references WHERE id = $1 AND tile_id = $2
`

func (q *Queries) GetReference(ctx context.Context, id, tileID uuid.UUID) (TileReference, error) {
	row := q.pool.QueryRow(ctx, getReference, id, tileID)
	var r TileReference
	err := row.Scan(&r.ID, &r.TileID, &r.URL, &r.Title, &r.Description, &r.Source, &r.Important, &r.Reviewed, &r.CreatedAt, &r.UpdatedAt)
	return r, err
}

const listReferencesByTile = `
SELECT id, tile_id, url, title, description, source, important, reviewed, created_at, updated_at
FROM tile_references WHERE tile_id = $1
ORDER BY important DESC, created_at DESC
`

func (q *Queries) ListReferencesByTile(ctx context.Context, tileID uuid.UUID) ([]TileReference, error) {
	rows, err := q.pool.Query(ctx, listReferencesByTile, tileID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var refs []TileReference
	for rows.Next() {
		var r TileReference
		if err := rows.Scan(&r.ID, &r.TileID, &r.URL, &r.Title, &r.Description, &r.Source, &r.Important, &r.Reviewed, &r.CreatedAt, &r.UpdatedAt); err != nil {
			return nil, err
		}
		refs = append(refs, r)
	}
	return refs, rows.Err()
}

const updateReference = `
UPDATE tile_references
SET url = $1, title = $2, description = $3, source = $4, important = $5, reviewed = $6, updated_at = NOW()
WHERE id = $7 AND tile_id = $8
RETURNING id, tile_id, url, title, description, source, important, reviewed, created_at, updated_at
`

func (q *Queries) UpdateReference(ctx context.Context, url, title, description, source string, important, reviewed bool, id, tileID uuid.UUID) (TileReference, error) {
	row := q.pool.QueryRow(ctx, updateReference, url, title, description, source, important, reviewed, id, tileID)
	var r TileReference
	err := row.Scan(&r.ID, &r.TileID, &r.URL, &r.Title, &r.Description, &r.Source, &r.Important, &r.Reviewed, &r.CreatedAt, &r.UpdatedAt)
	return r, err
}

const deleteReference = `DELETE FROM tile_references WHERE id = $1 AND tile_id = $2`

func (q *Queries) DeleteReference(ctx context.Context, id, tileID uuid.UUID) error {
	result, err := q.pool.Exec(ctx, deleteReference, id, tileID)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
