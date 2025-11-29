package route

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/jordanknott/taskcafe/internal/db"
	log "github.com/sirupsen/logrus"
)

// GoogleOAuthHandler handles Google OAuth authentication
func (h *TaskcafeHandler) GoogleOAuthHandler(w http.ResponseWriter, r *http.Request) {
	var requestData GoogleOAuthRequestData
	err := json.NewDecoder(r.Body).Decode(&requestData)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid request body"})
		return
	}

	// Validate the Google ID token
	googleUser, err := verifyGoogleIDToken(requestData.IDToken)
	if err != nil {
		log.WithError(err).Error("error verifying Google ID token")
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid Google ID token"})
		return
	}

	// Check if user already exists with this Google OAuth ID
	existingUser, err := h.repo.GetUserAccountByOAuth(r.Context(), db.GetUserAccountByOAuthParams{
		OauthProvider: sql.NullString{String: "google", Valid: true},
		OauthID:       sql.NullString{String: googleUser.Sub, Valid: true},
	})

	var user db.UserAccount
	if err == sql.ErrNoRows {
		// User doesn't exist, create new account
		// Check if email already exists (from regular signup)
		emailExists, err := h.repo.DoesEmailExist(r.Context(), googleUser.Email)
		if err != nil {
			log.WithError(err).Error("error checking email existence")
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(map[string]string{"error": "Internal server error"})
			return
		}

		if emailExists {
			// Email exists with regular account - don't allow OAuth login
			// As per PRD: "Account merging for same email between regular signup and Google login is not considered"
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]string{
				"error": "An account with this email already exists. Please login with email and password.",
			})
			return
		}

		// Generate username from email
		username := generateUsernameFromEmail(googleUser.Email)
		
		// Ensure username is unique
		usernameExists := true
		originalUsername := username
		attempt := 0
		for usernameExists && attempt < 10 {
			exists, err := h.repo.DoesUserExist(r.Context(), db.DoesUserExistParams{
				Email:    googleUser.Email,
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

		// Generate initials
		initials := generateInitials(googleUser.Name)

		// Create user account with OAuth
		createdAt := time.Now().UTC()
		user, err = h.repo.CreateUserAccountWithOAuth(r.Context(), db.CreateUserAccountWithOAuthParams{
			FullName:      googleUser.Name,
			Email:         googleUser.Email,
			Username:      username,
			CreatedAt:     createdAt,
			RoleCode:      "member",
			Active:        true,
			OauthProvider: "google",
			OauthID:       googleUser.Sub,
			Initials:      initials,
		})
		if err != nil {
			log.WithError(err).Error("error creating user account with OAuth")
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(map[string]string{"error": "Internal server error"})
			return
		}

		// Optionally set profile picture from Google
		if googleUser.Picture != "" {
			_, err = h.repo.UpdateUserAccountProfileAvatarURL(r.Context(), db.UpdateUserAccountProfileAvatarURLParams{
				UserID:           user.UserID,
				ProfileAvatarUrl: sql.NullString{String: googleUser.Picture, Valid: true},
			})
			if err != nil {
				log.WithError(err).Warn("error setting profile picture from Google")
				// Continue anyway
			}
		}

		log.WithFields(log.Fields{
			"userID": user.UserID.String(),
			"email":  user.Email,
		}).Info("created new user via Google OAuth")

	} else if err != nil {
		log.WithError(err).Error("error retrieving user by OAuth")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": "Internal server error"})
		return
	} else {
		// User exists, check if account is active and not deleted
		if existingUser.DeletedAt.Valid {
			w.WriteHeader(http.StatusUnauthorized)
			json.NewEncoder(w).Encode(map[string]string{"error": "Account has been deleted"})
			return
		}

		if !existingUser.Active {
			w.WriteHeader(http.StatusUnauthorized)
			json.NewEncoder(w).Encode(map[string]string{"error": "Account is not active"})
			return
		}

		user = existingUser
		log.WithFields(log.Fields{
			"userID": user.UserID.String(),
			"email":  user.Email,
		}).Info("existing user logged in via Google OAuth")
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

// GoogleUserInfo represents the user info from Google
type GoogleUserInfo struct {
	Sub           string `json:"sub"`
	Name          string `json:"name"`
	GivenName     string `json:"given_name"`
	FamilyName    string `json:"family_name"`
	Picture       string `json:"picture"`
	Email         string `json:"email"`
	EmailVerified bool   `json:"email_verified"`
	Locale        string `json:"locale"`
}

// verifyGoogleIDToken verifies a Google ID token and returns user info
// This is a simplified implementation. In production, you should use the official Google API client library
// or verify the JWT signature properly
func verifyGoogleIDToken(idToken string) (*GoogleUserInfo, error) {
	// Use Google's tokeninfo endpoint to verify the token
	// In production, you should cache public keys and verify the JWT signature locally
	url := fmt.Sprintf("https://oauth2.googleapis.com/tokeninfo?id_token=%s", idToken)
	
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("error creating request: %w", err)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("error verifying token: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := ioutil.ReadAll(resp.Body)
		return nil, fmt.Errorf("invalid token, status: %d, body: %s", resp.StatusCode, string(body))
	}

	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("error reading response: %w", err)
	}

	var userInfo GoogleUserInfo
	err = json.Unmarshal(body, &userInfo)
	if err != nil {
		return nil, fmt.Errorf("error parsing response: %w", err)
	}

	// Verify email is verified
	if !userInfo.EmailVerified {
		return nil, fmt.Errorf("email not verified")
	}

	return &userInfo, nil
}

