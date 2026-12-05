package handlers

import (
	"encoding/json"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"project250/backend/internal/middleware"

	"github.com/jackc/pgx/v5/pgxpool"
)

var phonePattern = regexp.MustCompile(`^(?:\+?88)?01[3-9][0-9]{8}$`)


type createPostRequest struct {
	CategoryID   int64    `json:"category_id"`
	PostType     string   `json:"post_type"`
	Title        string   `json:"title"`
	Content      string   `json:"content"`
	Price        *float64 `json:"price"`
	Location     string   `json:"location"`
	ContactPhone string   `json:"contact_phone"`
}

func CreatePost(db *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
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

		r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

		var req createPostRequest
		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()

		if err := decoder.Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "Invalid request")
			return
		}

		req.Title = strings.TrimSpace(req.Title)
		req.Content = strings.TrimSpace(req.Content)
		req.PostType = strings.TrimSpace(req.PostType)
		req.Location = strings.TrimSpace(req.Location)
		req.ContactPhone = strings.TrimSpace(req.ContactPhone)

		if req.CategoryID <= 0 {
			writeError(w, http.StatusBadRequest, "Valid category_id is required")
			return
		}

		if req.Title == "" || utf8.RuneCountInString(req.Title) > 200 {
			writeError(w, http.StatusBadRequest, "Title must be between 1 and 200 characters")
			return
		}

		if req.Content == "" || utf8.RuneCountInString(req.Content) > 10000 {
			writeError(w, http.StatusBadRequest, "Content must be between 1 and 10000 characters")
			return
		}

		validTypes := map[string]bool{
			"general":     true,
			"lost_found":  true,
			"marketplace": true,
			"to_let":      true,
			"giveaway":    true,
			"service":     true,
		}

		if !validTypes[req.PostType] {
			writeError(w, http.StatusBadRequest, "Invalid post_type")
			return
		}

		if req.Price != nil && *req.Price < 0 {
			writeError(w, http.StatusBadRequest, "Price cannot be negative")
			return
		}

		req.ContactPhone = strings.NewReplacer(" ", "", "-", "").Replace(req.ContactPhone)

		if req.ContactPhone != "" && !phonePattern.MatchString(req.ContactPhone) {
			writeError(w, http.StatusBadRequest, "Enter a valid Bangladeshi mobile number, for example 01XXXXXXXXX")
			return
		}

		req.ContactPhone = strings.NewReplacer(" ", "", "-", "").Replace(req.ContactPhone)

		if req.ContactPhone != "" && !phonePattern.MatchString(req.ContactPhone) {
			writeError(w, http.StatusBadRequest, "Enter a valid Bangladeshi mobile number, for example 01XXXXXXXXX")
			return
		}

		var postID int64
		var createdAt interface{}

		err = db.QueryRow(r.Context(), `
			INSERT INTO posts (
				user_id, category_id, post_type,
				title, content, price, location, contact_phone
			)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
			RETURNING id, created_at
		`,
			userID,
			req.CategoryID,
			req.PostType,
			req.Title,
			req.Content,
			req.Price,
			req.Location,
			req.ContactPhone,
		).Scan(&postID, &createdAt)

		if err != nil {
			writeError(w, http.StatusBadRequest, "Could not create post. Check the category ID and post data.")
			return
		}

		writeJSON(w, http.StatusCreated, map[string]interface{}{
			"message":    "Post created successfully",
			"post_id":    postID,
			"created_at": createdAt,
		})
	}
}
