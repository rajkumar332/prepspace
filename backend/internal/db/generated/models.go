package db

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID           uuid.UUID
	Email        string
	PasswordHash string
	DisplayName  string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type Session struct {
	ID        uuid.UUID
	UserID    uuid.UUID
	CreatedAt time.Time
	ExpiresAt time.Time
}

type Workspace struct {
	ID          uuid.UUID
	UserID      uuid.UUID
	Name        string
	Description string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type TileClassification string

const (
	TileClassificationGeneral  TileClassification = "general"
	TileClassificationCoding   TileClassification = "coding"
	TileClassificationResource TileClassification = "resource"
	TileClassificationRevision TileClassification = "revision"
	TileClassificationProject  TileClassification = "project"
)

type TileStatus string

const (
	TileStatusNotStarted    TileStatus = "not_started"
	TileStatusInProgress    TileStatus = "in_progress"
	TileStatusCompleted     TileStatus = "completed"
	TileStatusNeedsRevision TileStatus = "needs_revision"
)

type Section struct {
	ID          uuid.UUID
	WorkspaceID uuid.UUID
	Name        string
	Position    float64
	Collapsed   bool
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type Tile struct {
	ID             uuid.UUID
	WorkspaceID    uuid.UUID
	SectionID      *uuid.UUID
	Title          string
	Description    string
	Classification TileClassification
	Status         TileStatus
	Position       float64
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

type Note struct {
	ID        uuid.UUID
	TileID    uuid.UUID
	Title     string
	Content   string
	Pinned    bool
	CreatedAt time.Time
	UpdatedAt time.Time
}

type TileReference struct {
	ID          uuid.UUID
	TileID      uuid.UUID
	URL         string
	Title       string
	Description string
	Source      string
	Important   bool
	Reviewed    bool
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type TaskPriority string

const (
	TaskPriorityLow    TaskPriority = "low"
	TaskPriorityMedium TaskPriority = "medium"
	TaskPriorityHigh   TaskPriority = "high"
)

type Task struct {
	ID          uuid.UUID
	TileID      uuid.UUID
	Title       string
	Description string
	Done        bool
	Priority    TaskPriority
	DueDate     *time.Time
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type CodingDifficulty string

const (
	CodingDifficultyEasy   CodingDifficulty = "easy"
	CodingDifficultyMedium CodingDifficulty = "medium"
	CodingDifficultyHard   CodingDifficulty = "hard"
)

type CodingStatus string

const (
	CodingStatusNotStarted    CodingStatus = "not_started"
	CodingStatusInProgress    CodingStatus = "in_progress"
	CodingStatusSolved        CodingStatus = "solved"
	CodingStatusNeedsRevision CodingStatus = "needs_revision"
)

type CodingQuestion struct {
	ID              uuid.UUID
	TileID          uuid.UUID
	Title           string
	Problem         string
	Solution        string
	Difficulty      CodingDifficulty
	Status          CodingStatus
	Language        string
	Source          string
	Tags            []string
	TimeComplexity  string
	SpaceComplexity string
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

type TestCase struct {
	ID             uuid.UUID
	QuestionID     uuid.UUID
	Input          string
	ExpectedOutput string
	CreatedAt      time.Time
}

type Attachment struct {
	ID           uuid.UUID
	TileID       uuid.UUID
	Filename     string
	OriginalName string
	MimeType     string
	SizeBytes    int64
	CreatedAt    time.Time
}
