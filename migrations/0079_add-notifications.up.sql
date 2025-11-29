-- Notifications table
CREATE TABLE IF NOT EXISTS notification (
  notification_id uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
  user_id uuid NOT NULL REFERENCES user_account(user_id) ON DELETE CASCADE,
  type text NOT NULL, -- 'comment', 'assigned', 'team_invite', 'role_changed', 'due_date_warning'
  title text NOT NULL,
  message text NOT NULL,
  link text, -- URL to related resource
  metadata jsonb DEFAULT '{}',
  read_at timestamptz DEFAULT NULL,
  created_at timestamptz NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_notification_user_id ON notification(user_id, created_at DESC);
CREATE INDEX idx_notification_read_at ON notification(user_id, read_at) WHERE read_at IS NULL;
CREATE INDEX idx_notification_created_at ON notification(created_at DESC);

