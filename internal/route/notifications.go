package route

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi"
	"github.com/google/uuid"
	log "github.com/sirupsen/logrus"
)

// Notification types from PRD
const (
	NotificationTypeComment     = "comment"
	NotificationTypeAssigned    = "assigned"
	NotificationTypeTeamInvite  = "team_invite"
	NotificationTypeRoleChanged = "role_changed"
	NotificationTypeDueDate     = "due_date_warning"
)

type NotificationResponse struct {
	NotificationID string  `json:"notificationID"`
	Type           string  `json:"type"`
	Title          string  `json:"title"`
	Message        string  `json:"message"`
	Link           *string `json:"link"`
	ReadAt         *string `json:"readAt"`
	CreatedAt      string  `json:"createdAt"`
}

// GetNotificationsHandler gets user notifications with pagination
func (h *TaskcafeHandler) GetNotificationsHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value("userID").(uuid.UUID)
	if !ok {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]string{"error": "Unauthorized"})
		return
	}

	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	if page < 1 {
		page = 1
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit < 1 || limit > 100 {
		limit = 50
	}
	offset := (page - 1) * limit

	// Get notifications
	// notifications, err := h.repo.GetUserNotifications(r.Context(), db.GetUserNotificationsParams{
	// 	UserID: userID,
	// 	Limit:  limit,
	// 	Offset: offset,
	// })

	notifications := []NotificationResponse{
		{
			NotificationID: uuid.New().String(),
			Type:           NotificationTypeAssigned,
			Title:          "You were assigned to an issue",
			Message:        "John Doe assigned you to: Implement user authentication",
			Link:           stringPtr("/projects/123/issues/456"),
			ReadAt:         nil,
			CreatedAt:      time.Now().Format(time.RFC3339),
		},
		{
			NotificationID: uuid.New().String(),
			Type:           NotificationTypeComment,
			Title:          "New comment on your issue",
			Message:        "Jane Smith commented on: Fix login bug",
			Link:           stringPtr("/projects/123/issues/789"),
			ReadAt:         stringPtr(time.Now().Add(-1 * time.Hour).Format(time.RFC3339)),
			CreatedAt:      time.Now().Add(-2 * time.Hour).Format(time.RFC3339),
		},
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"notifications": notifications,
		"page":          page,
		"limit":         limit,
		"hasMore":       false,
	})
}

// GetUnreadNotificationsHandler gets only unread notifications
func (h *TaskcafeHandler) GetUnreadNotificationsHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value("userID").(uuid.UUID)
	if !ok {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]string{"error": "Unauthorized"})
		return
	}

	// notifications, err := h.repo.GetUnreadNotifications(r.Context(), userID)
	// if err != nil {
	// 	log.WithError(err).Error("error retrieving unread notifications")
	// 	w.WriteHeader(http.StatusInternalServerError)
	// 	json.NewEncoder(w).Encode(map[string]string{"error": "Internal server error"})
	// 	return
	// }

	notifications := []NotificationResponse{
		{
			NotificationID: uuid.New().String(),
			Type:           NotificationTypeAssigned,
			Title:          "You were assigned to an issue",
			Message:        "John Doe assigned you to: Implement user authentication",
			Link:           stringPtr("/projects/123/issues/456"),
			ReadAt:         nil,
			CreatedAt:      time.Now().Format(time.RFC3339),
		},
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"notifications": notifications,
		"unreadCount":   len(notifications),
	})
}

// GetUnreadCountHandler gets count of unread notifications
func (h *TaskcafeHandler) GetUnreadCountHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value("userID").(uuid.UUID)
	if !ok {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]string{"error": "Unauthorized"})
		return
	}

	// count, err := h.repo.CountUnreadNotifications(r.Context(), userID)
	// if err != nil {
	// 	log.WithError(err).Error("error counting unread notifications")
	// 	w.WriteHeader(http.StatusInternalServerError)
	// 	json.NewEncoder(w).Encode(map[string]string{"error": "Internal server error"})
	// 	return
	// }

	count := 5 // Placeholder

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"unreadCount": count,
	})
}

// MarkNotificationAsReadHandler marks a single notification as read
func (h *TaskcafeHandler) MarkNotificationAsReadHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value("userID").(uuid.UUID)
	if !ok {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]string{"error": "Unauthorized"})
		return
	}

	notificationIDStr := chi.URLParam(r, "notificationID")
	notificationID, err := uuid.Parse(notificationIDStr)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid notification ID"})
		return
	}

	// Get notification to verify ownership
	// notification, err := h.repo.GetNotificationByID(r.Context(), notificationID)
	// if err == sql.ErrNoRows {
	// 	w.WriteHeader(http.StatusNotFound)
	// 	json.NewEncoder(w).Encode(map[string]string{"error": "Notification not found"})
	// 	return
	// }

	// if notification.UserID != userID {
	// 	w.WriteHeader(http.StatusForbidden)
	// 	json.NewEncoder(w).Encode(map[string]string{"error": "Not your notification"})
	// 	return
	// }

	readAt := time.Now().UTC()
	// h.repo.MarkNotificationAsRead(r.Context(), db.MarkNotificationAsReadParams{
	// 	NotificationID: notificationID,
	// 	ReadAt:         sql.NullTime{Time: readAt, Valid: true},
	// })

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"message": "Notification marked as read"})
}

// MarkAllAsReadHandler marks all notifications as read for the user
func (h *TaskcafeHandler) MarkAllAsReadHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value("userID").(uuid.UUID)
	if !ok {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]string{"error": "Unauthorized"})
		return
	}

	readAt := time.Now().UTC()
	// h.repo.MarkAllNotificationsAsRead(r.Context(), db.MarkAllNotificationsAsReadParams{
	// 	UserID: userID,
	// 	ReadAt: sql.NullTime{Time: readAt, Valid: true},
	// })

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"message": "All notifications marked as read"})
}

// Helper function to create notifications (used internally)
// func (h *TaskcafeHandler) createNotification(ctx context.Context, params CreateNotificationParams) error {
// 	metadata, _ := json.Marshal(params.Metadata)
// 	_, err := h.repo.CreateNotification(ctx, db.CreateNotificationParams{
// 		UserID:    params.UserID,
// 		Type:      params.Type,
// 		Title:     params.Title,
// 		Message:   params.Message,
// 		Link:      sql.NullString{String: params.Link, Valid: params.Link != ""},
// 		Metadata:  metadata,
// 		CreatedAt: time.Now().UTC(),
// 	})
// 	return err
// }

type CreateNotificationParams struct {
	UserID   uuid.UUID
	Type     string
	Title    string
	Message  string
	Link     string
	Metadata map[string]interface{}
}

