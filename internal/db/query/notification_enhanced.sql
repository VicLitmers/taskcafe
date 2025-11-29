-- name: CreateNotification :one
INSERT INTO notification (user_id, type, title, message, link, metadata, created_at)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING *;

-- name: GetUserNotifications :many
SELECT * FROM notification 
WHERE user_id = $1 
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;

-- name: GetUnreadNotifications :many
SELECT * FROM notification 
WHERE user_id = $1 AND read_at IS NULL 
ORDER BY created_at DESC;

-- name: CountUnreadNotifications :one
SELECT COUNT(*) FROM notification 
WHERE user_id = $1 AND read_at IS NULL;

-- name: MarkNotificationAsRead :one
UPDATE notification SET read_at = $2 
WHERE notification_id = $1 
RETURNING *;

-- name: MarkAllNotificationsAsRead :exec
UPDATE notification SET read_at = $2 
WHERE user_id = $1 AND read_at IS NULL;

-- name: DeleteOldNotifications :exec
DELETE FROM notification 
WHERE created_at < $1;

