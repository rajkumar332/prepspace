package db

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type WorkspaceProgress struct {
	WorkspaceID    uuid.UUID
	WorkspaceName  string
	TotalTiles     int64
	CompletedTiles int64
	TotalTasks     int64
	CompletedTasks int64
	TotalCoding    int64
	SolvedCoding   int64
}

type RecentTile struct {
	ID            uuid.UUID
	WorkspaceID   uuid.UUID
	WorkspaceName string
	Title         string
	Status        TileStatus
	UpdatedAt     time.Time
}

const getWorkspaceProgress = `
SELECT w.id, w.name,
    COUNT(DISTINCT t.id) as total_tiles,
    COUNT(DISTINCT t.id) FILTER (WHERE t.status = 'completed') as completed_tiles,
    COUNT(DISTINCT tk.id) as total_tasks,
    COUNT(DISTINCT tk.id) FILTER (WHERE tk.done = true) as completed_tasks,
    COUNT(DISTINCT cq.id) as total_coding,
    COUNT(DISTINCT cq.id) FILTER (WHERE cq.status = 'solved') as solved_coding
FROM workspaces w
LEFT JOIN tiles t ON t.workspace_id = w.id
LEFT JOIN tasks tk ON tk.tile_id = t.id
LEFT JOIN coding_questions cq ON cq.tile_id = t.id
WHERE w.user_id = $1
GROUP BY w.id, w.name
ORDER BY w.name
`

func (q *Queries) GetWorkspaceProgress(ctx context.Context, userID uuid.UUID) ([]WorkspaceProgress, error) {
	rows, err := q.pool.Query(ctx, getWorkspaceProgress, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var results []WorkspaceProgress
	for rows.Next() {
		var p WorkspaceProgress
		if err := rows.Scan(&p.WorkspaceID, &p.WorkspaceName, &p.TotalTiles, &p.CompletedTiles, &p.TotalTasks, &p.CompletedTasks, &p.TotalCoding, &p.SolvedCoding); err != nil {
			return nil, err
		}
		results = append(results, p)
	}
	return results, rows.Err()
}

const getRecentTiles = `
SELECT t.id, t.workspace_id, w.name as workspace_name, t.title, t.status, t.updated_at
FROM tiles t
JOIN workspaces w ON t.workspace_id = w.id
WHERE w.user_id = $1
ORDER BY t.updated_at DESC
LIMIT 10
`

func (q *Queries) GetRecentTiles(ctx context.Context, userID uuid.UUID) ([]RecentTile, error) {
	rows, err := q.pool.Query(ctx, getRecentTiles, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var results []RecentTile
	for rows.Next() {
		var r RecentTile
		if err := rows.Scan(&r.ID, &r.WorkspaceID, &r.WorkspaceName, &r.Title, &r.Status, &r.UpdatedAt); err != nil {
			return nil, err
		}
		results = append(results, r)
	}
	return results, rows.Err()
}
