package handlers

import (
	"net/http"
	"strconv"

	"github.com/jackc/pgx/v5/pgxpool"
)

type feedPost struct {
	ID           int64    `json:"id"`
	Title        string   `json:"title"`
	Content      string   `json:"content"`
	PostType     string   `json:"post_type"`
	Price        *float64 `json:"price"`
	Location     string   `json:"location"`
	ContactPhone string   `json:"contact_phone"`
	Status       string   `json:"status"`
	CreatedAt    string   `json:"created_at"`

	CategoryName string `json:"category_name"`

	Author struct {
		ID        int64  `json:"id"`
		FullName  string `json:"full_name"`
		Username  string `json:"username"`
		AvatarURL string `json:"avatar_url"`
	} `json:"author"`
}

func GetFeed(db *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Default pagination
		limit := 20
		offset := 0

		if value := r.URL.Query().Get("limit"); value != "" {
			n, err := strconv.Atoi(value)
			if err != nil || n < 1 || n > 50 {
				writeError(w, http.StatusBadRequest, "Limit must be between 1 and 50")
				return
			}
			limit = n
		}

		if value := r.URL.Query().Get("offset"); value != "" {
			n, err := strconv.Atoi(value)
			if err != nil || n < 0 {
				writeError(w, http.StatusBadRequest, "Offset must be zero or greater")
				return
			}
			offset = n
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
				COALESCE(u.avatar_url, '')
			FROM posts p
			JOIN users u ON u.id = p.user_id
			LEFT JOIN categories c ON c.id = p.category_id
			WHERE p.status = 'active'
			ORDER BY p.created_at DESC, p.id DESC
			LIMIT $1 OFFSET $2
		`, limit, offset)

		if err != nil {
			writeError(w, http.StatusInternalServerError, "Could not retrieve feed")
			return
		}
		defer rows.Close()

		posts := make([]feedPost, 0)

		for rows.Next() {
			var post feedPost

			err := rows.Scan(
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
			)

			if err != nil {
				writeError(w, http.StatusInternalServerError, "Could not read feed")
				return
			}

			posts = append(posts, post)
		}

		if err := rows.Err(); err != nil {
			writeError(w, http.StatusInternalServerError, "Could not read feed")
			return
		}

		writeJSON(w, http.StatusOK, map[string]interface{}{
			"posts":  posts,
			"limit":  limit,
			"offset": offset,
		})
	}
}
