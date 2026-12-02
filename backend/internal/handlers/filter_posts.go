package handlers

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

func FilterPosts(db *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		postType := strings.TrimSpace(r.URL.Query().Get("type"))

		validTypes := map[string]bool{
			"general":     true,
			"lost_found":  true,
			"marketplace": true,
			"to_let":      true,
			"giveaway":    true,
			"service":     true,
		}

		if !validTypes[postType] {
			writeError(w, http.StatusBadRequest, "Invalid post type")
			return
		}

		limit := 20
		offset := 0

		if value := r.URL.Query().Get("limit"); value != "" {
			parsed, err := strconv.Atoi(value)
			if err != nil || parsed < 1 || parsed > 50 {
				writeError(w, http.StatusBadRequest, "Limit must be between 1 and 50")
				return
			}
			limit = parsed
		}

		if value := r.URL.Query().Get("offset"); value != "" {
			parsed, err := strconv.Atoi(value)
			if err != nil || parsed < 0 {
				writeError(w, http.StatusBadRequest, "Offset must be zero or greater")
				return
			}
			offset = parsed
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
				COALESCE(u.avatar_url, '')
			FROM posts p
			JOIN users u ON u.id = p.user_id
			LEFT JOIN categories c ON c.id = p.category_id
			WHERE p.post_type = $1
			  AND p.status = 'active'
			ORDER BY p.created_at DESC, p.id DESC
			LIMIT $2 OFFSET $3
		`, postType, limit, offset)

		if err != nil {
			writeError(w, http.StatusInternalServerError, "Could not filter posts")
			return
		}
		defer rows.Close()

		posts := make([]feedPost, 0)

		for rows.Next() {
			var post feedPost

			if err := rows.Scan(
				&post.ID,
				&post.Title,
				&post.Content,
				&post.PostType,
				&post.Price,
				&post.Location,
				&post.ContactPhone,
				&post.Status,
				&post.CreatedAt,
				&post.CategoryName,
				&post.Author.ID,
				&post.Author.FullName,
				&post.Author.Username,
				&post.Author.AvatarURL,
			); err != nil {
				writeError(w, http.StatusInternalServerError, "Could not read filtered posts")
				return
			}

			posts = append(posts, post)
		}

		if err := rows.Err(); err != nil {
			writeError(w, http.StatusInternalServerError, "Could not read filtered posts")
			return
		}

		writeJSON(w, http.StatusOK, map[string]interface{}{
			"type":   postType,
			"posts":  posts,
			"limit":  limit,
			"offset": offset,
		})
	}
}
