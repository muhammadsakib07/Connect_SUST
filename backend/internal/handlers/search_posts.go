package handlers

import (
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

func SearchPosts(db *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		query := strings.TrimSpace(r.URL.Query().Get("q"))

		if len(query) < 2 || len(query) > 100 {
			writeError(w, http.StatusBadRequest, "Search query must be between 2 and 100 characters")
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
			WHERE p.status = 'active'
			  AND (
				p.title ILIKE '%' || $1 || '%'
				OR p.content ILIKE '%' || $1 || '%'
			  )
			ORDER BY p.created_at DESC, p.id DESC
			LIMIT $2 OFFSET $3
		`, query, limit+1, offset)

		if err != nil {
			writeError(w, http.StatusInternalServerError, "Could not search posts")
			return
		}
		defer rows.Close()

		posts := make([]feedPost, 0)

		for rows.Next() {
			post, err := scanFeedPost(rows)
			if err != nil {
				writeError(w, http.StatusInternalServerError, "Could not read search results")
				return
			}

			posts = append(posts, post)
		}

		if err := rows.Err(); err != nil {
			writeError(w, http.StatusInternalServerError, "Could not read search results")
			return
		}

		posts, hasMore := trimPage(posts, limit)

		writeJSON(w, http.StatusOK, map[string]interface{}{
			"query":    query,
			"posts":    posts,
			"limit":    limit,
			"offset":   offset,
			"has_more": hasMore,
		})
	}
}
