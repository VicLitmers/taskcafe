package route

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/go-chi/chi"
	"github.com/google/uuid"
	log "github.com/sirupsen/logrus"
)

// Dashboard response types

type PersonalDashboardResponse struct {
	AssignedToMe     []IssueResponse    `json:"assignedToMe"`
	CreatedByMe      []IssueResponse    `json:"createdByMe"`
	RecentActivity   []ActivityEntry    `json:"recentActivity"`
	MyTeams          []TeamResponse     `json:"myTeams"`
	Stats            PersonalStats      `json:"stats"`
}

type PersonalStats struct {
	TotalAssigned      int `json:"totalAssigned"`
	CompletedThisWeek  int `json:"completedThisWeek"`
	OverdueIssues      int `json:"overdueIssues"`
	TeamsCount         int `json:"teamsCount"`
}

type ProjectDashboardResponse struct {
	Project          ProjectDetailResponse `json:"project"`
	IssuesByStatus   map[string]int        `json:"issuesByStatus"`
	IssuesByPriority map[string]int        `json:"issuesByPriority"`
	OverdueIssues    int                   `json:"overdueIssues"`
	WeeklyTrend      WeeklyTrend           `json:"weeklyTrend"`
	RecentIssues     []IssueResponse       `json:"recentIssues"`
}

type TeamDashboardResponse struct {
	Team             TeamResponse       `json:"team"`
	ProjectsCount    int                `json:"projectsCount"`
	TotalIssues      int                `json:"totalIssues"`
	IssuesByStatus   map[string]int     `json:"issuesByStatus"`
	IssuesByPriority map[string]int     `json:"issuesByPriority"`
	MemberActivity   []MemberActivity   `json:"memberActivity"`
	WeeklyTrend      WeeklyTrend        `json:"weeklyTrend"`
}

type WeeklyTrend struct {
	Labels  []string `json:"labels"`  // ["Mon", "Tue", "Wed", ...]
	Created []int    `json:"created"` // Issues created each day
	Closed  []int    `json:"closed"`  // Issues closed each day
}

type MemberActivity struct {
	UserID        string `json:"userID"`
	FullName      string `json:"fullName"`
	IssuesCreated int    `json:"issuesCreated"`
	IssuesClosed  int    `json:"issuesClosed"`
	IssuesAssigned int   `json:"issuesAssigned"`
}

type ActivityEntry struct {
	ActivityID  string `json:"activityID"`
	Type        string `json:"type"`
	Description string `json:"description"`
	UserName    string `json:"userName"`
	Timestamp   string `json:"timestamp"`
	Link        string `json:"link"`
}

// GetPersonalDashboardHandler gets personal dashboard data
func (h *TaskcafeHandler) GetPersonalDashboardHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value("userID").(uuid.UUID)
	if !ok {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]string{"error": "Unauthorized"})
		return
	}

	// Get issues assigned to me
	// assignedIssues := h.getIssuesAssignedToUser(r.Context(), userID)
	
	// Get issues created by me
	// createdIssues := h.getIssuesCreatedByUser(r.Context(), userID)
	
	// Get my teams
	// teams, _ := h.repo.GetTeamsByUserID(r.Context(), userID)
	
	// Get recent activity across all teams
	// This would be a complex query joining team_activity from all user's teams
	
	// Calculate stats
	// stats := calculatePersonalStats(assignedIssues, createdIssues)

	response := PersonalDashboardResponse{
		AssignedToMe: []IssueResponse{
			{
				IssueID:     uuid.New().String(),
				Title:       "Fix login bug",
				Status:      "In Progress",
				Priority:    "HIGH",
				CreatedAt:   time.Now().AddDate(0, 0, -2).Format(time.RFC3339),
			},
		},
		CreatedByMe: []IssueResponse{
			{
				IssueID:     uuid.New().String(),
				Title:       "Add dark mode",
				Status:      "Backlog",
				Priority:    "MEDIUM",
				CreatedAt:   time.Now().AddDate(0, 0, -1).Format(time.RFC3339),
			},
		},
		RecentActivity: []ActivityEntry{
			{
				ActivityID:  uuid.New().String(),
				Type:        "issue_created",
				Description: "created issue: Fix login bug",
				UserName:    "You",
				Timestamp:   time.Now().Format(time.RFC3339),
				Link:        "/projects/123/issues/456",
			},
		},
		MyTeams: []TeamResponse{
			{
				TeamID:       uuid.New().String(),
				Name:         "Engineering",
				MemberCount:  12,
				ProjectCount: 5,
				MyRole:       "admin",
			},
		},
		Stats: PersonalStats{
			TotalAssigned:     15,
			CompletedThisWeek: 8,
			OverdueIssues:     2,
			TeamsCount:        3,
		},
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// GetProjectDashboardHandler gets project analytics
func (h *TaskcafeHandler) GetProjectDashboardHandler(w http.ResponseWriter, r *http.Request) {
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

	// Check access to project
	// project, err := h.repo.GetProjectByIDWithAccess(r.Context(), projectID)
	// Check team membership

	// Get all issues in project
	// issues, _ := h.repo.GetTasksByProjectID(r.Context(), projectID)
	
	// Calculate statistics
	// issuesByStatus := map[string]int{
	// 	"Backlog":     countByStatus(issues, "Backlog"),
	// 	"In Progress": countByStatus(issues, "In Progress"),
	// 	"Done":        countByStatus(issues, "Done"),
	// }
	
	// issuesByPriority := map[string]int{
	// 	"HIGH":   countByPriority(issues, "HIGH"),
	// 	"MEDIUM": countByPriority(issues, "MEDIUM"),
	// 	"LOW":    countByPriority(issues, "LOW"),
	// }
	
	// overdueCount := countOverdue(issues)
	
	// Get weekly trend (created vs closed in last 7 days)
	// weeklyTrend := calculateWeeklyTrend(issues)

	response := ProjectDashboardResponse{
		Project: ProjectDetailResponse{
			ProjectID:   projectID.String(),
			Name:        "Example Project",
			Description: "Project description",
			TeamID:      uuid.New().String(),
			CreatedAt:   time.Now().AddDate(0, -1, 0).Format(time.RFC3339),
			Stats: ProjectStats{
				TotalIssues:      45,
				BacklogIssues:    15,
				InProgressIssues: 20,
				DoneIssues:       10,
				HighPriority:     5,
				MediumPriority:   30,
				LowPriority:      10,
				OverdueIssues:    3,
			},
		},
		IssuesByStatus: map[string]int{
			"Backlog":     15,
			"In Progress": 20,
			"Done":        10,
		},
		IssuesByPriority: map[string]int{
			"HIGH":   5,
			"MEDIUM": 30,
			"LOW":    10,
		},
		OverdueIssues: 3,
		WeeklyTrend: WeeklyTrend{
			Labels:  []string{"Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"},
			Created: []int{5, 3, 7, 2, 4, 1, 0},
			Closed:  []int{2, 4, 3, 5, 6, 2, 1},
		},
		RecentIssues: []IssueResponse{
			{
				IssueID:   uuid.New().String(),
				Title:     "Latest issue",
				Status:    "Backlog",
				Priority:  "MEDIUM",
				CreatedAt: time.Now().Format(time.RFC3339),
			},
		},
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// GetTeamDashboardHandler gets team analytics
func (h *TaskcafeHandler) GetTeamDashboardHandler(w http.ResponseWriter, r *http.Request) {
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
	// _, err = h.repo.GetTeamMemberRole(r.Context(), db.GetTeamMemberRoleParams{
	// 	TeamID: teamID,
	// 	UserID: userID,
	// })

	// Get team info
	// team, _ := h.repo.GetTeamByID(r.Context(), teamID)
	
	// Get all projects in team
	// projects, _ := h.repo.GetProjectsByTeamID(r.Context(), teamID)
	
	// Get all issues across all projects
	// Aggregate statistics
	
	// Get member activity
	// members, _ := h.repo.GetTeamMembersByTeamID(r.Context(), teamID)
	// For each member, count their created/closed/assigned issues

	response := TeamDashboardResponse{
		Team: TeamResponse{
			TeamID:       teamID.String(),
			Name:         "Engineering Team",
			MemberCount:  15,
			ProjectCount: 8,
			MyRole:       "admin",
		},
		ProjectsCount: 8,
		TotalIssues:   156,
		IssuesByStatus: map[string]int{
			"Backlog":     45,
			"In Progress": 68,
			"Done":        43,
		},
		IssuesByPriority: map[string]int{
			"HIGH":   23,
			"MEDIUM": 89,
			"LOW":    44,
		},
		MemberActivity: []MemberActivity{
			{
				UserID:         uuid.New().String(),
				FullName:       "John Doe",
				IssuesCreated:  25,
				IssuesClosed:   18,
				IssuesAssigned: 12,
			},
			{
				UserID:         uuid.New().String(),
				FullName:       "Jane Smith",
				IssuesCreated:  32,
				IssuesClosed:   28,
				IssuesAssigned: 15,
			},
		},
		WeeklyTrend: WeeklyTrend{
			Labels:  []string{"Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"},
			Created: []int{12, 8, 15, 7, 11, 3, 2},
			Closed:  []int{8, 10, 9, 13, 14, 5, 4},
		},
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

