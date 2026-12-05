package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"project250/backend/internal/middleware"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// GET /api/v1/posts/{id}/likes
func GetLikes(db *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		postID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
		if err != nil || postID <= 0 {
			writeError(w, http.StatusBadRequest, "Invalid post ID")
			return
		}

		var count int64

		err = db.QueryRow(r.Context(), `
			SELECT COUNT(l.id)
			FROM posts p
			LEFT JOIN likes l ON l.post_id = p.id
			WHERE p.id = $1 AND p.status = 'active'
			GROUP BY p.id
		`, postID).Scan(&count)

		if errors.Is(err, pgx.ErrNoRows) {
			writeError(w, http.StatusNotFound, "Post not found")
			return
		}

		if err != nil {
			writeError(w, http.StatusInternalServerError, "Could not retrieve likes")
			return
		}

		writeJSON(w, http.StatusOK, map[string]interface{}{
			"post_id":     postID,
			"likes_count": count,
		})
	}
}

// POST /api/v1/posts/{id}/likes
func LikePost(db *pgxpool.Pool) http.HandlerFunc {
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

		userID, err := strconv.ParseInt(user.ID, 10, 64)
		if err != nil {
			writeError(w, http.StatusUnauthorized, "Invalid user ID")
			return
		}

		var likeID int64

		err = db.QueryRow(r.Context(), `
			INSERT INTO likes (post_id, user_id)
			SELECT $1, $2
			WHERE EXISTS (
				SELECT 1 FROM posts
				WHERE id = $1 AND status = 'active'
			)
			ON CONFLICT (post_id, user_id) DO NOTHING
			RETURNING id
		`, postID, userID).Scan(&likeID)

		if errors.Is(err, pgx.ErrNoRows) {
			var exists bool

			checkErr := db.QueryRow(r.Context(), `
				SELECT EXISTS (
					SELECT 1 FROM posts
					WHERE id = $1 AND status = 'active'
				)
			`, postID).Scan(&exists)

			if checkErr != nil {
				writeError(w, http.StatusInternalServerError, "Could not check post")
				return
			}

			if !exists {
				writeError(w, http.StatusNotFound, "Post not found or unavailable")
				return
			}

			writeJSON(w, http.StatusOK, map[string]interface{}{
				"message": "You have already liked this post",
			})
			return
		}

		if err != nil {
			writeError(w, http.StatusInternalServerError, "Could not like post")
			return
		}

		writeJSON(w, http.StatusCreated, map[string]interface{}{
			"message": "Post liked successfully",
			"like_id": likeID,
		})
	}
}

// DELETE /api/v1/posts/{id}/likes
func UnlikePost(db *pgxpool.Pool) http.HandlerFunc {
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

		userID, err := strconv.ParseInt(user.ID, 10, 64)
		if err != nil {
			writeError(w, http.StatusUnauthorized, "Invalid user ID")
			return
		}

		var likeID int64

		err = db.QueryRow(r.Context(), `
			DELETE FROM likes l
			USING posts p
			WHERE l.post_id = $1
			  AND l.user_id = $2
			  AND p.id = l.post_id
			  AND p.status = 'active'
			RETURNING l.id
		`, postID, userID).Scan(&likeID)

		if errors.Is(err, pgx.ErrNoRows) {
			var exists bool

			checkErr := db.QueryRow(r.Context(), `
				SELECT EXISTS (
					SELECT 1 FROM posts
					WHERE id = $1 AND status = 'active'
				)
			`, postID).Scan(&exists)

			if checkErr != nil {
				writeError(w, http.StatusInternalServerError, "Could not check post")
				return
			}

			if !exists {
				writeError(w, http.StatusNotFound, "Post not found or unavailable")
				return
			}

			writeJSON(w, http.StatusOK, map[string]interface{}{
				"message": "You have not liked this post",
			})
			return
		}

		if err != nil {
			writeError(w, http.StatusInternalServerError, "Could not unlike post")
			return
		}

		writeJSON(w, http.StatusOK, map[string]interface{}{
			"message": "Post unliked successfully",
		})
	}
}

// GET /api/v1/posts/{id}/likes/me
func GetMyLikeStatus(db *pgxpool.Pool) http.HandlerFunc {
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

		userID, err := strconv.ParseInt(user.ID, 10, 64)
		if err != nil {
			writeError(w, http.StatusUnauthorized, "Invalid user ID")
			return
		}

		var postExists, liked bool

		err = db.QueryRow(r.Context(), `
			SELECT
				EXISTS (
					SELECT 1 FROM posts
					WHERE id = $1 AND status = 'active'
				),
				EXISTS (
					SELECT 1 FROM likes
					WHERE post_id = $1 AND user_id = $2
				)
		`, postID, userID).Scan(&postExists, &liked)

		if err != nil {
			writeError(w, http.StatusInternalServerError, "Could not retrieve like status")
			return
		}

		if !postExists {
			writeError(w, http.StatusNotFound, "Post not found or unavailable")
			return
		}

		writeJSON(w, http.StatusOK, map[string]interface{}{
			"post_id": postID,
			"liked":   liked,
		})
	}
}
