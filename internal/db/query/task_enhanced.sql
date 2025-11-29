-- name: CreateTaskWithMetadata :one
INSERT INTO task (task_group_id, created_at, name, position, priority, created_by)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: UpdateTaskWithHistory :one
UPDATE task SET 
  name = COALESCE($2, name),
  description = COALESCE($3, description),
  position = COALESCE($4, position),
  due_date = COALESCE($5, due_date),
  complete = COALESCE($6, complete),
  priority = COALESCE($7, priority),
  updated_by = $8,
  updated_at = $9
WHERE task_id = $1 AND deleted_at IS NULL
RETURNING *;

-- name: SoftDeleteTask :one
UPDATE task SET deleted_at = $2 
WHERE task_id = $1 
RETURNING *;

-- name: GetTasksByProjectID :many
SELECT t.* FROM task t
INNER JOIN task_group tg ON t.task_group_id = tg.task_group_id
WHERE tg.project_id = $1 AND t.deleted_at IS NULL
ORDER BY t.position;

-- name: CountTasksByProjectID :one
SELECT COUNT(*) FROM task t
INNER JOIN task_group tg ON t.task_group_id = tg.task_group_id
WHERE tg.project_id = $1 AND t.deleted_at IS NULL;

-- name: CountTaskLabelsByTaskID :one
SELECT COUNT(*) FROM task_label WHERE task_id = $1;

-- name: CountSubtasksByTaskID :one
SELECT COUNT(*) FROM task_checklist_item tci
INNER JOIN task_checklist tc ON tci.task_checklist_id = tc.task_checklist_id
WHERE tc.task_id = $1;

-- Task History

-- name: CreateTaskHistory :one
INSERT INTO task_history (task_id, field_name, old_value, new_value, changed_by, created_at)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: GetTaskHistory :many
SELECT th.*, ua.full_name as changed_by_name
FROM task_history th
LEFT JOIN user_account ua ON th.changed_by = ua.user_id
WHERE th.task_id = $1
ORDER BY th.created_at DESC
LIMIT $2 OFFSET $3;

-- name: SearchTasks :many
SELECT t.* FROM task t
INNER JOIN task_group tg ON t.task_group_id = tg.task_group_id
WHERE tg.project_id = $1 
  AND t.deleted_at IS NULL
  AND ($2 = '' OR t.name ILIKE '%' || $2 || '%')
  AND ($3 = '' OR t.priority = $3)
  AND ($4::uuid IS NULL OR EXISTS(
    SELECT 1 FROM task_assigned WHERE task_id = t.task_id AND user_id = $4
  ))
ORDER BY t.created_at DESC
LIMIT $5 OFFSET $6;

