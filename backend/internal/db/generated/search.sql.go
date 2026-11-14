package db

import (
	"context"

	"github.com/google/uuid"
)

type SearchResultType string

const (
	SearchResultTypeWorkspace SearchResultType = "workspace"
	SearchResultTypeTile      SearchResultType = "tile"
	SearchResultTypeNote      SearchResultType = "note"
)

type SearchResult struct {
	Type        SearchResultType
	ID          uuid.UUID
	WorkspaceID uuid.UUID
	TileID      *uuid.UUID
	Title       string
	Excerpt     string
}

const searchAll = `
SELECT 'workspace'::text as type, id, id as workspace_id, NULL::uuid as tile_id,
       name as title, description as excerpt
FROM workspaces
WHERE user_id = $1 AND search_vector @@ plainto_tsquery('english', $2)
UNION ALL
SELECT 'tile'::text as type, t.id, t.workspace_id, NULL::uuid as tile_id,
       t.title, t.description as excerpt
FROM tiles t
JOIN workspaces w ON t.workspace_id = w.id
WHERE w.user_id = $1 AND t.search_vector @@ plainto_tsquery('english', $2)
UNION ALL
SELECT 'note'::text as type, n.id, t.workspace_id, t.id as tile_id,
       n.title, substring(n.content, 1, 200) as excerpt
FROM notes n
JOIN tiles t ON n.tile_id = t.id
JOIN workspaces w ON t.workspace_id = w.id
WHERE w.user_id = $1 AND n.search_vector @@ plainto_tsquery('english', $2)
LIMIT 50
`

func (q *Queries) SearchAll(ctx context.Context, userID uuid.UUID, query string) ([]SearchResult, error) {
	rows, err := q.pool.Query(ctx, searchAll, userID, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var results []SearchResult
	for rows.Next() {
		var r SearchResult
		var typeStr string
		var tileID *uuid.UUID
		if err := rows.Scan(&typeStr, &r.ID, &r.WorkspaceID, &tileID, &r.Title, &r.Excerpt); err != nil {
			return nil, err
		}
		r.Type = SearchResultType(typeStr)
		r.TileID = tileID
		results = append(results, r)
	}
	return results, rows.Err()
}
