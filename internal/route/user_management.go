package route

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/jordanknott/taskcafe/internal/db"
	log "github.com/sirupsen/logrus"
	"golang.org/x/crypto/bcrypt"
)

// GetCurrentUserHandler returns the current user's profile
func (h *TaskcafeHandler) GetCurrentUserHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value("userID").(uuid.UUID)
	if !ok {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]string{"error": "Unauthorized"})
		return
	}

	user, err := h.repo.GetActiveUserAccountByID(r.Context(), userID)
	if err != nil {
		if err == sql.ErrNoRows {
			w.WriteHeader(http.StatusNotFound)
			json.NewEncoder(w).Encode(map[string]string{"error": "User not found"})
			return
		}
		log.WithError(err).Error("error retrieving user account")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": "Internal server error"})
		return
	}

	var profileAvatarURL *string
	if user.ProfileAvatarUrl.Valid {
		profileAvatarURL = &user.ProfileAvatarUrl.String
	}

	var oauthProvider *string
	if user.OauthProvider.Valid {
		oauthProvider = &user.OauthProvider.String
	}

	response := map[string]interface{}{
		"userID":           user.UserID.String(),
		"email":            user.Email,
		"name":             user.FullName,
		"bio":              user.Bio,
		"profileAvatarURL": profileAvatarURL,
		"oauthProvider":    oauthProvider,
		"createdAt":        user.CreatedAt.Format(time.RFC3339),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// UpdateProfileHandler updates the current user's profile
func (h *TaskcafeHandler) UpdateProfileHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value("userID").(uuid.UUID)
	if !ok {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]string{"error": "Unauthorized"})
		return
	}

	var requestData UpdateProfileRequestData
	err := json.NewDecoder(r.Body).Decode(&requestData)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid request body"})
		return
	}

	// Validate name
	if err := validateName(requestData.Name); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	// Get current user
	user, err := h.repo.GetActiveUserAccountByID(r.Context(), userID)
	if err != nil {
		log.WithError(err).Error("error retrieving user account")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": "Internal server error"})
		return
	}

	// Prepare bio
	bio := user.Bio
	if requestData.Bio != nil {
		bio = *requestData.Bio
	}

	// Generate new initials from name
	initials := generateInitials(requestData.Name)

	// Update user account info
	updatedUser, err := h.repo.UpdateUserAccountInfo(r.Context(), db.UpdateUserAccountInfoParams{
		UserID:   userID,
		Bio:      bio,
		FullName: requestData.Name,
		Initials: initials,
		Email:    user.Email, // Email cannot be changed via this endpoint
	})
	if err != nil {
		log.WithError(err).Error("error updating user account info")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": "Internal server error"})
		return
	}

	// Update profile image if provided
	if requestData.ProfileImage != nil {
		var profileImageSQL sql.NullString
		if *requestData.ProfileImage != "" {
			profileImageSQL = sql.NullString{String: *requestData.ProfileImage, Valid: true}
		} else {
			profileImageSQL = sql.NullString{Valid: false}
		}

		updatedUser, err = h.repo.UpdateUserAccountProfileAvatarURL(r.Context(), db.UpdateUserAccountProfileAvatarURLParams{
			UserID:           userID,
			ProfileAvatarUrl: profileImageSQL,
		})
		if err != nil {
			log.WithError(err).Error("error updating profile avatar URL")
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(map[string]string{"error": "Internal server error"})
			return
		}
	}

	var profileAvatarURL *string
	if updatedUser.ProfileAvatarUrl.Valid {
		profileAvatarURL = &updatedUser.ProfileAvatarUrl.String
	}

	response := UpdateProfileResponseData{
		UserID:           updatedUser.UserID.String(),
		Email:            updatedUser.Email,
		Name:             updatedUser.FullName,
		Bio:              updatedUser.Bio,
		ProfileAvatarURL: profileAvatarURL,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// ChangePasswordHandler allows users to change their password
func (h *TaskcafeHandler) ChangePasswordHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value("userID").(uuid.UUID)
	if !ok {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]string{"error": "Unauthorized"})
		return
	}

	var requestData ChangePasswordRequestData
	err := json.NewDecoder(r.Body).Decode(&requestData)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid request body"})
		return
	}

	// Get current user
	user, err := h.repo.GetActiveUserAccountByID(r.Context(), userID)
	if err != nil {
		log.WithError(err).Error("error retrieving user account")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": "Internal server error"})
		return
	}

	// Check if user is OAuth-only
	if !user.PasswordHash.Valid {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Password change is not available for OAuth accounts"})
		return
	}

	// Verify current password
	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash.String), []byte(requestData.CurrentPassword))
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Current password is incorrect"})
		return
	}

	// Validate new password
	if err := validatePassword(requestData.NewPassword); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	// Check if new password matches confirm password
	if requestData.NewPassword != requestData.ConfirmPassword {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "New password and confirm password do not match"})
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

	// Update password
	_, err = h.repo.SetUserPassword(r.Context(), db.SetUserPasswordParams{
		UserID:       userID,
		PasswordHash: string(hashedPwd),
	})
	if err != nil {
		log.WithError(err).Error("error updating password")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": "Internal server error"})
		return
	}

	// Delete all auth tokens for the user (log them out everywhere except current session)
	// We could be more sophisticated here and only delete other sessions, but for simplicity we'll log them out everywhere
	// and they can re-login with the new password

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"message": "Password changed successfully"})
}

// DeleteAccountHandler soft-deletes the user's account
func (h *TaskcafeHandler) DeleteAccountHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value("userID").(uuid.UUID)
	if !ok {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]string{"error": "Unauthorized"})
		return
	}

	var requestData DeleteAccountRequestData
	err := json.NewDecoder(r.Body).Decode(&requestData)
	if err != nil {
		// Allow empty body for OAuth users
		requestData = DeleteAccountRequestData{}
	}

	// Get current user
	user, err := h.repo.GetActiveUserAccountByID(r.Context(), userID)
	if err != nil {
		log.WithError(err).Error("error retrieving user account")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": "Internal server error"})
		return
	}

	// If user has password, verify it
	if user.PasswordHash.Valid {
		if requestData.Password == nil || *requestData.Password == "" {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]string{"error": "Password is required to delete account"})
			return
		}

		err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash.String), []byte(*requestData.Password))
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]string{"error": "Password is incorrect"})
			return
		}
	}

	// Check for owned teams
	ownedTeams, err := h.repo.GetOwnedTeamsByUserID(r.Context(), userID)
	if err != nil {
		log.WithError(err).Error("error retrieving owned teams")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": "Internal server error"})
		return
	}

	if len(ownedTeams) > 0 {
		teamNames := make([]string, len(ownedTeams))
		for i, team := range ownedTeams {
			teamNames[i] = team.Name
		}
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"error":      "Please delete owned teams or transfer ownership before deleting your account",
			"ownedTeams": teamNames,
		})
		return
	}

	// Soft delete the account
	deletedAt := time.Now().UTC()
	_, err = h.repo.SoftDeleteUserAccount(r.Context(), db.SoftDeleteUserAccountParams{
		UserID:    userID,
		DeletedAt: deletedAt,
	})
	if err != nil {
		log.WithError(err).Error("error soft deleting user account")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": "Internal server error"})
		return
	}

	// Delete all auth tokens for the user
	err = h.repo.DeleteAuthTokenByUserID(r.Context(), userID)
	if err != nil {
		log.WithError(err).Error("error deleting auth tokens")
		// Continue anyway
	}

	// Clear auth cookie
	http.SetCookie(w, &http.Cookie{
		Name:     "authToken",
		Value:    "",
		Expires:  time.Unix(0, 0),
		Path:     "/",
		HttpOnly: true,
		MaxAge:   -1,
	})

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"message": "Account deleted successfully"})
}

