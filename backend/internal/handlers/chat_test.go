package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func (db chatDBStub) Exec(_ context.Context, query string, args ...any) (pgconn.CommandTag, error) {
	if db.exec == nil {
		return pgconn.NewCommandTag("DELETE 0"), nil
	}
	return db.exec(query, args...)
}

type chatDBStub struct {
	queryRow func(string, ...any) pgx.Row
	query    func(string, ...any) (pgx.Rows, error)
	exec     func(string, ...any) (pgconn.CommandTag, error)
}

func (db chatDBStub) QueryRow(_ context.Context, query string, args ...any) pgx.Row {
	if db.queryRow == nil {
		return authRow{err: errors.New("unexpected query")}
	}
	return db.queryRow(query, args...)
}

func (db chatDBStub) Query(_ context.Context, query string, args ...any) (pgx.Rows, error) {
	if db.query == nil {
		return nil, errors.New("unexpected query")
	}
	return db.query(query, args...)
}

func TestCreateChatConversationRejectsSelfMessaging(t *testing.T) {
	queryCount := 0
	db := chatDBStub{queryRow: func(string, ...any) pgx.Row {
		queryCount++
		return authRow{err: errors.New("unexpected query")}
	}}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/chat/conversations", strings.NewReader(`{"user_id":7}`))
	rec := performAuthenticatedRequest(t, CreateChatConversation(db), req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d; body: %s", rec.Code, http.StatusBadRequest, rec.Body.String())
	}
	if queryCount != 0 {
		t.Fatalf("database queried %d times for self-messaging", queryCount)
	}
}

func TestDecodeChatSocketSendRejectsSpoofedSenderAndTrailingJSON(t *testing.T) {
	for _, payload := range []string{
		`{"type":"message.send","conversation_id":42,"content":"hi","sender_id":9}`,
		`{"type":"message.send","conversation_id":42,"content":"hi"} {}`,
	} {
		if _, err := decodeChatSocketSend([]byte(payload)); err == nil {
			t.Errorf("decodeChatSocketSend accepted invalid payload %s", payload)
		}
	}
}

func TestIssueChatWebSocketTicketReturnsShortLivedOpaqueTicket(t *testing.T) {
	var insertHash []byte
	var execCount int
	db := chatDBStub{exec: func(query string, args ...any) (pgconn.CommandTag, error) {
		execCount++
		if execCount == 1 {
			if !strings.Contains(query, "DELETE FROM chat_ws_tickets") {
				t.Fatal("expected expired-ticket cleanup first")
			}
			return pgconn.NewCommandTag("DELETE 0"), nil
		}
		if !strings.Contains(query, "INSERT INTO chat_ws_tickets") {
			t.Fatal("expected ticket insert")
		}
		insertHash = append([]byte(nil), args[0].([]byte)...)
		return pgconn.NewCommandTag("INSERT 0 1"), nil
	}}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/chat/ws-ticket", nil)
	rec := performAuthenticatedRequest(t, IssueChatWebSocketTicket(db), req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d; body: %s", rec.Code, http.StatusCreated, rec.Body.String())
	}
	var response struct {
		Ticket    string `json:"ticket"`
		ExpiresIn int64  `json:"expires_in"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	if len(response.Ticket) != 43 || response.ExpiresIn != int64(chatTicketTTL.Seconds()) {
		t.Fatalf("unexpected ticket response: %#v", response)
	}
	if len(insertHash) != 32 {
		t.Fatalf("stored hash length = %d, want 32", len(insertHash))
	}
}

func TestChatWebSocketRejectsUnlistedOriginsBeforeDatabaseAccess(t *testing.T) {
	handler := ChatWebSocket(nil, NewChatHub(), map[string]bool{"https://app.example": true})
	req := httptest.NewRequest(http.MethodGet, "/api/v1/chat/ws?ticket=invalid", nil)
	req.Header.Set("Origin", "https://evil.example")
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusForbidden)
	}
}

func TestChatHubDeliversAndClosesClientsOnShutdown(t *testing.T) {
	hub := NewChatHub()
	client, ok := hub.subscribe(7)
	if !ok {
		t.Fatal("subscribe() rejected a new client")
	}

	hub.publish([]int64{7, 9}, []byte("persisted"))
	select {
	case payload := <-client.outgoing:
		if string(payload) != "persisted" {
			t.Fatalf("published payload = %q", payload)
		}
	default:
		t.Fatal("published message was not queued")
	}

	hub.Shutdown()
	select {
	case <-client.done:
	default:
		t.Fatal("shutdown did not close the connected client")
	}
	if _, ok := hub.subscribe(7); ok {
		t.Fatal("hub accepted a client after shutdown")
	}
}

func TestCreateChatConversationUsesCanonicalPairAndReusesConversation(t *testing.T) {
	queries := 0
	db := chatDBStub{queryRow: func(query string, args ...any) pgx.Row {
		queries++
		switch queries {
		case 1:
			return authRow{values: []any{true, true}}
		case 2:
			if !strings.Contains(query, "ON CONFLICT (user_one_id, user_two_id)") {
				t.Fatal("conversation insert does not reuse the unique participant pair")
			}
			if !reflect.DeepEqual(args, []any{int64(7), int64(9)}) {
				t.Fatalf("conversation participants = %#v, want canonical IDs [7, 9]", args)
			}
			return authRow{values: []any{int64(42)}}
		default:
			return authRow{err: errors.New("unexpected query")}
		}
	}}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/chat/conversations", strings.NewReader(`{"user_id":9}`))
	rec := performAuthenticatedRequest(t, CreateChatConversation(db), req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body: %s", rec.Code, http.StatusOK, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"conversation_id":42`) {
		t.Fatalf("response does not contain existing conversation ID: %s", rec.Body.String())
	}
}

func TestGetChatHistoryHidesConversationsFromNonParticipants(t *testing.T) {
	queryCount := 0
	db := chatDBStub{queryRow: func(string, ...any) pgx.Row {
		queryCount++
		return authRow{values: []any{false}}
	}}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/chat/conversations/42/messages", nil)
	rec := performAuthenticatedRequest(t, GetChatHistory(db), req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d; body: %s", rec.Code, http.StatusNotFound, rec.Body.String())
	}
	if queryCount != 1 {
		t.Fatalf("database query count = %d, want membership check only", queryCount)
	}
}

func TestDecodeChatJSONRejectsUnknownAndTrailingFields(t *testing.T) {
	for _, body := range []string{
		`{"content":"hello","sender_id":9}`,
		`{"content":"hello"} {"content":"spoofed"}`,
	} {
		t.Run(body, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
			var decoded struct {
				Content string `json:"content"`
			}
			if err := decodeChatJSON(req, &decoded); err == nil {
				t.Fatal("decodeChatJSON accepted an unknown field or trailing JSON")
			}
		})
	}
}

func TestParseChatIDRejectsInvalidIDs(t *testing.T) {
	for _, raw := range []string{"", "0", "-1", "abc", "1.5"} {
		if _, err := parseChatID(raw); err == nil {
			t.Errorf("parseChatID(%q) accepted invalid ID", raw)
		}
	}
}
