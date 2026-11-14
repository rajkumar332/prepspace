package db

import (
	"context"
	"time"

	"github.com/google/uuid"
)

const createUser = `
INSERT INTO users (email, password_hash, display_name)
VALUES ($1, $2, $3)
RETURNING id, email, password_hash, display_name, created_at, updated_at
`

func (q *Queries) CreateUser(ctx context.Context, email, passwordHash, displayName string) (User, error) {
	row := q.pool.QueryRow(ctx, createUser, email, passwordHash, displayName)
	var u User
	err := row.Scan(&u.ID, &u.Email, &u.PasswordHash, &u.DisplayName, &u.CreatedAt, &u.UpdatedAt)
	return u, err
}

const getUserByEmail = `
SELECT id, email, password_hash, display_name, created_at, updated_at
FROM users
WHERE email = $1
`

func (q *Queries) GetUserByEmail(ctx context.Context, email string) (User, error) {
	row := q.pool.QueryRow(ctx, getUserByEmail, email)
	var u User
	err := row.Scan(&u.ID, &u.Email, &u.PasswordHash, &u.DisplayName, &u.CreatedAt, &u.UpdatedAt)
	return u, err
}

const createSession = `
INSERT INTO sessions (user_id)
VALUES ($1)
RETURNING id, user_id, created_at, expires_at
`

func (q *Queries) CreateSession(ctx context.Context, userID uuid.UUID) (Session, error) {
	row := q.pool.QueryRow(ctx, createSession, userID)
	var s Session
	err := row.Scan(&s.ID, &s.UserID, &s.CreatedAt, &s.ExpiresAt)
	return s, err
}

const getSessionByID = `
SELECT id, user_id, created_at, expires_at
FROM sessions
WHERE id = $1 AND expires_at > $2
`

func (q *Queries) GetSessionByID(ctx context.Context, id uuid.UUID) (Session, error) {
	row := q.pool.QueryRow(ctx, getSessionByID, id, time.Now())
	var s Session
	err := row.Scan(&s.ID, &s.UserID, &s.CreatedAt, &s.ExpiresAt)
	return s, err
}

const deleteSession = `DELETE FROM sessions WHERE id = $1`

func (q *Queries) DeleteSession(ctx context.Context, id uuid.UUID) error {
	_, err := q.pool.Exec(ctx, deleteSession, id)
	return err
}

const getUserByID = `
SELECT id, email, password_hash, display_name, created_at, updated_at
FROM users
WHERE id = $1
`

func (q *Queries) GetUserByID(ctx context.Context, id uuid.UUID) (User, error) {
	row := q.pool.QueryRow(ctx, getUserByID, id)
	var u User
	err := row.Scan(&u.ID, &u.Email, &u.PasswordHash, &u.DisplayName, &u.CreatedAt, &u.UpdatedAt)
	return u, err
}
