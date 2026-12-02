package handlers

import (
	"errors"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type publicProfileResponse struct {
	ID              int64  `json:"id"`
	FullName        string `json:"full_name"`
	Username        string `json:"username"`
	Bio             string `json:"bio"`
	AvatarURL       string `json:"avatar_url"`
	IsVerified      bool   `json:"is_verified"`
	ActivePostCount int64  `json:"active_post_count"`
	CreatedAt       string `json:"created_at"`
}

func GetPublicProfile(db *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		username := r.PathValue("username")

		var profile publicProfileResponse

		err := db.QueryRow(r.Context(), `
            SELECT
                u.id,
                u.full_name,
                u.username,
                COALESCE(u.bio, ''),
                COALESCE(u.avatar_url, ''),
                u.is_verified,
                u.created_at::text,
                COUNT(p.id)
            FROM users u
            LEFT JOIN posts p
                ON p.user_id = u.id
                AND p.status = 'active'
            WHERE u.username = $1
            GROUP BY u.id
        `, username).Scan(
			&profile.ID,
			&profile.FullName,
			&profile.Username,
			&profile.Bio,
			&profile.AvatarURL,
			&profile.IsVerified,
			&profile.CreatedAt,
			&profile.ActivePostCount,
		)

		if errors.Is(err, pgx.ErrNoRows) {
			writeError(w, http.StatusNotFound, "User not found")
			return
		}

		if err != nil {
			writeError(w, http.StatusInternalServerError, "Could not retrieve profile")
			return
		}

		writeJSON(w, http.StatusOK, profile)
	}
}
