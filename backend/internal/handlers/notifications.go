package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"project250/backend/internal/middleware"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Notification struct {
	ID        int64  `json:"id"`
	ActorID   int64  `json:"actor_id"`
	PostID    *int64 `json:"post_id"`
	CommentID *int64 `json:"comment_id"`
	Type      string `json:"type"`
	Message   string `json:"message"`
	IsRead    bool   `json:"is_read"`
	CreatedAt string `json:"created_at"`

	Actor struct {
		FullName  string `json:"full_name"`
		Username  string `json:"username"`
		AvatarURL string `json:"avatar_url"`
	} `json:"actor"`
}

// GET /api/v1/notifications
func GetNotifications(db *pgxpool.Pool) http.HandlerFunc {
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

		rows, err := db.Query(r.Context(), `
			SELECT
				n.id,
				n.actor_id,
				n.post_id,
				n.comment_id,
				n.type,
				n.message,
				n.is_read,
				n.created_at::text,
				COALESCE(u.full_name, ''),
				COALESCE(u.username, ''),
				COALESCE(u.avatar_url, '')
			FROM notifications n
			LEFT JOIN users u ON u.id = n.actor_id
			WHERE n.recipient_id = $1
			ORDER BY n.created_at DESC, n.id DESC
			LIMIT 50
		`, userID)

		if err != nil {
			writeError(w, http.StatusInternalServerError, "Could not retrieve notifications")
			return
		}
		defer rows.Close()

		notifications := make([]Notification, 0)

		for rows.Next() {
			var notification Notification

			err := rows.Scan(
				&notification.ID,
				&notification.ActorID,
				&notification.PostID,
				&notification.CommentID,
				&notification.Type,
				&notification.Message,
				&notification.IsRead,
				&notification.CreatedAt,
				&notification.Actor.FullName,
				&notification.Actor.Username,
				&notification.Actor.AvatarURL,
			)

			if err != nil {
				writeError(w, http.StatusInternalServerError, "Could not read notifications")
				return
			}

			notifications = append(notifications, notification)
		}

		if err := rows.Err(); err != nil {
			writeError(w, http.StatusInternalServerError, "Could not read notifications")
			return
		}

		writeJSON(w, http.StatusOK, map[string]interface{}{
			"notifications": notifications,
		})
	}
}

// GET /api/v1/notifications/unread-count
func GetUnreadNotificationCount(db *pgxpool.Pool) http.HandlerFunc {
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

		var count int64

		err = db.QueryRow(r.Context(), `
			SELECT COUNT(*)
			FROM notifications
			WHERE recipient_id = $1
			  AND is_read = FALSE
		`, userID).Scan(&count)

		if err != nil {
			writeError(w, http.StatusInternalServerError, "Could not retrieve unread count")
			return
		}

		writeJSON(w, http.StatusOK, map[string]interface{}{
			"unread_count": count,
		})
	}
}

// PATCH /api/v1/notifications/{id}/read
func MarkNotificationRead(db *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		notificationID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
		if err != nil || notificationID <= 0 {
			writeError(w, http.StatusBadRequest, "Invalid notification ID")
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

		var id int64

		err = db.QueryRow(r.Context(), `
			UPDATE notifications
			SET is_read = TRUE
			WHERE id = $1
			  AND recipient_id = $2
			RETURNING id
		`, notificationID, userID).Scan(&id)

		if errors.Is(err, pgx.ErrNoRows) {
			writeError(w, http.StatusNotFound, "Notification not found")
			return
		}

		if err != nil {
			writeError(w, http.StatusInternalServerError, "Could not mark notification as read")
			return
		}

		writeJSON(w, http.StatusOK, map[string]interface{}{
			"message": "Notification marked as read",
			"id":      id,
		})
	}
}

// PATCH /api/v1/notifications/read-all
func MarkAllNotificationsRead(db *pgxpool.Pool) http.HandlerFunc {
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

		result, err := db.Exec(r.Context(), `
            UPDATE notifications
            SET is_read = TRUE
            WHERE recipient_id = $1
              AND is_read = FALSE
        `, userID)

		if err != nil {
			writeError(
				w,
				http.StatusInternalServerError,
				"Could not mark notifications as read",
			)
			return
		}

		writeJSON(w, http.StatusOK, map[string]interface{}{
			"message":       "All notifications marked as read",
			"updated_count": result.RowsAffected(),
		})
	}
}
