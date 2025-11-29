package route

import (
	"net/http"
	"time"

	"github.com/RichardKnop/machinery/v1"
	"github.com/go-chi/chi"
	"github.com/go-chi/chi/middleware"
	"github.com/go-chi/cors"
	"github.com/go-redis/redis/v8"
	"github.com/jmoiron/sqlx"
	log "github.com/sirupsen/logrus"

	"os"
	"path/filepath"

	"github.com/jordanknott/taskcafe/internal/config"
	"github.com/jordanknott/taskcafe/internal/db"
	"github.com/jordanknott/taskcafe/internal/frontend"
	"github.com/jordanknott/taskcafe/internal/graph"
	"github.com/jordanknott/taskcafe/internal/jobs"
	"github.com/jordanknott/taskcafe/internal/logger"
)

// FrontendHandler serves an embed React client through chi
type FrontendHandler struct {
	staticPath string
	indexPath  string
}

// IsDir checks if the given file is a directory
func IsDir(f http.File) bool {
	fi, err := f.Stat()
	if err != nil {
		return false
	}
	return fi.IsDir()
}

// ServeHTTP attempts to serve a requested file for the embedded React client
func (h FrontendHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path, err := filepath.Abs(r.URL.Path)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	f, err := frontend.Frontend.Open(path)
	if os.IsNotExist(err) || IsDir(f) {
		index, err := frontend.Frontend.Open("index.html")
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		http.ServeContent(w, r, "index.html", time.Now(), index)
		return
	} else if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	http.ServeContent(w, r, path, time.Now(), f)
}

// TaskcafeHandler contains all the route handlers
type TaskcafeHandler struct {
	repo      db.Repository
	AppConfig config.AppConfig
}

// NewRouter creates a new router for chi
func NewRouter(dbConnection *sqlx.DB, redisClient *redis.Client, jobServer *machinery.Server, appConfig config.AppConfig) (chi.Router, error) {
	formatter := new(log.TextFormatter)
	formatter.TimestampFormat = "02-01-2006 15:04:05"
	formatter.FullTimestamp = true

	routerLogger := log.New()
	routerLogger.SetLevel(log.InfoLevel)
	routerLogger.Formatter = formatter
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(logger.NewStructuredLogger(routerLogger))
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(60 * time.Second))

	r.Use(cors.Handler(cors.Options{
		// AllowedOrigins:   []string{"https://foo.com"}, // Use this to allow specific origin hosts
		AllowedOrigins: []string{"https://*", "http://*"},
		// AllowOriginFunc:  func(r *http.Request, origin string) bool { return true },
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Cookie", "Content-Type", "X-CSRF-Token"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: true,
		MaxAge:           300, // Maximum value not ignored by any of major browsers
	}))

	repository := db.NewRepository(dbConnection)
	taskcafeHandler := TaskcafeHandler{*repository, appConfig}

	var imgServer = http.FileServer(http.Dir("./uploads/"))
	r.Group(func(mux chi.Router) {
		mux.Mount("/auth", authResource{}.Routes(taskcafeHandler))
		mux.Handle("/__graphql", graph.NewPlaygroundHandler("/graphql"))
		mux.Mount("/uploads/", http.StripPrefix("/uploads/", imgServer))
		mux.Post("/auth/confirm", taskcafeHandler.ConfirmUser)
		mux.Post("/auth/register", taskcafeHandler.RegisterUser)
		
		// Enhanced authentication endpoints
		mux.Post("/auth/signup", taskcafeHandler.SignUpHandler)
		mux.Post("/auth/login-email", taskcafeHandler.LoginHandlerEnhanced)
		mux.Post("/auth/password/reset", taskcafeHandler.RequestPasswordResetHandler)
		mux.Post("/auth/password/reset/confirm", taskcafeHandler.ConfirmPasswordResetHandler)
		mux.Post("/auth/google", taskcafeHandler.GoogleOAuthHandler)
		
		mux.Get("/settings", taskcafeHandler.PublicSettings)
		mux.Post("/logger", taskcafeHandler.HandleClientLog)
	})
	auth := AuthenticationMiddleware{*repository}
	jobQueue := jobs.JobQueue{
		Repository: *repository,
		AppConfig:  appConfig,
		Server:     jobServer,
	}
	r.Group(func(mux chi.Router) {
		mux.Use(auth.Middleware)
		
		// Token refresh endpoint
		mux.Post("/auth/refresh", taskcafeHandler.RefreshTokenHandler)
		
		// User management endpoints
		mux.Get("/users/me", taskcafeHandler.GetCurrentUserHandler)
		mux.Put("/users/me", taskcafeHandler.UpdateProfileHandler)
		mux.Post("/users/me/password", taskcafeHandler.ChangePasswordHandler)
		mux.Delete("/users/me", taskcafeHandler.DeleteAccountHandler)
		mux.Post("/users/me/avatar", taskcafeHandler.ProfileImageUpload)
		
		// Team management endpoints (FR-010 to FR-019)
		mux.Post("/teams", taskcafeHandler.CreateTeamHandler)
		mux.Get("/teams", taskcafeHandler.GetMyTeamsHandler)
		mux.Get("/teams/{teamID}", taskcafeHandler.GetTeamDetailsHandler)
		mux.Put("/teams/{teamID}", taskcafeHandler.UpdateTeamHandler)
		mux.Delete("/teams/{teamID}", taskcafeHandler.DeleteTeamHandler)
		mux.Post("/teams/{teamID}/invite", taskcafeHandler.InviteMemberHandler)
		mux.Delete("/teams/{teamID}/members/{memberID}", taskcafeHandler.KickMemberHandler)
		mux.Post("/teams/{teamID}/leave", taskcafeHandler.LeaveTeamHandler)
		mux.Put("/teams/{teamID}/members/{memberID}/role", taskcafeHandler.ChangeRoleHandler)
		mux.Post("/teams/{teamID}/transfer-owner", taskcafeHandler.TransferOwnershipHandler)
		mux.Get("/teams/{teamID}/activity", taskcafeHandler.GetTeamActivityHandler)
		
		// Project management endpoints (FR-020 to FR-027)
		mux.Post("/teams/{teamID}/projects", taskcafeHandler.CreateProjectHandler)
		mux.Get("/teams/{teamID}/projects", taskcafeHandler.GetTeamProjectsHandler)
		mux.Get("/projects/{projectID}", taskcafeHandler.GetProjectDetailHandler)
		mux.Put("/projects/{projectID}", taskcafeHandler.UpdateProjectHandler)
		mux.Delete("/projects/{projectID}", taskcafeHandler.DeleteProjectHandler)
		mux.Post("/projects/{projectID}/archive", taskcafeHandler.ArchiveProjectHandler)
		mux.Post("/projects/{projectID}/unarchive", taskcafeHandler.UnarchiveProjectHandler)
		mux.Post("/projects/{projectID}/favorite", taskcafeHandler.ToggleFavoriteHandler)
		
		// Issue management endpoints (FR-030 to FR-039)
		mux.Post("/projects/{projectID}/issues", taskcafeHandler.CreateIssueHandler)
		mux.Get("/projects/{projectID}/issues", taskcafeHandler.GetProjectIssuesHandler)
		mux.Get("/issues/{issueID}", taskcafeHandler.GetIssueDetailHandler)
		mux.Put("/issues/{issueID}", taskcafeHandler.UpdateIssueHandler)
		mux.Delete("/issues/{issueID}", taskcafeHandler.DeleteIssueHandler)
		mux.Get("/issues/{issueID}/history", taskcafeHandler.GetIssueHistoryHandler)
		
		// Notification endpoints
		mux.Get("/notifications", taskcafeHandler.GetNotificationsHandler)
		mux.Get("/notifications/unread", taskcafeHandler.GetUnreadNotificationsHandler)
		mux.Get("/notifications/unread/count", taskcafeHandler.GetUnreadCountHandler)
		mux.Post("/notifications/{notificationID}/read", taskcafeHandler.MarkNotificationAsReadHandler)
		mux.Post("/notifications/read", taskcafeHandler.MarkAllAsReadHandler)
		
		// Dashboard/Analytics endpoints
		mux.Get("/dashboard/me", taskcafeHandler.GetPersonalDashboardHandler)
		mux.Get("/dashboard/project/{projectID}", taskcafeHandler.GetProjectDashboardHandler)
		mux.Get("/dashboard/team/{teamID}", taskcafeHandler.GetTeamDashboardHandler)
		
		mux.Mount("/graphql", graph.NewHandler(*repository, appConfig, jobQueue, redisClient))
	})

	frontend := FrontendHandler{staticPath: "build", indexPath: "index.html"}
	r.Handle("/*", frontend)

	return r, nil
}
