package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"project250/backend/internal/middleware"

	"github.com/jackc/pgx/v5/pgxpool"
)

type profileResponse struct {
	ID         int64  `json:"id"`
	FullName   string `json:"full_name"`
	Username   string `json:"username"`
	Email      string `json:"email"`
	Bio        string `json:"bio"`
	AvatarURL  string `json:"avatar_url"`
	Role       string `json:"role"`
	IsVerified bool   `json:"is_verified"`
}

type updateProfileRequest struct {
	FullName  string `json:"full_name"`
	Bio       string `json:"bio"`
	AvatarURL string `json:"avatar_url"`
}

func GetProfile(db *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, ok := middleware.UserFromContext(r.Context())
		if !ok {
			writeError(w, http.StatusUnauthorized, "Unauthorized")
			return
		}

		userID, err := strconv.ParseInt(user.ID, 10, 64)
		if err != nil {
			writeError(w, http.StatusUnauthorized, "Invalid user ID")
			return
		}

		var profile profileResponse

		err = db.QueryRow(r.Context(), `
            SELECT id, full_name, username, email,
                   COALESCE(bio, ''),
                   COALESCE(avatar_url, ''),
                   role, is_verified
            FROM users
            WHERE id = $1
        `, userID).Scan(
			&profile.ID,
			&profile.FullName,
			&profile.Username,
			&profile.Email,
			&profile.Bio,
			&profile.AvatarURL,
			&profile.Role,
			&profile.IsVerified,
		)

		if err != nil {
			writeError(w, http.StatusInternalServerError, "Could not retrieve profile")
			return
		}

		writeJSON(w, http.StatusOK, profile)
	}
}

func UpdateProfile(db *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, ok := middleware.UserFromContext(r.Context())
		if !ok {
			writeError(w, http.StatusUnauthorized, "Unauthorized")
			return
		}

		userID, err := strconv.ParseInt(user.ID, 10, 64)
		if err != nil {
			writeError(w, http.StatusUnauthorized, "Invalid user ID")
			return
		}

		var req updateProfileRequest

		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()

		if err := decoder.Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "Invalid request")
			return
		}

		req.FullName = strings.TrimSpace(req.FullName)
		req.Bio = strings.TrimSpace(req.Bio)
		req.AvatarURL = strings.TrimSpace(req.AvatarURL)

		if utf8.RuneCountInString(req.FullName) < 2 || utf8.RuneCountInString(req.FullName) > 100 {
			writeError(w, http.StatusBadRequest, "Full name must be 2-100 characters")
			return
		}

		if utf8.RuneCountInString(req.Bio) > 500 {
			writeError(w, http.StatusBadRequest, "Bio cannot exceed 500 characters")
			return
		}

		if len(req.AvatarURL) > 2048 {
			writeError(w, http.StatusBadRequest, "Avatar URL is too long")
			return
		}

		var profile profileResponse

		err = db.QueryRow(r.Context(), `
            UPDATE users
            SET full_name = $1,
                bio = $2,
                avatar_url = $3,
                updated_at = NOW()
            WHERE id = $4
            RETURNING id, full_name, username, email,
                      COALESCE(bio, ''),
                      COALESCE(avatar_url, ''),
                      role, is_verified
        `, req.FullName, req.Bio, req.AvatarURL, userID).Scan(
			&profile.ID,
			&profile.FullName,
			&profile.Username,
			&profile.Email,
			&profile.Bio,
			&profile.AvatarURL,
			&profile.Role,
			&profile.IsVerified,
		)

		if err != nil {
			writeError(w, http.StatusInternalServerError, "Could not update profile")
			return
		}

		writeJSON(w, http.StatusOK, profile)
	}
}
