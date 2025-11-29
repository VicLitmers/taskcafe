-- Add missing fields to project table
ALTER TABLE project ADD COLUMN IF NOT EXISTS description text DEFAULT '';
ALTER TABLE project ADD COLUMN IF NOT EXISTS deleted_at timestamptz DEFAULT NULL;
ALTER TABLE project ADD COLUMN IF NOT EXISTS archived_at timestamptz DEFAULT NULL;
ALTER TABLE project ADD COLUMN IF NOT EXISTS owner_id uuid REFERENCES user_account(user_id) ON DELETE SET NULL;

-- Add index for soft delete filtering
CREATE INDEX IF NOT EXISTS idx_project_deleted_at ON project(deleted_at) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_project_archived_at ON project(archived_at);

-- Project favorites table
CREATE TABLE IF NOT EXISTS project_favorite (
  favorite_id uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
  project_id uuid NOT NULL REFERENCES project(project_id) ON DELETE CASCADE,
  user_id uuid NOT NULL REFERENCES user_account(user_id) ON DELETE CASCADE,
  favorited_at timestamptz NOT NULL DEFAULT NOW(),
  UNIQUE(project_id, user_id)
);

CREATE INDEX idx_project_favorite_user_id ON project_favorite(user_id);
CREATE INDEX idx_project_favorite_project_id ON project_favorite(project_id);

