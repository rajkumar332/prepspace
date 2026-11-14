package db

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

const createTask = `
INSERT INTO tasks (tile_id, title, description, priority, due_date)
VALUES ($1, $2, $3, $4, $5)
RETURNING id, tile_id, title, description, done, priority, due_date, created_at, updated_at
`

func (q *Queries) CreateTask(ctx context.Context, tileID uuid.UUID, title, description string, priority TaskPriority, dueDate *time.Time) (Task, error) {
	var pgDue pgtype.Date
	if dueDate != nil {
		pgDue = pgtype.Date{Time: *dueDate, Valid: true}
	}
	row := q.pool.QueryRow(ctx, createTask, tileID, title, description, priority, pgDue)
	return scanTask(row)
}

const getTask = `
SELECT id, tile_id, title, description, done, priority, due_date, created_at, updated_at
FROM tasks WHERE id = $1 AND tile_id = $2
`

func (q *Queries) GetTask(ctx context.Context, id, tileID uuid.UUID) (Task, error) {
	row := q.pool.QueryRow(ctx, getTask, id, tileID)
	return scanTask(row)
}

const listTasksByTile = `
SELECT id, tile_id, title, description, done, priority, due_date, created_at, updated_at
FROM tasks WHERE tile_id = $1
ORDER BY done ASC, priority DESC, created_at DESC
`

func (q *Queries) ListTasksByTile(ctx context.Context, tileID uuid.UUID) ([]Task, error) {
	rows, err := q.pool.Query(ctx, listTasksByTile, tileID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var tasks []Task
	for rows.Next() {
		var t Task
		var pgDue pgtype.Date
		if err := rows.Scan(&t.ID, &t.TileID, &t.Title, &t.Description, &t.Done, &t.Priority, &pgDue, &t.CreatedAt, &t.UpdatedAt); err != nil {
			return nil, err
		}
		if pgDue.Valid {
			d := pgDue.Time
			t.DueDate = &d
		}
		tasks = append(tasks, t)
	}
	return tasks, rows.Err()
}

const updateTask = `
UPDATE tasks SET title = $1, description = $2, priority = $3, due_date = $4, updated_at = NOW()
WHERE id = $5 AND tile_id = $6
RETURNING id, tile_id, title, description, done, priority, due_date, created_at, updated_at
`

func (q *Queries) UpdateTask(ctx context.Context, title, description string, priority TaskPriority, dueDate *time.Time, id, tileID uuid.UUID) (Task, error) {
	var pgDue pgtype.Date
	if dueDate != nil {
		pgDue = pgtype.Date{Time: *dueDate, Valid: true}
	}
	row := q.pool.QueryRow(ctx, updateTask, title, description, priority, pgDue, id, tileID)
	return scanTask(row)
}

const toggleTask = `
UPDATE tasks SET done = NOT done, updated_at = NOW()
WHERE id = $1 AND tile_id = $2
RETURNING id, tile_id, title, description, done, priority, due_date, created_at, updated_at
`

func (q *Queries) ToggleTask(ctx context.Context, id, tileID uuid.UUID) (Task, error) {
	row := q.pool.QueryRow(ctx, toggleTask, id, tileID)
	return scanTask(row)
}

const deleteTask = `DELETE FROM tasks WHERE id = $1 AND tile_id = $2`

func (q *Queries) DeleteTask(ctx context.Context, id, tileID uuid.UUID) error {
	result, err := q.pool.Exec(ctx, deleteTask, id, tileID)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

type taskScanner interface {
	Scan(dest ...any) error
}

func scanTask(row taskScanner) (Task, error) {
	var t Task
	var pgDue pgtype.Date
	err := row.Scan(&t.ID, &t.TileID, &t.Title, &t.Description, &t.Done, &t.Priority, &pgDue, &t.CreatedAt, &t.UpdatedAt)
	if err != nil {
		return t, err
	}
	if pgDue.Valid {
		d := pgDue.Time
		t.DueDate = &d
	}
	return t, nil
}
