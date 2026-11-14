package db

import (
	"context"

	"github.com/google/uuid"
)

const createCodingQuestion = `
INSERT INTO coding_questions (tile_id, title, problem, solution, difficulty, language, source, tags, time_complexity, space_complexity)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
RETURNING id, tile_id, title, problem, solution, difficulty, status, language, source, tags, time_complexity, space_complexity, created_at, updated_at
`

func (q *Queries) CreateCodingQuestion(ctx context.Context, tileID uuid.UUID, title, problem, solution string, difficulty CodingDifficulty, language, source string, tags []string, timeComplexity, spaceComplexity string) (CodingQuestion, error) {
	if tags == nil {
		tags = []string{}
	}
	row := q.pool.QueryRow(ctx, createCodingQuestion, tileID, title, problem, solution, difficulty, language, source, tags, timeComplexity, spaceComplexity)
	return scanCodingQuestion(row)
}

const getCodingQuestion = `
SELECT id, tile_id, title, problem, solution, difficulty, status, language, source, tags, time_complexity, space_complexity, created_at, updated_at
FROM coding_questions WHERE id = $1 AND tile_id = $2
`

func (q *Queries) GetCodingQuestion(ctx context.Context, id, tileID uuid.UUID) (CodingQuestion, error) {
	row := q.pool.QueryRow(ctx, getCodingQuestion, id, tileID)
	return scanCodingQuestion(row)
}

const listCodingQuestionsByTile = `
SELECT id, tile_id, title, problem, solution, difficulty, status, language, source, tags, time_complexity, space_complexity, created_at, updated_at
FROM coding_questions WHERE tile_id = $1
ORDER BY created_at DESC
`

func (q *Queries) ListCodingQuestionsByTile(ctx context.Context, tileID uuid.UUID) ([]CodingQuestion, error) {
	rows, err := q.pool.Query(ctx, listCodingQuestionsByTile, tileID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var questions []CodingQuestion
	for rows.Next() {
		var cq CodingQuestion
		if err := rows.Scan(&cq.ID, &cq.TileID, &cq.Title, &cq.Problem, &cq.Solution, &cq.Difficulty, &cq.Status, &cq.Language, &cq.Source, &cq.Tags, &cq.TimeComplexity, &cq.SpaceComplexity, &cq.CreatedAt, &cq.UpdatedAt); err != nil {
			return nil, err
		}
		questions = append(questions, cq)
	}
	return questions, rows.Err()
}

const updateCodingQuestion = `
UPDATE coding_questions
SET title = $1, problem = $2, solution = $3, difficulty = $4, status = $5, language = $6, source = $7, tags = $8, time_complexity = $9, space_complexity = $10, updated_at = NOW()
WHERE id = $11 AND tile_id = $12
RETURNING id, tile_id, title, problem, solution, difficulty, status, language, source, tags, time_complexity, space_complexity, created_at, updated_at
`

func (q *Queries) UpdateCodingQuestion(ctx context.Context, title, problem, solution string, difficulty CodingDifficulty, status CodingStatus, language, source string, tags []string, timeComplexity, spaceComplexity string, id, tileID uuid.UUID) (CodingQuestion, error) {
	if tags == nil {
		tags = []string{}
	}
	row := q.pool.QueryRow(ctx, updateCodingQuestion, title, problem, solution, difficulty, status, language, source, tags, timeComplexity, spaceComplexity, id, tileID)
	return scanCodingQuestion(row)
}

const deleteCodingQuestion = `DELETE FROM coding_questions WHERE id = $1 AND tile_id = $2`

func (q *Queries) DeleteCodingQuestion(ctx context.Context, id, tileID uuid.UUID) error {
	result, err := q.pool.Exec(ctx, deleteCodingQuestion, id, tileID)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

type codingScanner interface {
	Scan(dest ...any) error
}

func scanCodingQuestion(row codingScanner) (CodingQuestion, error) {
	var cq CodingQuestion
	err := row.Scan(&cq.ID, &cq.TileID, &cq.Title, &cq.Problem, &cq.Solution, &cq.Difficulty, &cq.Status, &cq.Language, &cq.Source, &cq.Tags, &cq.TimeComplexity, &cq.SpaceComplexity, &cq.CreatedAt, &cq.UpdatedAt)
	return cq, err
}

// Test Cases

const createTestCase = `
INSERT INTO test_cases (question_id, input, expected_output)
VALUES ($1, $2, $3)
RETURNING id, question_id, input, expected_output, created_at
`

func (q *Queries) CreateTestCase(ctx context.Context, questionID uuid.UUID, input, expectedOutput string) (TestCase, error) {
	row := q.pool.QueryRow(ctx, createTestCase, questionID, input, expectedOutput)
	var tc TestCase
	err := row.Scan(&tc.ID, &tc.QuestionID, &tc.Input, &tc.ExpectedOutput, &tc.CreatedAt)
	return tc, err
}

const listTestCasesByQuestion = `
SELECT id, question_id, input, expected_output, created_at
FROM test_cases WHERE question_id = $1
ORDER BY created_at ASC
`

func (q *Queries) ListTestCasesByQuestion(ctx context.Context, questionID uuid.UUID) ([]TestCase, error) {
	rows, err := q.pool.Query(ctx, listTestCasesByQuestion, questionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var cases []TestCase
	for rows.Next() {
		var tc TestCase
		if err := rows.Scan(&tc.ID, &tc.QuestionID, &tc.Input, &tc.ExpectedOutput, &tc.CreatedAt); err != nil {
			return nil, err
		}
		cases = append(cases, tc)
	}
	return cases, rows.Err()
}

const deleteTestCase = `DELETE FROM test_cases WHERE id = $1 AND question_id = $2`

func (q *Queries) DeleteTestCase(ctx context.Context, id, questionID uuid.UUID) error {
	result, err := q.pool.Exec(ctx, deleteTestCase, id, questionID)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
