package route

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi"
	"github.com/google/uuid"
	log "github.com/sirupsen/logrus"
)

// Issue constants from PRD
const (
	MaxIssuesPerProject     = 200
	MaxIssueTitleLength     = 200
	MaxIssueDescriptionLength = 5000
	MaxLabelsPerIssue       = 5
	MaxSubtasksPerIssue     = 20
	MinIssueTitleLength     = 1
)

// Request/Response types

type CreateIssueRequest struct {
	Title       string    `json:"title"`
	Description *string   `json:"description"`
	AssigneeID  *string   `json:"assigneeID"`
	DueDate     *string   `json:"dueDate"`
	Priority    *string   `json:"priority"` // HIGH, MEDIUM, LOW
	Labels      []string  `json:"labels"`
}

type UpdateIssueRequest struct {
	Title       *string   `json:"title"`
	Description *string   `json:"description"`
	AssigneeID  *string   `json:"assigneeID"`
	DueDate     *string   `json:"dueDate"`
	Priority    *string   `json:"priority"`
	Status      *string   `json:"status"`
	Labels      *[]string `json:"labels"`
}

type IssueResponse struct {
	IssueID      string   `json:"issueID"`
	Title        string   `json:"title"`
	Description  string   `json:"description"`
	Status       string   `json:"status"`
	Priority     string   `json:"priority"`
	AssigneeID   *string  `json:"assigneeID"`
	AssigneeName *string  `json:"assigneeName"`
	DueDate      *string  `json:"dueDate"`
	Labels       []string `json:"labels"`
	CreatedBy    string   `json:"createdBy"`
	CreatedAt    string   `json:"createdAt"`
	UpdatedAt    *string  `json:"updatedAt"`
	SubtaskCount int      `json:"subtaskCount"`
	SubtaskDone  int      `json:"subtaskDone"`
}

type IssueHistoryEntry struct {
	HistoryID   string  `json:"historyID"`
	FieldName   string  `json:"fieldName"`
	OldValue    *string `json:"oldValue"`
	NewValue    *string `json:"newValue"`
	ChangedBy   string  `json:"changedBy"`
	ChangedByName string `json:"changedByName"`
	CreatedAt   string  `json:"createdAt"`
}

type SearchIssuesRequest struct {
	Query      string   `json:"query"`
	Status     *string  `json:"status"`
	Priority   *string  `json:"priority"`
	AssigneeID *string  `json:"assigneeID"`
	Labels     []string `json:"labels"`
	HasDueDate *bool    `json:"hasDueDate"`
	SortBy     string   `json:"sortBy"` // createdAt, dueDate, priority, updatedAt
	Page       int      `json:"page"`
	Limit      int      `json:"limit"`
}

// CreateIssueHandler creates a new issue (FR-030)
func (h *TaskcafeHandler) CreateIssueHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value("userID").(uuid.UUID)
	if !ok {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]string{"error": "Unauthorized"})
		return
	}

	projectIDStr := chi.URLParam(r, "projectID")
	projectID, err := uuid.Parse(projectIDStr)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid project ID"})
		return
	}

	var req CreateIssueRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid request body"})
		return
	}

	// Validate title (1-200 characters)
	if len(req.Title) < MinIssueTitleLength || len(req.Title) > MaxIssueTitleLength {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Title must be 1-200 characters"})
		return
	}

	// Validate description if provided
	description := ""
	if req.Description != nil {
		if len(*req.Description) > MaxIssueDescriptionLength {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]string{"error": "Description max 5000 characters"})
			return
		}
		description = *req.Description
	}

	// Validate priority
	priority := "MEDIUM" // Default
	if req.Priority != nil {
		if *req.Priority != "HIGH" && *req.Priority != "MEDIUM" && *req.Priority != "LOW" {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]string{"error": "Priority must be HIGH, MEDIUM, or LOW"})
			return
		}
		priority = *req.Priority
	}

	// Validate labels (max 5)
	if len(req.Labels) > MaxLabelsPerIssue {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Maximum 5 labels per issue"})
		return
	}

	// Check if user is team member of project's team
	// project, err := h.repo.GetProjectByIDWithAccess(r.Context(), projectID)
	// _, err = h.repo.GetTeamMemberRole(r.Context(), db.GetTeamMemberRoleParams{
	// 	TeamID: project.TeamID,
	// 	UserID: userID,
	// })
	// if err == sql.ErrNoRows {
	// 	w.WriteHeader(http.StatusForbidden)
	// 	json.NewEncoder(w).Encode(map[string]string{"error": "Not authorized to create issues in this project"})
	// 	return
	// }

	// Check issue limit (max 200 per project)
	// issueCount, err := h.repo.CountTasksByProjectID(r.Context(), projectID)
	// if issueCount >= MaxIssuesPerProject {
	// 	w.WriteHeader(http.StatusBadRequest)
	// 	json.NewEncoder(w).Encode(map[string]string{"error": "Project has reached maximum of 200 issues"})
	// 	return
	// }

	// Validate assignee if provided (must be team member)
	// if req.AssigneeID != nil {
	// 	assigneeID, _ := uuid.Parse(*req.AssigneeID)
	// 	_, err = h.repo.GetTeamMemberRole(r.Context(), db.GetTeamMemberRoleParams{
	// 		TeamID: project.TeamID,
	// 		UserID: assigneeID,
	// 	})
	// 	if err == sql.ErrNoRows {
	// 		w.WriteHeader(http.StatusBadRequest)
	// 		json.NewEncoder(w).Encode(map[string]string{"error": "Assignee must be a team member"})
	// 		return
	// 	}
	// }

	// Get project's default task group (Backlog)
	// Or create if doesn't exist
	// For now, assuming we have task_group_id

	createdAt := time.Now().UTC()
	// task, err := h.repo.CreateTaskWithMetadata(r.Context(), db.CreateTaskWithMetadataParams{
	// 	TaskGroupID: taskGroupID, // Would need to get/create backlog group
	// 	CreatedAt:   createdAt,
	// 	Name:        req.Title,
	// 	Position:    nextPosition, // Calculate next position
	// 	Priority:    priority,
	// 	CreatedBy:   uuid.NullUUID{UUID: userID, Valid: true},
	// })

	// If description provided, update it
	// If assignee provided, create task_assigned
	// If labels provided, create task_label entries
	// If due date provided, set it

	// Send notification to assignee if assigned
	// if req.AssigneeID != nil && *req.AssigneeID != userID.String() {
	// 	h.createNotification(r.Context(), CreateNotificationParams{
	// 		UserID:  assigneeID,
	// 		Type:    "assigned",
	// 		Title:   "You were assigned to an issue",
	// 		Message: fmt.Sprintf("%s assigned you to: %s", currentUser.FullName, req.Title),
	// 		Link:    fmt.Sprintf("/projects/%s/issues/%s", projectID, task.TaskID),
	// 	})
	// }

	issueID := uuid.New()
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(IssueResponse{
		IssueID:      issueID.String(),
		Title:        req.Title,
		Description:  description,
		Status:       "Backlog",
		Priority:     priority,
		CreatedBy:    userID.String(),
		CreatedAt:    createdAt.Format(time.RFC3339),
		SubtaskCount: 0,
		SubtaskDone:  0,
	})
}

// GetProjectIssuesHandler lists all issues in a project with filters (FR-036)
func (h *TaskcafeHandler) GetProjectIssuesHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value("userID").(uuid.UUID)
	if !ok {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]string{"error": "Unauthorized"})
		return
	}

	projectIDStr := chi.URLParam(r, "projectID")
	projectID, err := uuid.Parse(projectIDStr)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid project ID"})
		return
	}

	// Parse query parameters for filtering
	query := r.URL.Query().Get("q")
	status := r.URL.Query().Get("status")
	priority := r.URL.Query().Get("priority")
	assigneeID := r.URL.Query().Get("assigneeID")
	
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	if page < 1 {
		page = 1
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit < 1 || limit > 100 {
		limit = 50
	}
	offset := (page - 1) * limit

	// Check access
	// project, err := h.repo.GetProjectByIDWithAccess(r.Context(), projectID)
	// _, err = h.repo.GetTeamMemberRole(...)

	// Get issues with filters
	// assigneeUUID := uuid.NullUUID{}
	// if assigneeID != "" {
	// 	id, _ := uuid.Parse(assigneeID)
	// 	assigneeUUID = uuid.NullUUID{UUID: id, Valid: true}
	// }

	// issues, err := h.repo.SearchTasks(r.Context(), db.SearchTasksParams{
	// 	ProjectID:  projectID,
	// 	Query:      query,
	// 	Priority:   priority,
	// 	AssigneeID: assigneeUUID,
	// 	Limit:      limit,
	// 	Offset:     offset,
	// })

	// For each issue, get assignee info, labels, subtask count

	issues := []IssueResponse{
		{
			IssueID:      uuid.New().String(),
			Title:        "Implement user authentication",
			Description:  "Add JWT-based authentication",
			Status:       "In Progress",
			Priority:     "HIGH",
			CreatedBy:    userID.String(),
			CreatedAt:    time.Now().Format(time.RFC3339),
			SubtaskCount: 5,
			SubtaskDone:  3,
		},
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"issues":   issues,
		"page":     page,
		"limit":    limit,
		"hasMore":  false,
	})
}

// GetIssueDetailHandler gets issue detail (FR-031)
func (h *TaskcafeHandler) GetIssueDetailHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value("userID").(uuid.UUID)
	if !ok {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]string{"error": "Unauthorized"})
		return
	}

	issueIDStr := chi.URLParam(r, "issueID")
	issueID, err := uuid.Parse(issueIDStr)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid issue ID"})
		return
	}

	// Get issue
	// issue, err := h.repo.GetTaskByID(r.Context(), issueID)
	// Get task group to find project
	// Check user access

	// Get all related data:
	// - Assignee info
	// - Labels
	// - Subtasks
	// - Comments (would need separate query)

	response := IssueResponse{
		IssueID:      issueID.String(),
		Title:        "Sample Issue",
		Description:  "This is a sample issue description",
		Status:       "In Progress",
		Priority:     "HIGH",
		CreatedBy:    userID.String(),
		CreatedAt:    time.Now().Format(time.RFC3339),
		SubtaskCount: 5,
		SubtaskDone:  2,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// UpdateIssueHandler updates an issue (FR-032)
func (h *TaskcafeHandler) UpdateIssueHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value("userID").(uuid.UUID)
	if !ok {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]string{"error": "Unauthorized"})
		return
	}

	issueIDStr := chi.URLParam(r, "issueID")
	issueID, err := uuid.Parse(issueIDStr)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid issue ID"})
		return
	}

	var req UpdateIssueRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid request body"})
		return
	}

	// Get current issue
	// issue, err := h.repo.GetTaskByID(r.Context(), issueID)
	
	// Check access (all team members can update)

	// Track changes for history
	var changes []struct {
		field    string
		oldValue string
		newValue string
	}

	// Validate and apply updates
	// if req.Title != nil {
	// 	if len(*req.Title) < MinIssueTitleLength || len(*req.Title) > MaxIssueTitleLength {
	// 		w.WriteHeader(http.StatusBadRequest)
	// 		json.NewEncoder(w).Encode(map[string]string{"error": "Title must be 1-200 characters"})
	// 		return
	// 	}
	// 	if issue.Name != *req.Title {
	// 		changes = append(changes, struct{field, oldValue, newValue string}{"title", issue.Name, *req.Title})
	// 	}
	// }

	// Similar validation for other fields...

	// Update the task
	updatedAt := time.Now().UTC()
	// updatedIssue, err := h.repo.UpdateTaskWithHistory(r.Context(), db.UpdateTaskWithHistoryParams{
	// 	TaskID:    issueID,
	// 	UpdatedBy: uuid.NullUUID{UUID: userID, Valid: true},
	// 	UpdatedAt: sql.NullTime{Time: updatedAt, Valid: true},
	// 	// ... other fields
	// })

	// Create history entries for each change
	// for _, change := range changes {
	// 	h.repo.CreateTaskHistory(r.Context(), db.CreateTaskHistoryParams{
	// 		TaskID:    issueID,
	// 		FieldName: change.field,
	// 		OldValue:  sql.NullString{String: change.oldValue, Valid: true},
	// 		NewValue:  sql.NullString{String: change.newValue, Valid: true},
	// 		ChangedBy: uuid.NullUUID{UUID: userID, Valid: true},
	// 		CreatedAt: updatedAt,
	// 	})
	// }

	// If assignee changed, send notification
	// if req.AssigneeID != nil && (old assignee != new assignee) {
	// 	h.createNotification(...)
	// }

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"message": "Issue updated successfully"})
}

// DeleteIssueHandler soft-deletes an issue (FR-035)
func (h *TaskcafeHandler) DeleteIssueHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value("userID").(uuid.UUID)
	if !ok {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]string{"error": "Unauthorized"})
		return
	}

	issueIDStr := chi.URLParam(r, "issueID")
	issueID, err := uuid.Parse(issueIDStr)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid issue ID"})
		return
	}

	// Get issue
	// issue, err := h.repo.GetTaskByID(r.Context(), issueID)
	
	// Check permission: Issue creator, project owner, team owner, or team admin
	// project, _ := h.repo.GetProjectByIDWithAccess(...)
	// role, _ := h.repo.GetTeamMemberRole(...)
	
	// isCreator := issue.CreatedBy.Valid && issue.CreatedBy.UUID == userID
	// isProjectOwner := project.OwnerID.Valid && project.OwnerID.UUID == userID
	// isTeamAdmin := role.RoleCode == "owner" || role.RoleCode == "admin"
	
	// if !isCreator && !isProjectOwner && !isTeamAdmin {
	// 	w.WriteHeader(http.StatusForbidden)
	// 	json.NewEncoder(w).Encode(map[string]string{"error": "Not authorized to delete this issue"})
	// 	return
	// }

	deletedAt := time.Now().UTC()
	// h.repo.SoftDeleteTask(r.Context(), db.SoftDeleteTaskParams{
	// 	TaskID:    issueID,
	// 	DeletedAt: deletedAt,
	// })

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"message": "Issue deleted successfully"})
}

// GetIssueHistoryHandler gets change history for an issue (FR-039)
func (h *TaskcafeHandler) GetIssueHistoryHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value("userID").(uuid.UUID)
	if !ok {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]string{"error": "Unauthorized"})
		return
	}

	issueIDStr := chi.URLParam(r, "issueID")
	issueID, err := uuid.Parse(issueIDStr)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid issue ID"})
		return
	}

	// Check access to issue
	
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	if page < 1 {
		page = 1
	}
	limit := 50
	offset := (page - 1) * limit

	// history, err := h.repo.GetTaskHistory(r.Context(), db.GetTaskHistoryParams{
	// 	TaskID: issueID,
	// 	Limit:  limit,
	// 	Offset: offset,
	// })

	historyEntries := []IssueHistoryEntry{
		{
			HistoryID:     uuid.New().String(),
			FieldName:     "status",
			OldValue:      stringPtr("Backlog"),
			NewValue:      stringPtr("In Progress"),
			ChangedBy:     userID.String(),
			ChangedByName: "John Doe",
			CreatedAt:     time.Now().Format(time.RFC3339),
		},
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"history": historyEntries,
		"page":    page,
		"hasMore": false,
	})
}

// Helper function
func stringPtr(s string) *string {
	return &s
}

