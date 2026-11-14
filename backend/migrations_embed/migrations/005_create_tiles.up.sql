CREATE TYPE tile_classification AS ENUM ('general', 'coding', 'resource', 'revision', 'project');
CREATE TYPE tile_status AS ENUM ('not_started', 'in_progress', 'completed', 'needs_revision');

CREATE TABLE tiles (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    workspace_id UUID NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    section_id UUID REFERENCES sections(id) ON DELETE SET NULL,
    title TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    classification tile_classification NOT NULL DEFAULT 'general',
    status tile_status NOT NULL DEFAULT 'not_started',
    position FLOAT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_tiles_workspace_id ON tiles(workspace_id);
CREATE INDEX idx_tiles_section_id ON tiles(section_id);
