package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"project250/backend/internal/middleware"

	"github.com/jackc/pgx/v5"
)

type postStatusQuerier interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}

func UpdatePostStatus(db postStatusQuerier) http.HandlerFunc {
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

		var input struct {
			Status string `json:"status"`
		}

		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			writeError(w, http.StatusBadRequest, "Invalid JSON")
			return
		}

		switch input.Status {
		case "active", "closed", "sold", "hidden":
			// Valid status
		default:
			writeError(w, http.StatusBadRequest, "Invalid post status")
			return
		}

		var updatedID int64

		err = db.QueryRow(r.Context(), `
			UPDATE posts
			SET status = $1,
			    updated_at = NOW()
			WHERE id = $2
			  AND user_id = $3::bigint
			  AND status <> 'hidden'
			RETURNING id
		`, input.Status, id, user.ID).Scan(&updatedID)

		if errors.Is(err, pgx.ErrNoRows) {
			writeError(w, http.StatusNotFound, "Post not found or you do not own this post")
			return
		}

		if err != nil {
			writeError(w, http.StatusInternalServerError, "Could not update post status")
			return
		}

		writeJSON(w, http.StatusOK, map[string]interface{}{
			"message": "Post status updated successfully",
			"post_id": updatedID,
			"status":  input.Status,
		})
	}
}
