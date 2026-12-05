package handlers

import (
	"net/http"
	"strconv"

	"project250/backend/internal/middleware"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func DeletePost(db *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
		if err != nil || id <= 0 {
			writeError(w, http.StatusBadRequest, "Invalid post ID")
			return
		}

		user, ok := middleware.UserFromContext(r.Context())
		if !ok {
			writeError(w, http.StatusUnauthorized, "Unauthorized")
			return
		}

		var deletedID int64

		err = db.QueryRow(r.Context(), `
			UPDATE posts
			SET status = 'hidden',
			    updated_at = NOW()
			WHERE id = $1
			  AND user_id = $2::bigint
			  AND status = 'active'
			RETURNING id
		`, id, user.ID).Scan(&deletedID)

		if err != nil {
			if err == pgx.ErrNoRows {
				writeError(w, http.StatusNotFound, "Post not found or already deleted")
				return
			}

			writeError(w, http.StatusInternalServerError, "Could not delete post")
			return
		}

		writeJSON(w, http.StatusOK, map[string]interface{}{
			"message": "Post deleted successfully",
			"post_id": deletedID,
		})
	}
}
