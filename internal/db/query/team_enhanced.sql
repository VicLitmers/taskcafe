-- name: CreateTeamWithOwner :one
INSERT INTO team (organization_id, created_at, name) 
VALUES ($1, $2, $3) 
RETURNING *;

-- name: GetTeamByID :one
SELECT * FROM team WHERE team_id = $1 AND deleted_at IS NULL;

-- name: GetTeamsByUserID :many
SELECT t.* FROM team t
  INNER JOIN team_member tm ON t.team_id = tm.team_id
  WHERE tm.user_id = $1 AND t.deleted_at IS NULL
  ORDER BY t.created_at DESC;

-- name: UpdateTeamName :one
UPDATE team SET name = $2 WHERE team_id = $1 AND deleted_at IS NULL
RETURNING *;

-- name: SoftDeleteTeam :one
UPDATE team SET deleted_at = $2 WHERE team_id = $1 RETURNING *;

-- name: GetTeamMemberRole :one
SELECT role_code FROM team_member 
WHERE team_id = $1 AND user_id = $2;

-- name: CountTeamProjects :one
SELECT COUNT(*) FROM project 
WHERE team_id = $1 AND deleted_at IS NULL;

-- Team Invites

-- name: CreateTeamInvite :one
INSERT INTO team_invite (team_id, email, invited_by, invited_at, expires_at)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (team_id, email) 
DO UPDATE SET invited_by = $3, invited_at = $4, expires_at = $5, accepted_at = NULL
RETURNING *;

-- name: GetTeamInviteByID :one
SELECT * FROM team_invite WHERE team_invite_id = $1;

-- name: GetPendingTeamInvitesByEmail :many
SELECT * FROM team_invite 
WHERE email = $1 AND accepted_at IS NULL AND expires_at > NOW();

-- name: AcceptTeamInvite :one
UPDATE team_invite SET accepted_at = $2 
WHERE team_invite_id = $1 
RETURNING *;

-- name: DeleteExpiredTeamInvites :exec
DELETE FROM team_invite WHERE expires_at <= NOW();

-- name: GetTeamInvitesByTeamID :many
SELECT * FROM team_invite 
WHERE team_id = $1 
ORDER BY invited_at DESC;

-- Team Activity

-- name: CreateTeamActivity :one
INSERT INTO team_activity (team_id, user_id, activity_type, target_user_id, metadata, created_at)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: GetTeamActivities :many
SELECT * FROM team_activity 
WHERE team_id = $1 
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;

-- name: CountTeamMembers :one
SELECT COUNT(*) FROM team_member WHERE team_id = $1;

-- name: UpdateTeamMemberRole :exec
UPDATE team_member SET role_code = $3 
WHERE team_id = $1 AND user_id = $2;

-- name: GetTeamOwner :one
SELECT user_id FROM team_member 
WHERE team_id = $1 AND role_code = 'owner' 
LIMIT 1;

-- name: TransferTeamOwnership :exec
BEGIN;
UPDATE team_member SET role_code = 'admin' 
WHERE team_id = $1 AND role_code = 'owner';
UPDATE team_member SET role_code = 'owner' 
WHERE team_id = $1 AND user_id = $2;
COMMIT;

-- name: RemoveTeamMember :exec
DELETE FROM team_member WHERE team_id = $1 AND user_id = $2;

-- name: GetTeamMembersByTeamID :many
SELECT tm.*, ua.full_name, ua.email, ua.profile_avatar_url 
FROM team_member tm
INNER JOIN user_account ua ON tm.user_id = ua.user_id
WHERE tm.team_id = $1 AND ua.deleted_at IS NULL
ORDER BY 
  CASE tm.role_code 
    WHEN 'owner' THEN 1 
    WHEN 'admin' THEN 2 
    WHEN 'member' THEN 3 
  END;

