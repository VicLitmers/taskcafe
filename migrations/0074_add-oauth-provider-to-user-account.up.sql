-- Add oauth_provider column to user_account table
-- NULL means traditional email/password signup
-- 'google' means Google OAuth
ALTER TABLE user_account ADD COLUMN oauth_provider text DEFAULT NULL;

-- Make password_hash nullable for OAuth users
ALTER TABLE user_account ALTER COLUMN password_hash DROP NOT NULL;

-- Add oauth_id for storing external provider's user ID
ALTER TABLE user_account ADD COLUMN oauth_id text DEFAULT NULL;

-- Add unique constraint on oauth_provider + oauth_id combination
CREATE UNIQUE INDEX idx_user_account_oauth ON user_account(oauth_provider, oauth_id) WHERE oauth_provider IS NOT NULL;

