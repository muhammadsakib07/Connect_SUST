package handlers

import (
	"encoding/json"
	"io"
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
	FullName string `json:"full_name"`
	Bio      string `json:"bio"`
}

func GetProfile(db *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")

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

		req, err := decodeProfileUpdate(r.Body)
		if err != nil {
			writeError(w, http.StatusBadRequest, "Invalid request")
			return
		}

		if message := validateProfileUpdate(&req); message != "" {
			writeError(w, http.StatusBadRequest, message)
			return
		}

		var profile profileResponse

		err = db.QueryRow(r.Context(), `
            UPDATE users
            SET full_name = $1,
                bio = $2,
                updated_at = NOW()
            WHERE id = $3
            RETURNING id, full_name, username, email,
                      COALESCE(bio, ''),
                      COALESCE(avatar_url, ''),
                      role, is_verified
        `, req.FullName, req.Bio, userID).Scan(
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

func decodeProfileUpdate(body io.Reader) (updateProfileRequest, error) {
	var req updateProfileRequest
	decoder := json.NewDecoder(body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&req); err != nil {
		return updateProfileRequest{}, err
	}
	return req, nil
}

func validateProfileUpdate(req *updateProfileRequest) string {
	req.FullName = strings.TrimSpace(req.FullName)
	req.Bio = strings.TrimSpace(req.Bio)

	if utf8.RuneCountInString(req.FullName) < 2 || utf8.RuneCountInString(req.FullName) > 100 {
		return "Full name must be 2-100 characters"
	}
	if utf8.RuneCountInString(req.Bio) > 500 {
		return "Bio cannot exceed 500 characters"
	}
	return ""
}
