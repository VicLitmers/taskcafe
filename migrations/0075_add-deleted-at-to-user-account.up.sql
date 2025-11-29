-- Add deleted_at column for soft delete functionality
ALTER TABLE user_account ADD COLUMN deleted_at timestamptz DEFAULT NULL;

-- Add index for filtering out deleted users
CREATE INDEX idx_user_account_deleted_at ON user_account(deleted_at) WHERE deleted_at IS NULL;

