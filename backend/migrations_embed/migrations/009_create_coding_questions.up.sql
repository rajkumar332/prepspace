CREATE TYPE coding_difficulty AS ENUM ('easy', 'medium', 'hard');
CREATE TYPE coding_status AS ENUM ('not_started', 'in_progress', 'solved', 'needs_revision');

CREATE TABLE coding_questions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tile_id UUID NOT NULL REFERENCES tiles(id) ON DELETE CASCADE,
    title TEXT NOT NULL,
    problem TEXT NOT NULL DEFAULT '',
    solution TEXT NOT NULL DEFAULT '',
    difficulty coding_difficulty NOT NULL DEFAULT 'medium',
    status coding_status NOT NULL DEFAULT 'not_started',
    language TEXT NOT NULL DEFAULT 'go',
    source TEXT NOT NULL DEFAULT '',
    tags TEXT[] NOT NULL DEFAULT '{}',
    time_complexity TEXT NOT NULL DEFAULT '',
    space_complexity TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_coding_questions_tile_id ON coding_questions(tile_id);
