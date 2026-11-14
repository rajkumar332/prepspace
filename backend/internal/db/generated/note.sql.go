package db

import (
	"context"

	"github.com/google/uuid"
)

const createNote = `
INSERT INTO notes (tile_id, title, content)
VALUES ($1, $2, $3)
RETURNING id, tile_id, title, content, pinned, created_at, updated_at
`

func (q *Queries) CreateNote(ctx context.Context, tileID uuid.UUID, title, content string) (Note, error) {
	row := q.pool.QueryRow(ctx, createNote, tileID, title, content)
	var n Note
	err := row.Scan(&n.ID, &n.TileID, &n.Title, &n.Content, &n.Pinned, &n.CreatedAt, &n.UpdatedAt)
	return n, err
}

const getNote = `
SELECT id, tile_id, title, content, pinned, created_at, updated_at
FROM notes WHERE id = $1 AND tile_id = $2
`

func (q *Queries) GetNote(ctx context.Context, id, tileID uuid.UUID) (Note, error) {
	row := q.pool.QueryRow(ctx, getNote, id, tileID)
	var n Note
	err := row.Scan(&n.ID, &n.TileID, &n.Title, &n.Content, &n.Pinned, &n.CreatedAt, &n.UpdatedAt)
	return n, err
}

const listNotesByTile = `
SELECT id, tile_id, title, content, pinned, created_at, updated_at
FROM notes WHERE tile_id = $1
ORDER BY pinned DESC, updated_at DESC
`

func (q *Queries) ListNotesByTile(ctx context.Context, tileID uuid.UUID) ([]Note, error) {
	rows, err := q.pool.Query(ctx, listNotesByTile, tileID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var notes []Note
	for rows.Next() {
		var n Note
		if err := rows.Scan(&n.ID, &n.TileID, &n.Title, &n.Content, &n.Pinned, &n.CreatedAt, &n.UpdatedAt); err != nil {
			return nil, err
		}
		notes = append(notes, n)
	}
	return notes, rows.Err()
}

const updateNote = `
UPDATE notes SET title = $1, content = $2, updated_at = NOW()
WHERE id = $3 AND tile_id = $4
RETURNING id, tile_id, title, content, pinned, created_at, updated_at
`

func (q *Queries) UpdateNote(ctx context.Context, title, content string, id, tileID uuid.UUID) (Note, error) {
	row := q.pool.QueryRow(ctx, updateNote, title, content, id, tileID)
	var n Note
	err := row.Scan(&n.ID, &n.TileID, &n.Title, &n.Content, &n.Pinned, &n.CreatedAt, &n.UpdatedAt)
	return n, err
}

const toggleNotePin = `
UPDATE notes SET pinned = NOT pinned, updated_at = NOW()
WHERE id = $1 AND tile_id = $2
RETURNING id, tile_id, title, content, pinned, created_at, updated_at
`

func (q *Queries) ToggleNotePin(ctx context.Context, id, tileID uuid.UUID) (Note, error) {
	row := q.pool.QueryRow(ctx, toggleNotePin, id, tileID)
	var n Note
	err := row.Scan(&n.ID, &n.TileID, &n.Title, &n.Content, &n.Pinned, &n.CreatedAt, &n.UpdatedAt)
	return n, err
}

const deleteNote = `DELETE FROM notes WHERE id = $1 AND tile_id = $2`

func (q *Queries) DeleteNote(ctx context.Context, id, tileID uuid.UUID) error {
	result, err := q.pool.Exec(ctx, deleteNote, id, tileID)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
