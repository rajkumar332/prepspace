DROP INDEX IF EXISTS idx_workspaces_search;
ALTER TABLE workspaces DROP COLUMN IF EXISTS search_vector;
DROP INDEX IF EXISTS idx_tiles_search;
ALTER TABLE tiles DROP COLUMN IF EXISTS search_vector;
DROP INDEX IF EXISTS idx_notes_search;
ALTER TABLE notes DROP COLUMN IF EXISTS search_vector;
