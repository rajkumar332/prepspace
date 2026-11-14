package db

import (
	"context"

	"github.com/google/uuid"
)

const createAttachment = `
INSERT INTO attachments (tile_id, filename, original_name, mime_type, size_bytes)
VALUES ($1, $2, $3, $4, $5)
RETURNING id, tile_id, filename, original_name, mime_type, size_bytes, created_at
`

func (q *Queries) CreateAttachment(ctx context.Context, tileID uuid.UUID, filename, originalName, mimeType string, sizeBytes int64) (Attachment, error) {
	row := q.pool.QueryRow(ctx, createAttachment, tileID, filename, originalName, mimeType, sizeBytes)
	var a Attachment
	err := row.Scan(&a.ID, &a.TileID, &a.Filename, &a.OriginalName, &a.MimeType, &a.SizeBytes, &a.CreatedAt)
	return a, err
}

const getAttachment = `
SELECT id, tile_id, filename, original_name, mime_type, size_bytes, created_at
FROM attachments WHERE id = $1 AND tile_id = $2
`

func (q *Queries) GetAttachment(ctx context.Context, id, tileID uuid.UUID) (Attachment, error) {
	row := q.pool.QueryRow(ctx, getAttachment, id, tileID)
	var a Attachment
	err := row.Scan(&a.ID, &a.TileID, &a.Filename, &a.OriginalName, &a.MimeType, &a.SizeBytes, &a.CreatedAt)
	return a, err
}

const listAttachmentsByTile = `
SELECT id, tile_id, filename, original_name, mime_type, size_bytes, created_at
FROM attachments WHERE tile_id = $1
ORDER BY created_at DESC
`

func (q *Queries) ListAttachmentsByTile(ctx context.Context, tileID uuid.UUID) ([]Attachment, error) {
	rows, err := q.pool.Query(ctx, listAttachmentsByTile, tileID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var attachments []Attachment
	for rows.Next() {
		var a Attachment
		if err := rows.Scan(&a.ID, &a.TileID, &a.Filename, &a.OriginalName, &a.MimeType, &a.SizeBytes, &a.CreatedAt); err != nil {
			return nil, err
		}
		attachments = append(attachments, a)
	}
	return attachments, rows.Err()
}

const deleteAttachment = `DELETE FROM attachments WHERE id = $1 AND tile_id = $2`

func (q *Queries) DeleteAttachment(ctx context.Context, id, tileID uuid.UUID) error {
	result, err := q.pool.Exec(ctx, deleteAttachment, id, tileID)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
