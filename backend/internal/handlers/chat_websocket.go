package handlers

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/coder/websocket"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	chatTicketTTL      = time.Minute
	chatWebSocketLimit = 16 * 1024
)

type chatTicketDatabase interface {
	chatDatabase
	Exec(context.Context, string, ...any) (pgconn.CommandTag, error)
}

type chatSocketEvent struct {
	Type           string       `json:"type"`
	ConversationID int64        `json:"conversation_id,omitempty"`
	Message        *chatMessage `json:"message,omitempty"`
	Error          string       `json:"error,omitempty"`
}

type chatSocketSend struct {
	Type           string `json:"type"`
	ConversationID int64  `json:"conversation_id"`
	Content        string `json:"content"`
}

// IssueChatWebSocketTicket exchanges the authenticated session for a one-use ticket.
func IssueChatWebSocketTicket(db chatTicketDatabase) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, ok := chatCurrentUserID(w, r)
		if !ok {
			return
		}

		raw := make([]byte, 32)
		if _, err := rand.Read(raw); err != nil {
			writeError(w, http.StatusInternalServerError, "Could not issue WebSocket ticket")
			return
		}
		ticket := base64.RawURLEncoding.EncodeToString(raw)
		hash := sha256.Sum256([]byte(ticket))
		expiresAt := time.Now().Add(chatTicketTTL)

		if _, err := db.Exec(r.Context(), `
			DELETE FROM chat_ws_tickets
			WHERE expires_at < NOW()
			   OR consumed_at < NOW() - INTERVAL '1 day'
		`); err != nil {
			writeError(w, http.StatusInternalServerError, "Could not issue WebSocket ticket")
			return
		}
		insertResult, err := db.Exec(r.Context(), `
			INSERT INTO chat_ws_tickets (ticket_hash, user_id, expires_at)
			SELECT $1, id, $3
			FROM users
			WHERE id = $2 AND role = 'student' AND is_verified
		`, hash[:], userID, expiresAt)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "Could not issue WebSocket ticket")
			return
		}
		if insertResult.RowsAffected() != 1 {
			writeError(w, http.StatusForbidden, "Only verified students can use chat")
			return
		}

		writeJSON(w, http.StatusCreated, map[string]any{
			"ticket":     ticket,
			"expires_in": int64(chatTicketTTL.Seconds()),
		})
	}
}

// ChatWebSocket consumes a one-use ticket and serves authenticated chat events.
func ChatWebSocket(db *pgxpool.Pool, hub *ChatHub, allowedOrigins map[string]bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin == "" || !allowedOrigins[origin] {
			writeError(w, http.StatusForbidden, "WebSocket origin is not allowed")
			return
		}

		ticket := r.URL.Query().Get("ticket")
		decoded, err := base64.RawURLEncoding.DecodeString(ticket)
		if err != nil || len(decoded) != 32 || base64.RawURLEncoding.EncodeToString(decoded) != ticket {
			writeError(w, http.StatusUnauthorized, "Invalid or expired WebSocket ticket")
			return
		}
		hash := sha256.Sum256([]byte(ticket))

		var userID int64
		err = db.QueryRow(r.Context(), `
			UPDATE chat_ws_tickets t
			SET consumed_at = NOW()
			FROM users u
			WHERE t.ticket_hash = $1
			  AND t.user_id = u.id
			  AND t.consumed_at IS NULL
			  AND t.expires_at > NOW()
			  AND u.role = 'student'
			  AND u.is_verified = TRUE
			RETURNING t.user_id
		`, hash[:]).Scan(&userID)
		if errors.Is(err, pgx.ErrNoRows) {
			writeError(w, http.StatusUnauthorized, "Invalid or expired WebSocket ticket")
			return
		}
		if err != nil {
			writeError(w, http.StatusInternalServerError, "Could not validate WebSocket ticket")
			return
		}

		client, ok := hub.subscribe(userID)
		if !ok {
			writeError(w, http.StatusTooManyRequests, "Too many active chat connections")
			return
		}
		defer hub.unsubscribe(userID, client)

		conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{
			// Origin was matched against the configured exact-origin allowlist above.
			InsecureSkipVerify: true,
		})
		if err != nil {
			return
		}
		defer conn.CloseNow()
		conn.SetReadLimit(chatWebSocketLimit)
		connCtx, cancelConn := context.WithCancel(context.Background())
		defer cancelConn()

		readDone := make(chan struct{})
		go func() {
			defer close(readDone)
			readChatSocket(connCtx, conn, db, hub, userID, client)
		}()

		pingTicker := time.NewTicker(30 * time.Second)
		defer pingTicker.Stop()

		for {
			select {
			case <-client.done:
				_ = conn.Close(closeStatusGoingAway, "connection is closing")
				return
			case <-readDone:
				return
			case payload := <-client.outgoing:
				ctx, cancel := context.WithTimeout(connCtx, 5*time.Second)
				err := conn.Write(ctx, websocket.MessageText, payload)
				cancel()
				if err != nil {
					return
				}
			case <-pingTicker.C:
				ctx, cancel := context.WithTimeout(connCtx, 5*time.Second)
				err := conn.Ping(ctx)
				cancel()
				if err != nil {
					return
				}
			}
		}
	}
}

const closeStatusGoingAway = websocket.StatusGoingAway

func readChatSocket(ctx context.Context, conn *websocket.Conn, db *pgxpool.Pool, hub *ChatHub, userID int64, client *chatHubClient) {
	for {
		messageType, payload, err := conn.Read(ctx)
		if err != nil {
			return
		}
		if messageType != websocket.MessageText {
			queueChatSocketError(client, 0, "Only text chat messages are supported")
			continue
		}

		request, err := decodeChatSocketSend(payload)
		if err != nil {
			queueChatSocketError(client, 0, "Invalid message request")
			continue
		}
		request.Content = strings.TrimSpace(request.Content)
		if request.Type != "message.send" || request.ConversationID < 1 ||
			request.Content == "" || utf8.RuneCountInString(request.Content) > maxChatMessageLength {
			queueChatSocketError(client, request.ConversationID, "Message must be 1-4000 characters")
			continue
		}

		message, userIDs, err := persistChatMessage(ctx, db, request.ConversationID, userID, request.Content)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				queueChatSocketError(client, request.ConversationID, "Conversation not found")
			} else {
				queueChatSocketError(client, request.ConversationID, "Could not send message")
			}
			continue
		}

		event, err := json.Marshal(chatSocketEvent{
			Type: "message.created", ConversationID: request.ConversationID, Message: &message,
		})
		if err != nil {
			queueChatSocketError(client, request.ConversationID, "Could not send message")
			continue
		}
		hub.publish(userIDs, event)
	}
}

func decodeChatSocketSend(payload []byte) (chatSocketSend, error) {
	var request chatSocketSend
	decoder := json.NewDecoder(bytes.NewReader(payload))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&request); err != nil {
		return chatSocketSend{}, err
	}
	var trailing any
	if err := decoder.Decode(&trailing); err == nil {
		return chatSocketSend{}, errors.New("multiple JSON values")
	} else if !errors.Is(err, io.EOF) {
		return chatSocketSend{}, err
	}
	return request, nil
}

func persistChatMessage(ctx context.Context, db chatDatabase, conversationID, senderID int64, content string) (chatMessage, []int64, error) {
	var message chatMessage
	var userOneID, userTwoID int64
	err := db.QueryRow(ctx, `
		WITH eligible AS (
			SELECT c.id, c.user_one_id, c.user_two_id
			FROM chat_conversations c
			JOIN chat_participants sender_member
			  ON sender_member.conversation_id = c.id AND sender_member.user_id = $2
			JOIN users sender
			  ON sender.id = sender_member.user_id
			 AND sender.role = 'student' AND sender.is_verified = TRUE
			JOIN users other
			  ON other.id = CASE
				  WHEN c.user_one_id = $2 THEN c.user_two_id ELSE c.user_one_id
			  END
			 AND other.role = 'student' AND other.is_verified = TRUE
			JOIN chat_participants other_member
			  ON other_member.conversation_id = c.id AND other_member.user_id = other.id
			WHERE c.id = $1
		), inserted AS (
			INSERT INTO chat_messages (conversation_id, sender_id, content)
			SELECT id, $2, $3 FROM eligible
			RETURNING id, conversation_id, sender_id, content, created_at
		), touched AS (
			UPDATE chat_conversations
			SET updated_at = NOW()
			WHERE id = $1 AND EXISTS (SELECT 1 FROM inserted)
		)
		SELECT inserted.id, inserted.sender_id, inserted.content, inserted.created_at::text,
		       eligible.user_one_id, eligible.user_two_id
		FROM inserted
		JOIN eligible ON eligible.id = inserted.conversation_id
	`, conversationID, senderID, content).Scan(
		&message.ID, &message.SenderID, &message.Content, &message.CreatedAt, &userOneID, &userTwoID,
	)
	if err != nil {
		return chatMessage{}, nil, err
	}
	return message, []int64{userOneID, userTwoID}, nil
}

func queueChatSocketError(client *chatHubClient, conversationID int64, message string) {
	payload, err := json.Marshal(chatSocketEvent{
		Type: "error", ConversationID: conversationID, Error: message,
	})
	if err != nil {
		return
	}
	select {
	case <-client.done:
	case client.outgoing <- payload:
	default:
		client.stop()
	}
}
