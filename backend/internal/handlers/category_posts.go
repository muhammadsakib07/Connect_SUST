package handlers

import (
	"net/http"
	"strconv"

	"github.com/jackc/pgx/v5/pgxpool"
)

func GetCategoryPosts(db *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		categoryID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
		if err != nil || categoryID <= 0 {
			writeError(w, http.StatusBadRequest, "Invalid category ID")
			return
		}

		limit, offset, err := parsePagination(r)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}

		rows, err := db.Query(r.Context(), `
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
				c.name,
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
			JOIN categories c ON c.id = p.category_id
			WHERE p.category_id = $1
			  AND p.status = 'active'
			ORDER BY p.created_at DESC, p.id DESC
			LIMIT $2 OFFSET $3
		`, categoryID, limit+1, offset)

		if err != nil {
			writeError(w, http.StatusInternalServerError, "Could not retrieve category posts")
			return
		}
		defer rows.Close()

		posts := make([]feedPost, 0)

		for rows.Next() {
			post, err := scanFeedPost(rows)

			if err != nil {
				writeError(w, http.StatusInternalServerError, "Could not read category posts")
				return
			}

			posts = append(posts, post)
		}

		if err := rows.Err(); err != nil {
			writeError(w, http.StatusInternalServerError, "Could not read category posts")
			return
		}

		posts, hasMore := trimPage(posts, limit)

		writeJSON(w, http.StatusOK, map[string]interface{}{
			"category_id": categoryID,
			"posts":       posts,
			"limit":       limit,
			"offset":      offset,
			"has_more":    hasMore,
		})
	}
}
