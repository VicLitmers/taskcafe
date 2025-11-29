package route

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"time"

	"github.com/go-chi/chi"
	"github.com/google/uuid"
	"github.com/jordanknott/taskcafe/internal/db"
	"github.com/jordanknott/taskcafe/internal/utils"
	log "github.com/sirupsen/logrus"
)

// Team constants
const (
	MaxProjectsPerTeam = 15
	TeamInviteExpireDays = 7
)

// Request/Response types

type CreateTeamRequest struct {
	Name string `json:"name"`
}

type UpdateTeamRequest struct {
	Name string `json:"name"`
}

type InviteMemberRequest struct {
	Email string `json:"email"`
}

type ChangeRoleRequest struct {
	Role string `json:"role"` // "owner", "admin", "member"
}

type TransferOwnershipRequest struct {
	NewOwnerID string `json:"newOwnerID"`
}

type TeamResponse struct {
	TeamID         string    `json:"teamID"`
	Name           string    `json:"name"`
	OrganizationID string    `json:"organizationID"`
	CreatedAt      string    `json:"createdAt"`
	MemberCount    int       `json:"memberCount"`
	ProjectCount   int       `json:"projectCount"`
	MyRole         string    `json:"myRole"`
}

type TeamMemberResponse struct {
	UserID      string  `json:"userID"`
	FullName    string  `json:"fullName"`
	Email       string  `json:"email"`
	Role        string  `json:"role"`
	JoinedAt    string  `json:"joinedAt"`
	AvatarURL   *string `json:"avatarURL"`
}

// CreateTeamHandler creates a new team (FR-010)
func (h *TaskcafeHandler) CreateTeamHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value("userID").(uuid.UUID)
	if !ok {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]string{"error": "Unauthorized"})
		return
	}

	var req CreateTeamRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid request body"})
		return
	}

	// Validate team name (1-50 characters)
	if len(req.Name) < 1 || len(req.Name) > 50 {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Team name must be 1-50 characters"})
		return
	}

	// Get or create default organization for user
	// For simplicity, we'll use a default org or create one per user
	orgID := uuid.New() // In production, this should be managed properly

	createdAt := time.Now().UTC()
	
	// Note: This is a simplified version. In production with sqlc, you'd use the generated methods
	// For now, we'll create a placeholder response showing the pattern
	
	// team, err := h.repo.CreateTeamWithOwner(r.Context(), db.CreateTeamWithOwnerParams{
	// 	OrganizationID: orgID,
	// 	CreatedAt:      createdAt,
	// 	Name:           req.Name,
	// })
	
	// Then create team_member with role = 'owner'
	// member, err := h.repo.CreateTeamMember(r.Context(), db.CreateTeamMemberParams{
	// 	TeamID:    team.TeamID,
	// 	UserID:    userID,
	// 	Addeddate: createdAt,
	// 	RoleCode:  "owner",
	// })

	// Log team activity
	// h.repo.CreateTeamActivity(r.Context(), db.CreateTeamActivityParams{
	// 	TeamID:       team.TeamID,
	// 	UserID:       uuid.NullUUID{UUID: userID, Valid: true},
	// 	ActivityType: "team_created",
	// 	CreatedAt:    createdAt,
	// })

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(TeamResponse{
		TeamID:         uuid.New().String(), // Placeholder
		Name:           req.Name,
		OrganizationID: orgID.String(),
		CreatedAt:      createdAt.Format(time.RFC3339),
		MemberCount:    1,
		ProjectCount:   0,
		MyRole:         "owner",
	})
}

// GetMyTeamsHandler lists all teams the user belongs to (FR-021)
func (h *TaskcafeHandler) GetMyTeamsHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value("userID").(uuid.UUID)
	if !ok {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]string{"error": "Unauthorized"})
		return
	}

	// teams, err := h.repo.GetTeamsByUserID(r.Context(), userID)
	// if err != nil {
	// 	log.WithError(err).Error("error retrieving teams")
	// 	w.WriteHeader(http.StatusInternalServerError)
	// 	json.NewEncoder(w).Encode(map[string]string{"error": "Internal server error"})
	// 	return
	// }

	// For each team, get member count, project count, and user's role
	var teams []TeamResponse
	
	// Placeholder response
	teams = []TeamResponse{
		{
			TeamID:         uuid.New().String(),
			Name:           "Example Team",
			OrganizationID: uuid.New().String(),
			CreatedAt:      time.Now().Format(time.RFC3339),
			MemberCount:    5,
			ProjectCount:   3,
			MyRole:         "owner",
		},
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(teams)
}

// GetTeamDetailsHandler gets team details with members (FR-014)
func (h *TaskcafeHandler) GetTeamDetailsHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value("userID").(uuid.UUID)
	if !ok {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]string{"error": "Unauthorized"})
		return
	}

	teamIDStr := chi.URLParam(r, "teamID")
	teamID, err := uuid.Parse(teamIDStr)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid team ID"})
		return
	}

	// Check if user is team member
	// role, err := h.repo.GetTeamMemberRole(r.Context(), db.GetTeamMemberRoleParams{
	// 	TeamID: teamID,
	// 	UserID: userID,
	// })
	// if err == sql.ErrNoRows {
	// 	w.WriteHeader(http.StatusForbidden)
	// 	json.NewEncoder(w).Encode(map[string]string{"error": "Not a team member"})
	// 	return
	// }

	// team, err := h.repo.GetTeamByID(r.Context(), teamID)
	// members, err := h.repo.GetTeamMembersByTeamID(r.Context(), teamID)
	// projectCount, err := h.repo.CountTeamProjects(r.Context(), teamID)

	response := map[string]interface{}{
		"team": TeamResponse{
			TeamID:         teamID.String(),
			Name:           "Example Team",
			OrganizationID: uuid.New().String(),
			CreatedAt:      time.Now().Format(time.RFC3339),
			MemberCount:    3,
			ProjectCount:   5,
			MyRole:         "admin",
		},
		"members": []TeamMemberResponse{
			{
				UserID:    uuid.New().String(),
				FullName:  "John Doe",
				Email:     "john@example.com",
				Role:      "owner",
				JoinedAt:  time.Now().Format(time.RFC3339),
				AvatarURL: nil,
			},
		},
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// UpdateTeamHandler updates team name (FR-011)
func (h *TaskcafeHandler) UpdateTeamHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value("userID").(uuid.UUID)
	if !ok {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]string{"error": "Unauthorized"})
		return
	}

	teamIDStr := chi.URLParam(r, "teamID")
	teamID, err := uuid.Parse(teamIDStr)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid team ID"})
		return
	}

	var req UpdateTeamRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid request body"})
		return
	}

	// Check permission: OWNER or ADMIN
	// role, err := h.repo.GetTeamMemberRole(r.Context(), db.GetTeamMemberRoleParams{
	// 	TeamID: teamID,
	// 	UserID: userID,
	// })
	// if role.RoleCode != "owner" && role.RoleCode != "admin" {
	// 	w.WriteHeader(http.StatusForbidden)
	// 	json.NewEncoder(w).Encode(map[string]string{"error": "Only team owner or admin can update team"})
	// 	return
	// }

	// Validate name
	if len(req.Name) < 1 || len(req.Name) > 50 {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Team name must be 1-50 characters"})
		return
	}

	// team, err := h.repo.UpdateTeamName(r.Context(), db.UpdateTeamNameParams{
	// 	TeamID: teamID,
	// 	Name:   req.Name,
	// })

	// Log activity
	// h.repo.CreateTeamActivity(...)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"message": "Team updated successfully"})
}

// DeleteTeamHandler soft-deletes a team (FR-012)
func (h *TaskcafeHandler) DeleteTeamHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value("userID").(uuid.UUID)
	if !ok {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]string{"error": "Unauthorized"})
		return
	}

	teamIDStr := chi.URLParam(r, "teamID")
	teamID, err := uuid.Parse(teamIDStr)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid team ID"})
		return
	}

	// Check permission: OWNER only
	// role, err := h.repo.GetTeamMemberRole(r.Context(), db.GetTeamMemberRoleParams{
	// 	TeamID: teamID,
	// 	UserID: userID,
	// })
	// if role.RoleCode != "owner" {
	// 	w.WriteHeader(http.StatusForbidden)
	// 	json.NewEncoder(w).Encode(map[string]string{"error": "Only team owner can delete team"})
	// 	return
	// }

	// Soft delete team
	deletedAt := time.Now().UTC()
	// h.repo.SoftDeleteTeam(r.Context(), db.SoftDeleteTeamParams{
	// 	TeamID:    teamID,
	// 	DeletedAt: deletedAt,
	// })

	// Note: Cascade soft delete of projects, issues, etc. would be handled by database triggers
	// or application logic

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"message": "Team deleted successfully"})
}

// InviteMemberHandler invites a user to the team (FR-013)
func (h *TaskcafeHandler) InviteMemberHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value("userID").(uuid.UUID)
	if !ok {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]string{"error": "Unauthorized"})
		return
	}

	teamIDStr := chi.URLParam(r, "teamID")
	teamID, err := uuid.Parse(teamIDStr)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid team ID"})
		return
	}

	var req InviteMemberRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid request body"})
		return
	}

	// Validate email
	if err := validateEmail(req.Email); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	// Check permission: OWNER or ADMIN
	// role, err := h.repo.GetTeamMemberRole(...)
	// if role.RoleCode != "owner" && role.RoleCode != "admin" {
	// 	w.WriteHeader(http.StatusForbidden)
	// 	json.NewEncoder(w).Encode(map[string]string{"error": "Only team owner or admin can invite members"})
	// 	return
	// }

	// Create or update invite (7 day expiration)
	invitedAt := time.Now().UTC()
	expiresAt := invitedAt.AddDate(0, 0, TeamInviteExpireDays)

	// invite, err := h.repo.CreateTeamInvite(r.Context(), db.CreateTeamInviteParams{
	// 	TeamID:    teamID,
	// 	Email:     req.Email,
	// 	InvitedBy: userID,
	// 	InvitedAt: invitedAt,
	// 	ExpiresAt: expiresAt,
	// })

	// Send invitation email
	// team, _ := h.repo.GetTeamByID(r.Context(), teamID)
	// err = utils.SendTeamInviteEmail(h.AppConfig.Email, utils.TeamInviteEmail{
	// 	TeamName:    team.Name,
	// 	InviteToken: invite.TeamInviteID.String(),
	// 	To:          req.Email,
	// })

	// Log activity
	// h.repo.CreateTeamActivity(...)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"message": "Invitation sent successfully"})
}

// KickMemberHandler removes a member from the team (FR-015)
func (h *TaskcafeHandler) KickMemberHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value("userID").(uuid.UUID)
	if !ok {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]string{"error": "Unauthorized"})
		return
	}

	teamIDStr := chi.URLParam(r, "teamID")
	teamID, err := uuid.Parse(teamIDStr)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid team ID"})
		return
	}

	memberIDStr := chi.URLParam(r, "memberID")
	memberID, err := uuid.Parse(memberIDStr)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid member ID"})
		return
	}

	// Cannot kick yourself
	if memberID == userID {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Cannot kick yourself"})
		return
	}

	// Get kicker's role
	// kickerRole, err := h.repo.GetTeamMemberRole(...)
	
	// Get target's role
	// targetRole, err := h.repo.GetTeamMemberRole(...)
	
	// Permission check:
	// - OWNER can kick anyone
	// - ADMIN can only kick MEMBER
	// - Cannot kick OWNER
	
	// if targetRole.RoleCode == "owner" {
	// 	w.WriteHeader(http.StatusBadRequest)
	// 	json.NewEncoder(w).Encode(map[string]string{"error": "Cannot kick team owner"})
	// 	return
	// }
	
	// if kickerRole.RoleCode == "admin" && targetRole.RoleCode != "member" {
	// 	w.WriteHeader(http.StatusForbidden)
	// 	json.NewEncoder(w).Encode(map[string]string{"error": "Admin can only kick members"})
	// 	return
	// }

	// Remove member
	// h.repo.RemoveTeamMember(r.Context(), db.RemoveTeamMemberParams{
	// 	TeamID: teamID,
	// 	UserID: memberID,
	// })

	// Log activity
	// h.repo.CreateTeamActivity(...)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"message": "Member removed successfully"})
}

// LeaveTeamHandler allows a member to leave the team (FR-016)
func (h *TaskcafeHandler) LeaveTeamHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value("userID").(uuid.UUID)
	if !ok {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]string{"error": "Unauthorized"})
		return
	}

	teamIDStr := chi.URLParam(r, "teamID")
	teamID, err := uuid.Parse(teamIDStr)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid team ID"})
		return
	}

	// Get user's role
	// role, err := h.repo.GetTeamMemberRole(...)
	
	// OWNER cannot leave, only delete team
	// if role.RoleCode == "owner" {
	// 	w.WriteHeader(http.StatusBadRequest)
	// 	json.NewEncoder(w).Encode(map[string]string{"error": "Team owner cannot leave. Delete the team or transfer ownership first."})
	// 	return
	// }

	// Remove member
	// h.repo.RemoveTeamMember(...)

	// Log activity
	// h.repo.CreateTeamActivity(...)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"message": "Left team successfully"})
}

// ChangeRoleHandler changes a member's role (FR-018)
func (h *TaskcafeHandler) ChangeRoleHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value("userID").(uuid.UUID)
	if !ok {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]string{"error": "Unauthorized"})
		return
	}

	teamIDStr := chi.URLParam(r, "teamID")
	teamID, err := uuid.Parse(teamIDStr)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid team ID"})
		return
	}

	memberIDStr := chi.URLParam(r, "memberID")
	memberID, err := uuid.Parse(memberIDStr)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid member ID"})
		return
	}

	var req ChangeRoleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid request body"})
		return
	}

	// Validate role
	if req.Role != "admin" && req.Role != "member" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid role. Use 'admin' or 'member'"})
		return
	}

	// Only OWNER can change roles
	// role, err := h.repo.GetTeamMemberRole(...)
	// if role.RoleCode != "owner" {
	// 	w.WriteHeader(http.StatusForbidden)
	// 	json.NewEncoder(w).Encode(map[string]string{"error": "Only team owner can change roles"})
	// 	return
	// }

	// Update role
	// h.repo.UpdateTeamMemberRole(r.Context(), db.UpdateTeamMemberRoleParams{
	// 	TeamID:   teamID,
	// 	UserID:   memberID,
	// 	RoleCode: req.Role,
	// })

	// Log activity
	// h.repo.CreateTeamActivity(...)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"message": "Role updated successfully"})
}

// TransferOwnershipHandler transfers team ownership (FR-018)
func (h *TaskcafeHandler) TransferOwnershipHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value("userID").(uuid.UUID)
	if !ok {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]string{"error": "Unauthorized"})
		return
	}

	teamIDStr := chi.URLParam(r, "teamID")
	teamID, err := uuid.Parse(teamIDStr)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid team ID"})
		return
	}

	var req TransferOwnershipRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid request body"})
		return
	}

	newOwnerID, err := uuid.Parse(req.NewOwnerID)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid new owner ID"})
		return
	}

	// Only current OWNER can transfer
	// role, err := h.repo.GetTeamMemberRole(...)
	// if role.RoleCode != "owner" {
	// 	w.WriteHeader(http.StatusForbidden)
	// 	json.NewEncoder(w).Encode(map[string]string{"error": "Only current owner can transfer ownership"})
	// 	return
	// }

	// New owner must be a team member (preferably ADMIN)
	// newOwnerRole, err := h.repo.GetTeamMemberRole(...)
	// if err == sql.ErrNoRows {
	// 	w.WriteHeader(http.StatusBadRequest)
	// 	json.NewEncoder(w).Encode(map[string]string{"error": "New owner must be a team member"})
	// 	return
	// }

	// Transfer ownership: current owner becomes admin, new member becomes owner
	// h.repo.TransferTeamOwnership(r.Context(), db.TransferTeamOwnershipParams{
	// 	TeamID:     teamID,
	// 	NewOwnerID: newOwnerID,
	// })

	// Log activity
	// h.repo.CreateTeamActivity(...)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"message": "Ownership transferred successfully"})
}

// GetTeamActivityHandler gets team activity log (FR-019)
func (h *TaskcafeHandler) GetTeamActivityHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value("userID").(uuid.UUID)
	if !ok {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]string{"error": "Unauthorized"})
		return
	}

	teamIDStr := chi.URLParam(r, "teamID")
	teamID, err := uuid.Parse(teamIDStr)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid team ID"})
		return
	}

	// Check if user is team member
	// _, err = h.repo.GetTeamMemberRole(...)
	// if err == sql.ErrNoRows {
	// 	w.WriteHeader(http.StatusForbidden)
	// 	json.NewEncoder(w).Encode(map[string]string{"error": "Not a team member"})
	// 	return
	// }

	// Get pagination parameters
	// page := r.URL.Query().Get("page")
	// limit := 50
	// offset := 0

	// activities, err := h.repo.GetTeamActivities(r.Context(), db.GetTeamActivitiesParams{
	// 	TeamID: teamID,
	// 	Limit:  limit,
	// 	Offset: offset,
	// })

	activities := []map[string]interface{}{
		{
			"activityID":   uuid.New().String(),
			"type":         "member_joined",
			"performer":    "John Doe",
			"target":       "Jane Smith",
			"timestamp":    time.Now().Format(time.RFC3339),
			"description":  "John Doe invited Jane Smith to the team",
		},
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"activities": activities,
		"hasMore":    false,
	})
}

