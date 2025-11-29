-- name: CreatePasswordResetToken :one
INSERT INTO password_reset_token (user_id, created_at, expires_at) 
VALUES ($1, $2, $3) 
RETURNING *;

-- name: GetPasswordResetTokenByID :one
SELECT * FROM password_reset_token WHERE reset_token_id = $1;

-- name: DeletePasswordResetToken :exec
DELETE FROM password_reset_token WHERE reset_token_id = $1;

-- name: DeleteExpiredPasswordResetTokens :exec
DELETE FROM password_reset_token WHERE expires_at <= NOW();

-- name: DeletePasswordResetTokensByUserID :exec
DELETE FROM password_reset_token WHERE user_id = $1;

