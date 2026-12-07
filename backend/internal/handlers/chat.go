package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"

	"project250/backend/internal/middleware"

	"github.com/jackc/pgx/v5"
)

const (
	maxChatMessageLength = 4000
	defaultChatPageSize  = 50
	maxChatPageSize      = 100
)

type chatMessage struct {
	ID        int64  `json:"id"`
	SenderID  int64  `json:"sender_id"`
	Content   string `json:"content"`
	CreatedAt string `json:"created_at"`
}

type chatConversation struct {
	ID            int64        `json:"id"`
	OtherUser     chatUser     `json:"other_user"`
	LatestMessage *chatMessage `json:"latest_message"`
	UnreadCount   int64        `json:"unread_count"`
}

type chatUser struct {
	ID        int64  `json:"id"`
	Username  string `json:"username"`
	FullName  string `json:"full_name"`
	AvatarURL string `json:"avatar_url"`
}

type chatHistoryResponse struct {
	Messages []chatMessage `json:"messages"`
	HasMore  bool          `json:"has_more"`
	Before   *int64        `json:"before,omitempty"`
}

type chatDatabase interface {
	QueryRow(context.Context, string, ...any) pgx.Row
	Query(context.Context, string, ...any) (pgx.Rows, error)
}

// CreateChatConversation gets or creates the unique conversation for a verified student pair.
func CreateChatConversation(db chatDatabase) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, ok := chatCurrentUserID(w, r)
		if !ok {
			return
		}

		var req struct {
			UserID int64 `json:"user_id"`
		}
		if err := decodeChatJSON(r, &req); err != nil || req.UserID <= 0 {
			writeError(w, http.StatusBadRequest, "A valid user_id is required")
			return
		}
		if req.UserID == userID {
			writeError(w, http.StatusBadRequest, "You cannot start a conversation with yourself")
			return
		}

		var selfIsStudent, otherIsStudent bool
		err := db.QueryRow(r.Context(), `
			SELECT
				EXISTS (SELECT 1 FROM users WHERE id = $1 AND role = 'student' AND is_verified),
				EXISTS (SELECT 1 FROM users WHERE id = $2 AND role = 'student' AND is_verified)
		`, userID, req.UserID).Scan(&selfIsStudent, &otherIsStudent)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "Could not verify chat participants")
			return
		}
		if !selfIsStudent {
			writeError(w, http.StatusForbidden, "Only verified students can use chat")
			return
		}
		if !otherIsStudent {
			writeError(w, http.StatusNotFound, "Verified student not found")
			return
		}

		firstID, secondID := userID, req.UserID
		if firstID > secondID {
			firstID, secondID = secondID, firstID
		}

		var conversationID int64
		err = db.QueryRow(r.Context(), `
			WITH conversation AS (
				INSERT INTO chat_conversations (user_one_id, user_two_id)
				SELECT $1, $2
				WHERE EXISTS (
					SELECT 1 FROM users
					WHERE id = $1 AND role = 'student' AND is_verified = TRUE
				) AND EXISTS (
					SELECT 1 FROM users
					WHERE id = $2 AND role = 'student' AND is_verified = TRUE
				)
				ON CONFLICT (user_one_id, user_two_id)
				DO UPDATE SET updated_at = chat_conversations.updated_at
				RETURNING id
			), members AS (
				INSERT INTO chat_participants (conversation_id, user_id)
				SELECT conversation.id, member.user_id
				FROM conversation
				CROSS JOIN (VALUES ($1::bigint), ($2::bigint)) AS member(user_id)
				ON CONFLICT (conversation_id, user_id) DO NOTHING
				RETURNING conversation_id
			)
			SELECT id FROM conversation
		`, firstID, secondID).Scan(&conversationID)
		if errors.Is(err, pgx.ErrNoRows) {
			writeError(w, http.StatusNotFound, "Verified student not found")
			return
		}
		if err != nil {
			writeError(w, http.StatusInternalServerError, "Could not create conversation")
			return
		}

		writeJSON(w, http.StatusOK, map[string]int64{"conversation_id": conversationID})
	}
}

// ListChatConversations returns conversations with each latest message and the current user's unread count.
func ListChatConversations(db chatDatabase) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, ok := chatCurrentUserID(w, r)
		if !ok {
			return
		}

		rows, err := db.Query(r.Context(), `
			SELECT
				c.id,
				u.id, u.username, u.full_name, COALESCE(u.avatar_url, ''),
				COALESCE(latest.id, 0), COALESCE(latest.sender_id, 0),
				COALESCE(latest.content, ''), COALESCE(latest.created_at, c.updated_at)::text,
				(SELECT COUNT(*) FROM chat_messages unread
				 WHERE unread.conversation_id = c.id
				   AND unread.sender_id <> $1
				   AND unread.id > cp.last_read_message_id)
			FROM chat_participants cp
			JOIN chat_conversations c ON c.id = cp.conversation_id
			JOIN users u ON u.id = CASE
				WHEN c.user_one_id = $1 THEN c.user_two_id ELSE c.user_one_id
			END
			AND u.role = 'student' AND u.is_verified = TRUE
			LEFT JOIN LATERAL (
				SELECT id, sender_id, content, created_at
				FROM chat_messages
				WHERE conversation_id = c.id
				ORDER BY id DESC
				LIMIT 1
			) latest ON TRUE
			WHERE cp.user_id = $1
			ORDER BY COALESCE(latest.created_at, c.updated_at) DESC, c.id DESC
		`, userID)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "Could not retrieve conversations")
			return
		}
		defer rows.Close()

		conversations := make([]chatConversation, 0)
		for rows.Next() {
			var conversation chatConversation
			var latestID, latestSenderID int64
			var latestContent, latestCreatedAt string
			if err := rows.Scan(
				&conversation.ID,
				&conversation.OtherUser.ID,
				&conversation.OtherUser.Username,
				&conversation.OtherUser.FullName,
				&conversation.OtherUser.AvatarURL,
				&latestID,
				&latestSenderID,
				&latestContent,
				&latestCreatedAt,
				&conversation.UnreadCount,
			); err != nil {
				writeError(w, http.StatusInternalServerError, "Could not read conversations")
				return
			}
			if latestID > 0 {
				conversation.LatestMessage = &chatMessage{
					ID: latestID, SenderID: latestSenderID,
					Content: latestContent, CreatedAt: latestCreatedAt,
				}
			}
			conversations = append(conversations, conversation)
		}
		if err := rows.Err(); err != nil {
			writeError(w, http.StatusInternalServerError, "Could not read conversations")
			return
		}
		writeJSON(w, http.StatusOK, map[string][]chatConversation{"conversations": conversations})
	}
}

// GetChatHistory returns a participant's message history in ascending message ID order.
func GetChatHistory(db chatDatabase) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, ok := chatCurrentUserID(w, r)
		if !ok {
			return
		}
		conversationID, err := parseChatID(r.PathValue("id"))
		if err != nil {
			writeError(w, http.StatusBadRequest, "Invalid conversation ID")
			return
		}
		if !requireChatParticipant(w, r, db, conversationID, userID) {
			return
		}

		limit := defaultChatPageSize
		if raw := r.URL.Query().Get("limit"); raw != "" {
			limit, err = strconv.Atoi(raw)
			if err != nil || limit < 1 {
				writeError(w, http.StatusBadRequest, "Invalid message limit")
				return
			}
			if limit > maxChatPageSize {
				limit = maxChatPageSize
			}
		}

		var before int64
		if raw := r.URL.Query().Get("before"); raw != "" {
			before, err = parseChatID(raw)
			if err != nil {
				writeError(w, http.StatusBadRequest, "Invalid before cursor")
				return
			}
		}

		rows, err := db.Query(r.Context(), `
			SELECT id, sender_id, content, created_at::text
			FROM chat_messages
			WHERE conversation_id = $1
			  AND ($2::bigint = 0 OR id < $2)
			ORDER BY id DESC
			LIMIT $3
		`, conversationID, before, limit)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "Could not retrieve messages")
			return
		}
		defer rows.Close()

		descending := make([]chatMessage, 0, limit)
		for rows.Next() {
			var message chatMessage
			if err := rows.Scan(&message.ID, &message.SenderID, &message.Content, &message.CreatedAt); err != nil {
				writeError(w, http.StatusInternalServerError, "Could not read messages")
				return
			}
			descending = append(descending, message)
		}
		if err := rows.Err(); err != nil {
			writeError(w, http.StatusInternalServerError, "Could not read messages")
			return
		}

		response := chatHistoryResponse{Messages: descending, HasMore: len(descending) == limit}
		if response.HasMore {
			oldestID := descending[len(descending)-1].ID
			response.Before = &oldestID
		}
		sort.Slice(response.Messages, func(i, j int) bool {
			return response.Messages[i].ID < response.Messages[j].ID
		})
		writeJSON(w, http.StatusOK, response)
	}
}

// SendChatMessage persists a message for the authenticated participant.
func SendChatMessage(db chatDatabase, hub *ChatHub) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, ok := chatCurrentUserID(w, r)
		if !ok {
			return
		}
		conversationID, err := parseChatID(r.PathValue("id"))
		if err != nil {
			writeError(w, http.StatusBadRequest, "Invalid conversation ID")
			return
		}
		var req struct {
			Content string `json:"content"`
		}
		if err := decodeChatJSON(r, &req); err != nil {
			writeError(w, http.StatusBadRequest, "Invalid message request")
			return
		}
		req.Content = strings.TrimSpace(req.Content)
		if req.Content == "" || utf8.RuneCountInString(req.Content) > maxChatMessageLength {
			writeError(w, http.StatusBadRequest, "Message must be 1-4000 characters")
			return
		}

		message, userIDs, err := persistChatMessage(r.Context(), db, conversationID, userID, req.Content)
		if errors.Is(err, pgx.ErrNoRows) {
			writeError(w, http.StatusNotFound, "Conversation not found")
			return
		}
		if err != nil {
			writeError(w, http.StatusInternalServerError, "Could not send message")
			return
		}
		event, err := json.Marshal(chatSocketEvent{
			Type: "message.created", ConversationID: conversationID, Message: &message,
		})
		if err != nil {
			writeError(w, http.StatusInternalServerError, "Could not send message")
			return
		}
		hub.publish(userIDs, event)
		writeJSON(w, http.StatusCreated, message)
	}
}

// MarkChatRead advances only the authenticated participant's read cursor.
func MarkChatRead(db chatDatabase) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, ok := chatCurrentUserID(w, r)
		if !ok {
			return
		}
		conversationID, err := parseChatID(r.PathValue("id"))
		if err != nil {
			writeError(w, http.StatusBadRequest, "Invalid conversation ID")
			return
		}

		var updated bool
		err = db.QueryRow(r.Context(), `
			UPDATE chat_participants cp
			SET last_read_message_id = GREATEST(
				cp.last_read_message_id,
				COALESCE((
					SELECT MAX(m.id) FROM chat_messages m
					WHERE m.conversation_id = cp.conversation_id
				), 0)
			)
			WHERE cp.conversation_id = $1 AND cp.user_id = $2
			  AND EXISTS (
				SELECT 1
				FROM chat_conversations c
				JOIN users other ON other.id = CASE
					WHEN c.user_one_id = $2 THEN c.user_two_id ELSE c.user_one_id
				END
				WHERE c.id = cp.conversation_id
				  AND other.role = 'student' AND other.is_verified = TRUE
			  )
			RETURNING TRUE
		`, conversationID, userID).Scan(&updated)
		if errors.Is(err, pgx.ErrNoRows) {
			writeError(w, http.StatusNotFound, "Conversation not found")
			return
		}
		if err != nil {
			writeError(w, http.StatusInternalServerError, "Could not mark conversation as read")
			return
		}
		writeJSON(w, http.StatusOK, map[string]bool{"read": updated})
	}
}

func chatCurrentUserID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "Unauthorized")
		return 0, false
	}
	if user.Role != "student" {
		writeError(w, http.StatusForbidden, "Only verified students can use chat")
		return 0, false
	}
	userID, err := parseChatID(user.ID)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "Invalid user ID")
		return 0, false
	}
	return userID, true
}

func requireChatParticipant(w http.ResponseWriter, r *http.Request, db chatDatabase, conversationID, userID int64) bool {
	var exists bool
	err := db.QueryRow(r.Context(), `
		SELECT EXISTS (
			SELECT 1
			FROM chat_participants cp
			JOIN chat_conversations c ON c.id = cp.conversation_id
			JOIN users other ON other.id = CASE
				WHEN c.user_one_id = $2 THEN c.user_two_id ELSE c.user_one_id
			END
			WHERE cp.conversation_id = $1 AND cp.user_id = $2
			  AND other.role = 'student' AND other.is_verified = TRUE
		)
	`, conversationID, userID).Scan(&exists)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Could not verify conversation membership")
		return false
	}
	if !exists {
		writeError(w, http.StatusNotFound, "Conversation not found")
		return false
	}
	return true
}

func parseChatID(raw string) (int64, error) {
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id < 1 {
		return 0, errors.New("invalid id")
	}
	return id, nil
}

func decodeChatJSON(r *http.Request, target any) error {
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return err
	}
	var trailing any
	if err := decoder.Decode(&trailing); !errors.Is(err, io.EOF) {
		return errors.New("multiple JSON values")
	}
	return nil
}
