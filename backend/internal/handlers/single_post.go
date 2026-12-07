package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func GetSinglePost(db *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)

		if err != nil || id <= 0 {
			writeError(w, http.StatusBadRequest, "Invalid post ID")
			return
		}

		post, err := scanFeedPost(db.QueryRow(r.Context(), `
			SELECT
				p.id,
				p.title,
				p.content,
				p.post_type,
				CASE WHEN p.price IS NULL THEN NULL
				     ELSE p.price::float8 END,
				COALESCE(p.location, ''),
				COALESCE(p.contact_phone, ''),
				p.status,
				p.created_at::text,
				COALESCE(c.name, ''),
				u.id,
				u.full_name,
				u.username,
				COALESCE(u.avatar_url, ''),
				COALESCE(
					(SELECT json_agg(json_build_object('id', pi.id, 'image_url', pi.image_url) ORDER BY pi.id)
					 FROM post_images pi WHERE pi.post_id = p.id),
					'[]'::json
				)
			FROM posts p
			JOIN users u ON u.id = p.user_id
			LEFT JOIN categories c ON c.id = p.category_id
			WHERE p.id = $1
			AND p.status = 'active'
		`, id))

		if errors.Is(err, pgx.ErrNoRows) {
			writeError(w, http.StatusNotFound, "Post not found")
			return
		}

		if err != nil {
			writeError(w, http.StatusInternalServerError, "Could not retrieve post")
			return
		}

		writeJSON(w, http.StatusOK, post)
	}
}
