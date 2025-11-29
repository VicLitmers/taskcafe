-- Add priority and soft delete to task (issue) table
ALTER TABLE task ADD COLUMN IF NOT EXISTS priority text DEFAULT 'MEDIUM' CHECK (priority IN ('HIGH', 'MEDIUM', 'LOW'));
ALTER TABLE task ADD COLUMN IF NOT EXISTS deleted_at timestamptz DEFAULT NULL;
ALTER TABLE task ADD COLUMN IF NOT EXISTS created_by uuid REFERENCES user_account(user_id) ON DELETE SET NULL;
ALTER TABLE task ADD COLUMN IF NOT EXISTS updated_by uuid REFERENCES user_account(user_id) ON DELETE SET NULL;
ALTER TABLE task ADD COLUMN IF NOT EXISTS updated_at timestamptz DEFAULT NOW();

-- Add indexes
CREATE INDEX IF NOT EXISTS idx_task_deleted_at ON task(deleted_at) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_task_priority ON task(priority);
CREATE INDEX IF NOT EXISTS idx_task_created_by ON task(created_by);

-- Issue history table for tracking changes
CREATE TABLE IF NOT EXISTS task_history (
  history_id uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
  task_id uuid NOT NULL REFERENCES task(task_id) ON DELETE CASCADE,
  field_name text NOT NULL,
  old_value text,
  new_value text,
  changed_by uuid REFERENCES user_account(user_id) ON DELETE SET NULL,
  created_at timestamptz NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_task_history_task_id ON task_history(task_id, created_at DESC);
CREATE INDEX idx_task_history_created_at ON task_history(created_at DESC);

