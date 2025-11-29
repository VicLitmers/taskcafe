-- Enhance existing team table with soft delete and missing fields
ALTER TABLE team ADD COLUMN IF NOT EXISTS deleted_at timestamptz DEFAULT NULL;

-- Add index for soft delete filtering
CREATE INDEX IF NOT EXISTS idx_team_deleted_at ON team(deleted_at) WHERE deleted_at IS NULL;

-- Team invites table for invite flow
CREATE TABLE IF NOT EXISTS team_invite (
  team_invite_id uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
  team_id uuid NOT NULL REFERENCES team(team_id) ON DELETE CASCADE,
  email text NOT NULL,
  invited_by uuid NOT NULL REFERENCES user_account(user_id) ON DELETE CASCADE,
  invited_at timestamptz NOT NULL DEFAULT NOW(),
  expires_at timestamptz NOT NULL,
  accepted_at timestamptz DEFAULT NULL,
  UNIQUE(team_id, email)
);

CREATE INDEX idx_team_invite_email ON team_invite(email);
CREATE INDEX idx_team_invite_team_id ON team_invite(team_id);
CREATE INDEX idx_team_invite_expires_at ON team_invite(expires_at);

-- Team activity log table
CREATE TABLE team_activity (
  activity_id uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
  team_id uuid NOT NULL REFERENCES team(team_id) ON DELETE CASCADE,
  user_id uuid REFERENCES user_account(user_id) ON DELETE SET NULL,
  activity_type text NOT NULL, -- 'member_joined', 'member_left', 'member_kicked', 'role_changed', 'project_created', etc.
  target_user_id uuid REFERENCES user_account(user_id) ON DELETE SET NULL,
  metadata jsonb DEFAULT '{}',
  created_at timestamptz NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_team_activity_team_id ON team_activity(team_id, created_at DESC);
CREATE INDEX idx_team_activity_created_at ON team_activity(created_at DESC);

