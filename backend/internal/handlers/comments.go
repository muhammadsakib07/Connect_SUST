package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"project250/backend/internal/middleware"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Comment struct {
	ID        int64  `json:"id"`
	Content   string `json:"content"`
	CreatedAt string `json:"created_at"`
	Author    struct {
		ID        int64  `json:"id"`
		FullName  string `json:"full_name"`
		Username  string `json:"username"`
		AvatarURL string `json:"avatar_url"`
	} `json:"author"`
}

// GET /api/v1/posts/{id}/comments
func GetComments(db *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		postID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
		if err != nil || postID <= 0 {
			writeError(w, http.StatusBadRequest, "Invalid post ID")
			return
		}

		rows, err := db.Query(r.Context(), `
			SELECT
				c.id,
				c.content,
				c.created_at::text,
				u.id,
				u.full_name,
				u.username,
				COALESCE(u.avatar_url, '')
			FROM comments c
			JOIN users u ON u.id = c.user_id
			JOIN posts p ON p.id = c.post_id
			WHERE c.post_id = $1
			  AND p.status = 'active'
			ORDER BY c.created_at ASC, c.id ASC
		`, postID)

		if err != nil {
			writeError(w, http.StatusInternalServerError, "Could not retrieve comments")
			return
		}
		defer rows.Close()

		comments := make([]Comment, 0)

		for rows.Next() {
			var comment Comment

			err := rows.Scan(
				&comment.ID,
				&comment.Content,
				&comment.CreatedAt,
				&comment.Author.ID,
				&comment.Author.FullName,
				&comment.Author.Username,
				&comment.Author.AvatarURL,
			)

			if err != nil {
				writeError(w, http.StatusInternalServerError, "Could not read comments")
				return
			}

			comments = append(comments, comment)
		}

		if err := rows.Err(); err != nil {
			writeError(w, http.StatusInternalServerError, "Could not read comments")
			return
		}

		writeJSON(w, http.StatusOK, map[string]interface{}{
			"comments": comments,
		})
	}
}

// POST /api/v1/posts/{id}/comments
func CreateComment(db *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		postID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
		if err != nil || postID <= 0 {
			writeError(w, http.StatusBadRequest, "Invalid post ID")
			return
		}

		user, ok := middleware.UserFromContext(r.Context())
		if !ok {
			writeError(w, http.StatusUnauthorized, "Unauthorized")
			return
		}

		var input struct {
			Content string `json:"content"`
		}

		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			writeError(w, http.StatusBadRequest, "Invalid JSON")
			return
		}

		input.Content = strings.TrimSpace(input.Content)

		if utf8.RuneCountInString(input.Content) == 0 || utf8.RuneCountInString(input.Content) > 1000 {
			writeError(w, http.StatusBadRequest, "Comment must be between 1 and 1000 characters")
			return
		}

		var commentID int64

		err = db.QueryRow(r.Context(), `
			INSERT INTO comments (post_id, user_id, content)
			SELECT $1, $2, $3
			WHERE EXISTS (
				SELECT 1 FROM posts
				WHERE id = $1 AND status = 'active'
			)
			RETURNING id
		`, postID, user.ID, input.Content).Scan(&commentID)

		if errors.Is(err, pgx.ErrNoRows) {
			writeError(w, http.StatusNotFound, "Post not found or unavailable")
			return
		}

		if err != nil {
			writeError(w, http.StatusInternalServerError, "Could not create comment")
			return
		}

		writeJSON(w, http.StatusCreated, map[string]interface{}{
			"message":    "Comment created successfully",
			"comment_id": commentID,
		})
	}
}
