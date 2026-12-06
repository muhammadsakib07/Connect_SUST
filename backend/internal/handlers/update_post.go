package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"project250/backend/internal/middleware"
)

func UpdatePost(db postCreator) http.HandlerFunc {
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
			Title   string `json:"title"`
			Content string `json:"content"`
		}

		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			writeError(w, http.StatusBadRequest, "Invalid JSON")
			return
		}

		input.Title = strings.TrimSpace(input.Title)
		input.Content = strings.TrimSpace(input.Content)

		if utf8.RuneCountInString(input.Title) < 3 || utf8.RuneCountInString(input.Title) > 200 {
			writeError(w, http.StatusBadRequest, "Title must be between 3 and 200 characters")
			return
		}

		if input.Content == "" {
			writeError(w, http.StatusBadRequest, "Content is required")
			return
		}

		if utf8.RuneCountInString(input.Content) > maxPostContentLength {
			writeError(w, http.StatusBadRequest, "Content must be between 1 and 10000 characters")
			return
		}

		var updatedID int64

		err = db.QueryRow(r.Context(), `
			UPDATE posts
			SET title = $1,
			    content = $2,
			    updated_at = NOW()
			WHERE id = $3
			  AND user_id = $4::bigint
			  AND status = 'active'
			RETURNING id
		`,
			input.Title,
			input.Content,
			id,
			user.ID,
		).Scan(&updatedID)

		if err != nil {
			// Check whether the post exists but belongs to someone else.
			var exists bool
			checkErr := db.QueryRow(r.Context(),
				`SELECT EXISTS(SELECT 1 FROM posts WHERE id = $1)`,
				id,
			).Scan(&exists)

			if checkErr != nil {
				writeError(w, http.StatusInternalServerError, "Could not update post")
				return
			}

			if !exists {
				writeError(w, http.StatusNotFound, "Post not found")
				return
			}

			writeError(w, http.StatusForbidden, "You can only update your own posts")
			return
		}

		writeJSON(w, http.StatusOK, map[string]interface{}{
			"message": "Post updated successfully",
			"post_id": updatedID,
		})
	}
}
