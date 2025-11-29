package route

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"regexp"
	"time"

	"github.com/google/uuid"
	"github.com/jordanknott/taskcafe/internal/db"
	"github.com/jordanknott/taskcafe/internal/utils"
	log "github.com/sirupsen/logrus"
	"golang.org/x/crypto/bcrypt"
)

// Validation constants
const (
	MinPasswordLength = 6
	MaxPasswordLength = 100
	MinNameLength     = 1
	MaxNameLength     = 50
	MaxEmailLength    = 255
)

var emailRegex = regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)

// Request/Response types for enhanced auth

type SignUpRequestData struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Name     string `json:"name"`
}

type SignUpResponseData struct {
	UserID string `json:"userID"`
	Email  string `json:"email"`
	Name   string `json:"name"`
}

type LoginRequestDataEnhanced struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type PasswordResetRequestData struct {
	Email string `json:"email"`
}

type PasswordResetResponseData struct {
	Message string `json:"message"`
}

type PasswordResetConfirmData struct {
	Token       string `json:"token"`
	NewPassword string `json:"newPassword"`
}

type RefreshTokenResponseData struct {
	AccessToken string `json:"accessToken"`
	ExpiresAt   string `json:"expiresAt"`
}

type UpdateProfileRequestData struct {
	Name         string  `json:"name"`
	Bio          *string `json:"bio"`
	ProfileImage *string `json:"profileImage"`
}

type UpdateProfileResponseData struct {
	UserID           string  `json:"userID"`
	Email            string  `json:"email"`
	Name             string  `json:"name"`
	Bio              string  `json:"bio"`
	ProfileAvatarURL *string `json:"profileAvatarURL"`
}

type ChangePasswordRequestData struct {
	CurrentPassword string `json:"currentPassword"`
	NewPassword     string `json:"newPassword"`
	ConfirmPassword string `json:"confirmPassword"`
}

type DeleteAccountRequestData struct {
	Password *string `json:"password"` // Optional, only for non-OAuth users
}

type GoogleOAuthRequestData struct {
	IDToken string `json:"idToken"`
}

// Validation helpers

func validateEmail(email string) error {
	if len(email) == 0 {
		return &ValidationError{Field: "email", Message: "Email is required"}
	}
	if len(email) > MaxEmailLength {
		return &ValidationError{Field: "email", Message: "Email must be less than 255 characters"}
	}
	if !emailRegex.MatchString(email) {
		return &ValidationError{Field: "email", Message: "Invalid email format"}
	}
	return nil
}

func validatePassword(password string) error {
	if len(password) < MinPasswordLength {
		return &ValidationError{Field: "password", Message: "Password must be at least 6 characters"}
	}
	if len(password) > MaxPasswordLength {
		return &ValidationError{Field: "password", Message: "Password must be less than 100 characters"}
	}
	return nil
}

func validateName(name string) error {
	if len(name) < MinNameLength {
		return &ValidationError{Field: "name", Message: "Name must be at least 1 character"}
	}
	if len(name) > MaxNameLength {
		return &ValidationError{Field: "name", Message: "Name must be less than 50 characters"}
	}
	return nil
}

type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return e.Message
}

// SignUpHandler handles user registration with email/password
func (h *TaskcafeHandler) SignUpHandler(w http.ResponseWriter, r *http.Request) {
	var requestData SignUpRequestData
	err := json.NewDecoder(r.Body).Decode(&requestData)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid request body"})
		return
	}

	// Validate input
	if err := validateEmail(requestData.Email); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	if err := validatePassword(requestData.Password); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	if err := validateName(requestData.Name); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	// Check if email already exists
	emailExists, err := h.repo.DoesEmailExist(r.Context(), requestData.Email)
	if err != nil {
		log.WithError(err).Error("error checking email existence")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": "Internal server error"})
		return
	}

	if emailExists {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Email already exists"})
		return
	}

	// Generate username from email (before @ symbol) + random suffix if needed
	username := generateUsernameFromEmail(requestData.Email)
	
	// Check if username exists, if so add random suffix
	usernameExists := true
	originalUsername := username
	attempt := 0
	for usernameExists && attempt < 10 {
		exists, err := h.repo.DoesUserExist(r.Context(), db.DoesUserExistParams{
			Email:    requestData.Email,
			Username: username,
		})
		if err != nil {
			log.WithError(err).Error("error checking username existence")
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(map[string]string{"error": "Internal server error"})
			return
		}
		if !exists {
			usernameExists = false
		} else {
			attempt++
			username = originalUsername + uuid.New().String()[:8]
		}
	}

	// Hash password
	hashedPwd, err := bcrypt.GenerateFromPassword([]byte(requestData.Password), 14)
	if err != nil {
		log.WithError(err).Error("error hashing password")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": "Internal server error"})
		return
	}

	// Generate initials from name
	initials := generateInitials(requestData.Name)

	// Create user account
	createdAt := time.Now().UTC()
	user, err := h.repo.CreateUserAccount(r.Context(), db.CreateUserAccountParams{
		FullName:     requestData.Name,
		Initials:     initials,
		Email:        requestData.Email,
		Username:     username,
		CreatedAt:    createdAt,
		PasswordHash: string(hashedPwd),
		RoleCode:     "member",
		Active:       true, // Auto-activate for MVP
	})
	if err != nil {
		log.WithError(err).Error("error creating user account")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": "Internal server error"})
		return
	}

	// Auto-login: Create auth token
	authCreatedAt := time.Now().UTC()
	authExpiresAt := authCreatedAt.Add(24 * time.Hour) // 24 hours as per PRD
	authToken, err := h.repo.CreateAuthToken(r.Context(), db.CreateAuthTokenParams{
		UserID:    user.UserID,
		CreatedAt: authCreatedAt,
		ExpiresAt: authExpiresAt,
	})
	if err != nil {
		log.WithError(err).Error("error creating auth token")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": "Internal server error"})
		return
	}

	// Set cookie
	http.SetCookie(w, &http.Cookie{
		Name:     "authToken",
		Value:    authToken.TokenID.String(),
		Expires:  authExpiresAt,
		Path:     "/",
		HttpOnly: true,
	})

	// Return response
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(SignUpResponseData{
		UserID: user.UserID.String(),
		Email:  user.Email,
		Name:   user.FullName,
	})
}

// LoginHandlerEnhanced handles login with email/password (email-based, not username)
func (h *TaskcafeHandler) LoginHandlerEnhanced(w http.ResponseWriter, r *http.Request) {
	var requestData LoginRequestDataEnhanced
	err := json.NewDecoder(r.Body).Decode(&requestData)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid request body"})
		return
	}

	// Validate input
	if err := validateEmail(requestData.Email); err != nil {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]string{"error": "Email or password is incorrect"})
		return
	}

	if requestData.Password == "" {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]string{"error": "Email or password is incorrect"})
		return
	}

	// Get user by email
	user, err := h.repo.GetActiveUserAccountByEmail(r.Context(), requestData.Email)
	if err != nil {
		if err == sql.ErrNoRows {
			log.WithFields(log.Fields{
				"email": requestData.Email,
			}).Warn("user account not found or deleted")
		} else {
			log.WithError(err).Error("error retrieving user account")
		}
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]string{"error": "Email or password is incorrect"})
		return
	}

	// Check if user is active
	if !user.Active {
		log.WithFields(log.Fields{
			"email": requestData.Email,
		}).Warn("attempt to login with inactive user")
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]string{"error": "Email or password is incorrect"})
		return
	}

	// Check if user has a password (not OAuth-only user)
	if !user.PasswordHash.Valid {
		log.WithFields(log.Fields{
			"email": requestData.Email,
		}).Warn("attempt to login with OAuth-only account using password")
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]string{"error": "This account uses OAuth authentication"})
		return
	}

	// Verify password
	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash.String), []byte(requestData.Password))
	if err != nil {
		log.WithFields(log.Fields{
			"email": requestData.Email,
		}).Warn("password incorrect for user")
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]string{"error": "Email or password is incorrect"})
		return
	}

	// Create auth token
	authCreatedAt := time.Now().UTC()
	authExpiresAt := authCreatedAt.Add(24 * time.Hour) // 24 hours as per PRD
	authToken, err := h.repo.CreateAuthToken(r.Context(), db.CreateAuthTokenParams{
		UserID:    user.UserID,
		CreatedAt: authCreatedAt,
		ExpiresAt: authExpiresAt,
	})
	if err != nil {
		log.WithError(err).Error("error creating auth token")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": "Internal server error"})
		return
	}

	// Set cookie
	http.SetCookie(w, &http.Cookie{
		Name:     "authToken",
		Value:    authToken.TokenID.String(),
		Expires:  authExpiresAt,
		Path:     "/",
		HttpOnly: true,
	})

	// Return response
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(LoginResponseData{
		Complete: true,
		UserID:   authToken.UserID.String(),
	})
}

// RequestPasswordResetHandler initiates password reset flow
func (h *TaskcafeHandler) RequestPasswordResetHandler(w http.ResponseWriter, r *http.Request) {
	var requestData PasswordResetRequestData
	err := json.NewDecoder(r.Body).Decode(&requestData)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid request body"})
		return
	}

	// Validate email
	if err := validateEmail(requestData.Email); err != nil {
		// Return success even if email doesn't exist (security best practice)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(PasswordResetResponseData{
			Message: "If the email exists, a password reset link has been sent",
		})
		return
	}

	// Get user by email
	user, err := h.repo.GetActiveUserAccountByEmail(r.Context(), requestData.Email)
	if err != nil {
		if err == sql.ErrNoRows {
			// Don't reveal that user doesn't exist
			log.WithField("email", requestData.Email).Info("password reset requested for non-existent email")
		} else {
			log.WithError(err).Error("error retrieving user account")
		}
		// Return success message anyway
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(PasswordResetResponseData{
			Message: "If the email exists, a password reset link has been sent",
		})
		return
	}

	// Check if user has password (not OAuth-only)
	if !user.PasswordHash.Valid {
		log.WithField("email", requestData.Email).Warn("password reset requested for OAuth-only account")
		// Return success message anyway
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(PasswordResetResponseData{
			Message: "If the email exists, a password reset link has been sent",
		})
		return
	}

	// Delete any existing password reset tokens for this user
	err = h.repo.DeletePasswordResetTokensByUserID(r.Context(), user.UserID)
	if err != nil {
		log.WithError(err).Error("error deleting existing password reset tokens")
	}

	// Create password reset token (expires in 1 hour as per PRD)
	createdAt := time.Now().UTC()
	expiresAt := createdAt.Add(1 * time.Hour)
	resetToken, err := h.repo.CreatePasswordResetToken(r.Context(), db.CreatePasswordResetTokenParams{
		UserID:    user.UserID,
		CreatedAt: createdAt,
		ExpiresAt: expiresAt,
	})
	if err != nil {
		log.WithError(err).Error("error creating password reset token")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": "Internal server error"})
		return
	}

	// Send password reset email
	err = utils.SendPasswordResetEmail(h.AppConfig.Email, utils.PasswordResetEmail{
		ResetToken: resetToken.ResetTokenID.String(),
		FullName:   user.FullName,
		To:         user.Email,
	})
	if err != nil {
		log.WithError(err).Error("error sending password reset email")
		// Still return success to user for security
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(PasswordResetResponseData{
		Message: "If the email exists, a password reset link has been sent",
	})
}

// ConfirmPasswordResetHandler completes the password reset
func (h *TaskcafeHandler) ConfirmPasswordResetHandler(w http.ResponseWriter, r *http.Request) {
	var requestData PasswordResetConfirmData
	err := json.NewDecoder(r.Body).Decode(&requestData)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid request body"})
		return
	}

	// Validate new password
	if err := validatePassword(requestData.NewPassword); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	// Parse token
	tokenID, err := uuid.Parse(requestData.Token)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid reset token"})
		return
	}

	// Get reset token
	resetToken, err := h.repo.GetPasswordResetTokenByID(r.Context(), tokenID)
	if err != nil {
		if err == sql.ErrNoRows {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]string{"error": "Invalid or expired reset token"})
			return
		}
		log.WithError(err).Error("error retrieving password reset token")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": "Internal server error"})
		return
	}

	// Check if token has expired
	if time.Now().UTC().After(resetToken.ExpiresAt) {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Reset token has expired"})
		return
	}

	// Hash new password
	hashedPwd, err := bcrypt.GenerateFromPassword([]byte(requestData.NewPassword), 14)
	if err != nil {
		log.WithError(err).Error("error hashing password")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": "Internal server error"})
		return
	}

	// Update user password
	_, err = h.repo.SetUserPassword(r.Context(), db.SetUserPasswordParams{
		UserID:       resetToken.UserID,
		PasswordHash: string(hashedPwd),
	})
	if err != nil {
		log.WithError(err).Error("error updating user password")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": "Internal server error"})
		return
	}

	// Delete the reset token
	err = h.repo.DeletePasswordResetToken(r.Context(), resetToken.ResetTokenID)
	if err != nil {
		log.WithError(err).Error("error deleting password reset token")
		// Continue anyway
	}

	// Delete all auth tokens for the user (log them out everywhere)
	err = h.repo.DeleteAuthTokenByUserID(r.Context(), resetToken.UserID)
	if err != nil {
		log.WithError(err).Error("error deleting auth tokens")
		// Continue anyway
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"message": "Password reset successful"})
}

// RefreshTokenHandler refreshes the auth token
func (h *TaskcafeHandler) RefreshTokenHandler(w http.ResponseWriter, r *http.Request) {
	c, err := r.Cookie("authToken")
	if err != nil {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]string{"error": "No auth token provided"})
		return
	}

	authTokenID := uuid.MustParse(c.Value)
	token, err := h.repo.GetAuthTokenByID(r.Context(), authTokenID)
	if err != nil {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid auth token"})
		return
	}

	// Check if token has expired
	if time.Now().UTC().After(token.ExpiresAt) {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]string{"error": "Auth token has expired"})
		return
	}

	// Delete old token
	err = h.repo.DeleteAuthTokenByID(r.Context(), token.TokenID)
	if err != nil {
		log.WithError(err).Error("error deleting old auth token")
	}

	// Create new auth token
	authCreatedAt := time.Now().UTC()
	authExpiresAt := authCreatedAt.Add(24 * time.Hour)
	newAuthToken, err := h.repo.CreateAuthToken(r.Context(), db.CreateAuthTokenParams{
		UserID:    token.UserID,
		CreatedAt: authCreatedAt,
		ExpiresAt: authExpiresAt,
	})
	if err != nil {
		log.WithError(err).Error("error creating new auth token")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": "Internal server error"})
		return
	}

	// Set new cookie
	http.SetCookie(w, &http.Cookie{
		Name:     "authToken",
		Value:    newAuthToken.TokenID.String(),
		Expires:  authExpiresAt,
		Path:     "/",
		HttpOnly: true,
	})

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(RefreshTokenResponseData{
		AccessToken: newAuthToken.TokenID.String(),
		ExpiresAt:   authExpiresAt.Format(time.RFC3339),
	})
}

// Helper functions

func generateUsernameFromEmail(email string) string {
	// Extract part before @ and sanitize
	parts := regexp.MustCompile(`@`).Split(email, 2)
	if len(parts) > 0 {
		// Remove any special characters
		username := regexp.MustCompile(`[^a-zA-Z0-9_]`).ReplaceAllString(parts[0], "")
		if len(username) > 0 {
			return username
		}
	}
	return "user" + uuid.New().String()[:8]
}

func generateInitials(name string) string {
	parts := regexp.MustCompile(`\s+`).Split(name, -1)
	initials := ""
	for i, part := range parts {
		if i >= 2 || len(part) == 0 {
			break
		}
		initials += string(part[0])
	}
	if initials == "" {
		initials = "U"
	}
	return initials
}

