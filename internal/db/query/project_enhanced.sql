-- name: CreateProjectWithOwner :one
INSERT INTO project (team_id, name, short_id, created_at, description, owner_id)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: GetProjectByIDWithAccess :one
SELECT p.* FROM project p
WHERE p.project_id = $1 AND p.deleted_at IS NULL;

-- name: GetProjectsByTeamID :many
SELECT p.*, 
  (SELECT COUNT(*) FROM task WHERE task_group_id IN 
    (SELECT task_group_id FROM task_group WHERE project_id = p.project_id) 
    AND deleted_at IS NULL) as issue_count,
  EXISTS(SELECT 1 FROM project_favorite WHERE project_id = p.project_id AND user_id = $2) as is_favorite
FROM project p
WHERE p.team_id = $1 AND p.deleted_at IS NULL AND p.archived_at IS NULL
ORDER BY is_favorite DESC, p.created_at DESC;

-- name: UpdateProjectInfo :one
UPDATE project SET name = $2, description = $3 
WHERE project_id = $1 AND deleted_at IS NULL
RETURNING *;

-- name: SoftDeleteProject :one
UPDATE project SET deleted_at = $2 
WHERE project_id = $1 
RETURNING *;

-- name: ArchiveProject :one
UPDATE project SET archived_at = $2 
WHERE project_id = $1 
RETURNING *;

-- name: UnarchiveProject :one
UPDATE project SET archived_at = NULL 
WHERE project_id = $1 
RETURNING *;

-- name: ToggleProjectFavorite :exec
INSERT INTO project_favorite (project_id, user_id, favorited_at)
VALUES ($1, $2, $3)
ON CONFLICT (project_id, user_id) 
DO DELETE WHERE project_favorite.project_id = $1 AND project_favorite.user_id = $2;

-- name: AddProjectFavorite :one
INSERT INTO project_favorite (project_id, user_id, favorited_at)
VALUES ($1, $2, $3)
ON CONFLICT (project_id, user_id) DO NOTHING
RETURNING *;

-- name: RemoveProjectFavorite :exec
DELETE FROM project_favorite 
WHERE project_id = $1 AND user_id = $2;

-- name: IsProjectFavorited :one
SELECT EXISTS(SELECT 1 FROM project_favorite 
WHERE project_id = $1 AND user_id = $2);

-- name: GetArchivedProjectsByTeamID :many
SELECT * FROM project 
WHERE team_id = $1 AND deleted_at IS NULL AND archived_at IS NOT NULL
ORDER BY archived_at DESC;

