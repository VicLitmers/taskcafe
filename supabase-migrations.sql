-- ============================================
-- Taskcafe Complete Database Schema for Supabase
-- ============================================
-- Run this entire file in Supabase SQL Editor to set up all tables at once
-- Or use the individual migration files in /migrations folder

-- Enable UUID extension
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- ============================================
-- 1. ROLES & ENUMS
-- ============================================

CREATE TABLE IF NOT EXISTS role (
  code text PRIMARY KEY,
  name text NOT NULL
);

INSERT INTO role (code, name) VALUES 
  ('owner', 'Owner'),
  ('admin', 'Admin'),
  ('member', 'Member')
ON CONFLICT (code) DO NOTHING;

-- ============================================
-- 2. USER ACCOUNTS
-- ============================================

CREATE TABLE IF NOT EXISTS user_account (
  user_id uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
  created_at timestamptz NOT NULL,
  email text NOT NULL UNIQUE,
  username text NOT NULL UNIQUE,
  password_hash text, -- Nullable for OAuth users
  profile_bg_color text NOT NULL DEFAULT '#7367F0',
  full_name text NOT NULL,
  initials text NOT NULL,
  profile_avatar_url text,
  role_code text NOT NULL REFERENCES role(code),
  bio text DEFAULT '',
  active boolean NOT NULL DEFAULT false,
  oauth_provider text, -- 'google', etc.
  oauth_id text,
  deleted_at timestamptz,
  UNIQUE(oauth_provider, oauth_id)
);

CREATE INDEX IF NOT EXISTS idx_user_account_deleted_at ON user_account(deleted_at) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_user_account_oauth ON user_account(oauth_provider, oauth_id) WHERE oauth_provider IS NOT NULL;

-- System user for automated actions
INSERT INTO user_account (user_id, created_at, email, username, password_hash, full_name, initials, role_code, active)
VALUES ('00000000-0000-0000-0000-000000000000', NOW(), 'system@taskcafe.com', 'system', '', 'System', 'SYS', 'admin', true)
ON CONFLICT (username) DO NOTHING;

-- ============================================
-- 3. AUTHENTICATION
-- ============================================

CREATE TABLE IF NOT EXISTS auth_token (
  token_id uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
  user_id uuid NOT NULL REFERENCES user_account(user_id) ON DELETE CASCADE,
  created_at timestamptz NOT NULL,
  expires_at timestamptz NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_auth_token_user_id ON auth_token(user_id);

CREATE TABLE IF NOT EXISTS password_reset_token (
  reset_token_id uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
  user_id uuid NOT NULL REFERENCES user_account(user_id) ON DELETE CASCADE,
  created_at timestamptz NOT NULL,
  expires_at timestamptz NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_password_reset_token_user_id ON password_reset_token(user_id);
CREATE INDEX IF NOT EXISTS idx_password_reset_token_expires_at ON password_reset_token(expires_at);

-- ============================================
-- 4. ORGANIZATIONS & TEAMS
-- ============================================

CREATE TABLE IF NOT EXISTS organization (
  organization_id uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
  created_at timestamptz NOT NULL,
  name text NOT NULL
);

CREATE TABLE IF NOT EXISTS team (
  team_id uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
  created_at timestamptz NOT NULL,
  name text NOT NULL,
  organization_id uuid NOT NULL REFERENCES organization(organization_id) ON DELETE CASCADE,
  deleted_at timestamptz
);

CREATE INDEX IF NOT EXISTS idx_team_deleted_at ON team(deleted_at) WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS team_member (
  team_member_id uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
  team_id uuid NOT NULL REFERENCES team(team_id) ON DELETE CASCADE,
  user_id uuid NOT NULL REFERENCES user_account(user_id) ON DELETE CASCADE,
  addeddate timestamptz NOT NULL,
  role_code text NOT NULL REFERENCES role(code),
  UNIQUE(team_id, user_id)
);

CREATE INDEX IF NOT EXISTS idx_team_member_team_id ON team_member(team_id);
CREATE INDEX IF NOT EXISTS idx_team_member_user_id ON team_member(user_id);

CREATE TABLE IF NOT EXISTS team_invite (
  team_invite_id uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
  team_id uuid NOT NULL REFERENCES team(team_id) ON DELETE CASCADE,
  email text NOT NULL,
  invited_by uuid NOT NULL REFERENCES user_account(user_id) ON DELETE CASCADE,
  invited_at timestamptz NOT NULL DEFAULT NOW(),
  expires_at timestamptz NOT NULL,
  accepted_at timestamptz,
  UNIQUE(team_id, email)
);

CREATE INDEX IF NOT EXISTS idx_team_invite_email ON team_invite(email);
CREATE INDEX IF NOT EXISTS idx_team_invite_team_id ON team_invite(team_id);

CREATE TABLE IF NOT EXISTS team_activity (
  activity_id uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
  team_id uuid NOT NULL REFERENCES team(team_id) ON DELETE CASCADE,
  user_id uuid REFERENCES user_account(user_id) ON DELETE SET NULL,
  activity_type text NOT NULL,
  target_user_id uuid REFERENCES user_account(user_id) ON DELETE SET NULL,
  metadata jsonb DEFAULT '{}',
  created_at timestamptz NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_team_activity_team_id ON team_activity(team_id, created_at DESC);

-- ============================================
-- 5. PROJECTS
-- ============================================

CREATE TABLE IF NOT EXISTS project (
  project_id uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
  team_id uuid NOT NULL REFERENCES team(team_id) ON DELETE CASCADE,
  created_at timestamptz NOT NULL,
  name text NOT NULL,
  short_id text NOT NULL,
  description text DEFAULT '',
  public_on timestamptz,
  deleted_at timestamptz,
  archived_at timestamptz,
  owner_id uuid REFERENCES user_account(user_id) ON DELETE SET NULL
);

CREATE INDEX IF NOT EXISTS idx_project_team_id ON project(team_id);
CREATE INDEX IF NOT EXISTS idx_project_deleted_at ON project(deleted_at) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_project_archived_at ON project(archived_at);

CREATE TABLE IF NOT EXISTS project_member (
  project_member_id uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
  project_id uuid NOT NULL REFERENCES project(project_id) ON DELETE CASCADE,
  user_id uuid NOT NULL REFERENCES user_account(user_id) ON DELETE CASCADE,
  added_at timestamptz NOT NULL,
  role_code text NOT NULL REFERENCES role(code),
  UNIQUE(project_id, user_id)
);

CREATE INDEX IF NOT EXISTS idx_project_member_project_id ON project_member(project_id);
CREATE INDEX IF NOT EXISTS idx_project_member_user_id ON project_member(user_id);

CREATE TABLE IF NOT EXISTS project_favorite (
  favorite_id uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
  project_id uuid NOT NULL REFERENCES project(project_id) ON DELETE CASCADE,
  user_id uuid NOT NULL REFERENCES user_account(user_id) ON DELETE CASCADE,
  favorited_at timestamptz NOT NULL DEFAULT NOW(),
  UNIQUE(project_id, user_id)
);

CREATE INDEX IF NOT EXISTS idx_project_favorite_user_id ON project_favorite(user_id);

-- ============================================
-- 6. TASK GROUPS (Columns/Lists)
-- ============================================

CREATE TABLE IF NOT EXISTS task_group (
  task_group_id uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
  project_id uuid NOT NULL REFERENCES project(project_id) ON DELETE CASCADE,
  created_at timestamptz NOT NULL,
  name text NOT NULL,
  position float8 NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_task_group_project_id ON task_group(project_id);

-- ============================================
-- 7. TASKS (Issues)
-- ============================================

CREATE TABLE IF NOT EXISTS task (
  task_id uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
  task_group_id uuid NOT NULL REFERENCES task_group(task_group_id) ON DELETE CASCADE,
  created_at timestamptz NOT NULL,
  name text NOT NULL,
  position float8 NOT NULL,
  description text,
  due_date timestamptz,
  complete boolean NOT NULL DEFAULT false,
  completed_at timestamptz,
  has_time boolean NOT NULL DEFAULT false,
  short_id text NOT NULL,
  priority text DEFAULT 'MEDIUM' CHECK (priority IN ('HIGH', 'MEDIUM', 'LOW')),
  deleted_at timestamptz,
  created_by uuid REFERENCES user_account(user_id) ON DELETE SET NULL,
  updated_by uuid REFERENCES user_account(user_id) ON DELETE SET NULL,
  updated_at timestamptz
);

CREATE INDEX IF NOT EXISTS idx_task_task_group_id ON task(task_group_id);
CREATE INDEX IF NOT EXISTS idx_task_deleted_at ON task(deleted_at) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_task_priority ON task(priority);
CREATE INDEX IF NOT EXISTS idx_task_created_by ON task(created_by);

CREATE TABLE IF NOT EXISTS task_assigned (
  task_assigned_id uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
  task_id uuid NOT NULL REFERENCES task(task_id) ON DELETE CASCADE,
  user_id uuid NOT NULL REFERENCES user_account(user_id) ON DELETE CASCADE,
  assigned_date timestamptz NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_task_assigned_task_id ON task_assigned(task_id);
CREATE INDEX IF NOT EXISTS idx_task_assigned_user_id ON task_assigned(user_id);

CREATE TABLE IF NOT EXISTS task_history (
  history_id uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
  task_id uuid NOT NULL REFERENCES task(task_id) ON DELETE CASCADE,
  field_name text NOT NULL,
  old_value text,
  new_value text,
  changed_by uuid REFERENCES user_account(user_id) ON DELETE SET NULL,
  created_at timestamptz NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_task_history_task_id ON task_history(task_id, created_at DESC);

-- ============================================
-- 8. LABELS
-- ============================================

CREATE TABLE IF NOT EXISTS label_color (
  label_color_id uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
  color_hex text NOT NULL,
  position float8 NOT NULL,
  name text NOT NULL
);

-- Insert default label colors
INSERT INTO label_color (label_color_id, color_hex, position, name) VALUES
  ('66d7df89-c44a-4bd5-8a83-75ced3a55886', '#7367F0', 1.0, 'Purple'),
  ('66d7df89-c44a-4bd5-8a83-75ced3a55887', '#FF6B9D', 2.0, 'Pink'),
  ('66d7df89-c44a-4bd5-8a83-75ced3a55888', '#00D4FF', 3.0, 'Cyan'),
  ('66d7df89-c44a-4bd5-8a83-75ced3a55889', '#28C76F', 4.0, 'Green'),
  ('66d7df89-c44a-4bd5-8a83-75ced3a55890', '#FF9F43', 5.0, 'Orange'),
  ('66d7df89-c44a-4bd5-8a83-75ced3a55891', '#EA5455', 6.0, 'Red')
ON CONFLICT (label_color_id) DO NOTHING;

CREATE TABLE IF NOT EXISTS project_label (
  project_label_id uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
  project_id uuid NOT NULL REFERENCES project(project_id) ON DELETE CASCADE,
  label_color_id uuid NOT NULL REFERENCES label_color(label_color_id),
  created_date timestamptz NOT NULL,
  name text
);

CREATE INDEX IF NOT EXISTS idx_project_label_project_id ON project_label(project_id);

CREATE TABLE IF NOT EXISTS task_label (
  task_label_id uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
  task_id uuid NOT NULL REFERENCES task(task_id) ON DELETE CASCADE,
  project_label_id uuid NOT NULL REFERENCES project_label(project_label_id) ON DELETE CASCADE,
  assigned_date timestamptz NOT NULL,
  UNIQUE(task_id, project_label_id)
);

CREATE INDEX IF NOT EXISTS idx_task_label_task_id ON task_label(task_id);

-- ============================================
-- 9. CHECKLISTS (Subtasks)
-- ============================================

CREATE TABLE IF NOT EXISTS task_checklist (
  task_checklist_id uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
  task_id uuid NOT NULL REFERENCES task(task_id) ON DELETE CASCADE,
  created_at timestamptz NOT NULL,
  name text NOT NULL,
  position float8 NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_task_checklist_task_id ON task_checklist(task_id);

CREATE TABLE IF NOT EXISTS task_checklist_item (
  task_checklist_item_id uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
  task_checklist_id uuid NOT NULL REFERENCES task_checklist(task_checklist_id) ON DELETE CASCADE,
  created_at timestamptz NOT NULL,
  complete boolean NOT NULL DEFAULT false,
  name text NOT NULL,
  position float8 NOT NULL,
  due_date timestamptz
);

CREATE INDEX IF NOT EXISTS idx_task_checklist_item_checklist_id ON task_checklist_item(task_checklist_id);

-- ============================================
-- 10. COMMENTS
-- ============================================

CREATE TABLE IF NOT EXISTS task_comment (
  task_comment_id uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
  task_id uuid NOT NULL REFERENCES task(task_id) ON DELETE CASCADE,
  created_at timestamptz NOT NULL,
  updated_at timestamptz,
  created_by uuid NOT NULL REFERENCES user_account(user_id) ON DELETE CASCADE,
  pinned boolean NOT NULL DEFAULT false,
  message text NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_task_comment_task_id ON task_comment(task_id);

-- ============================================
-- 11. NOTIFICATIONS
-- ============================================

CREATE TABLE IF NOT EXISTS notification (
  notification_id uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
  user_id uuid NOT NULL REFERENCES user_account(user_id) ON DELETE CASCADE,
  type text NOT NULL,
  title text NOT NULL,
  message text NOT NULL,
  link text,
  metadata jsonb DEFAULT '{}',
  read_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_notification_user_id ON notification(user_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_notification_read_at ON notification(user_id, read_at) WHERE read_at IS NULL;

-- ============================================
-- 12. ACTIVITY & WATCHERS
-- ============================================

CREATE TABLE IF NOT EXISTS task_activity_type (
  task_activity_type_id serial PRIMARY KEY,
  code text NOT NULL,
  template text NOT NULL
);

CREATE TABLE IF NOT EXISTS task_activity (
  task_activity_id uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
  active boolean NOT NULL DEFAULT true,
  task_id uuid NOT NULL REFERENCES task(task_id) ON DELETE CASCADE,
  created_at timestamptz NOT NULL,
  caused_by uuid REFERENCES user_account(user_id) ON DELETE SET NULL,
  activity_type_id integer NOT NULL REFERENCES task_activity_type(task_activity_type_id),
  data jsonb NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_task_activity_task_id ON task_activity(task_id);

CREATE TABLE IF NOT EXISTS task_watcher (
  task_watcher_id uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
  task_id uuid NOT NULL REFERENCES task(task_id) ON DELETE CASCADE,
  user_id uuid NOT NULL REFERENCES user_account(user_id) ON DELETE CASCADE,
  watched_at timestamptz NOT NULL,
  UNIQUE(task_id, user_id)
);

-- ============================================
-- 13. DUE DATE REMINDERS
-- ============================================

CREATE TABLE IF NOT EXISTS task_due_date_reminder_duration (
  code text PRIMARY KEY
);

CREATE TABLE IF NOT EXISTS task_due_date_reminder (
  due_date_reminder_id uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
  task_id uuid NOT NULL REFERENCES task(task_id) ON DELETE CASCADE,
  period integer NOT NULL,
  duration text NOT NULL REFERENCES task_due_date_reminder_duration(code),
  remind_at timestamptz NOT NULL
);

-- ============================================
-- DONE! Your Supabase database is ready.
-- ============================================
-- Next steps:
-- 1. Verify tables in Supabase Table Editor
-- 2. Configure Row Level Security (RLS) if needed
-- 3. Update taskcafe.toml with Supabase connection details
-- 4. Run taskcafe backend and test connection

