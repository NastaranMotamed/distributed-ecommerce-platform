-- name: CreateNotification :one
INSERT INTO notifications (user_id, order_id, type, title, message, status)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING id, user_id, order_id, type, title, message, status, created_at, updated_at;

-- name: GetNotificationByID :one
SELECT id, user_id, order_id, type, title, message, status, created_at, updated_at
FROM notifications
WHERE id = $1;

-- name: ListNotificationsByUserID :many
SELECT id, user_id, order_id, type, title, message, status, created_at, updated_at
FROM notifications
WHERE user_id = $1
ORDER BY created_at DESC;
