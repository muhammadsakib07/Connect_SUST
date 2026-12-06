package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"project250/backend/internal/middleware"

	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5"
)

const testJWTSecret = "test-secret-with-at-least-thirty-two-characters"

type postCreatorFunc func(context.Context, string, ...any) pgx.Row

func (f postCreatorFunc) QueryRow(ctx context.Context, query string, args ...any) pgx.Row {
	return f(ctx, query, args...)
}

type postRow struct {
	err error
}

func (r postRow) Scan(dest ...any) error {
	if r.err != nil {
		return r.err
	}

	*dest[0].(*int64) = 42
	if len(dest) > 1 {
		*dest[1].(*interface{}) = time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	}
	return nil
}

func performAuthenticatedPost(
	t *testing.T,
	handler http.Handler,
	path string,
	body string,
) *httptest.ResponseRecorder {
	t.Helper()

	now := time.Now()
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, &middleware.Claims{
		Username: "test-user",
		Role:     "user",
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   "7",
			Issuer:    "ConnectSUST",
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(time.Hour)),
		},
	})
	tokenString, err := token.SignedString([]byte(testJWTSecret))
	if err != nil {
		t.Fatal(err)
	}

	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	req.SetPathValue("id", "42")
	req.Header.Set("Authorization", "Bearer "+tokenString)
	rec := httptest.NewRecorder()
	middleware.RequireAuth(testJWTSecret)(handler).ServeHTTP(rec, req)
	return rec
}

func performCreatePost(t *testing.T, db postCreator, body string) *httptest.ResponseRecorder {
	t.Helper()
	return performAuthenticatedPost(t, CreatePost(db), "/api/v1/posts", body)
}

func performUpdatePost(t *testing.T, db postCreator, body string) *httptest.ResponseRecorder {
	t.Helper()
	return performAuthenticatedPost(t, UpdatePost(db), "/api/v1/posts/42", body)
}

func encodePostRequest(t *testing.T, value any) string {
	t.Helper()

	body, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return string(body)
}

func TestCreatePostAllowsMissingCategory(t *testing.T) {
	var gotCategory any
	db := postCreatorFunc(func(_ context.Context, _ string, args ...any) pgx.Row {
		gotCategory = args[1]
		return postRow{}
	})

	rec := performCreatePost(t, db, `{"post_type":"general","title":"A test post","content":"Post body"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("got status %d, want %d: %s", rec.Code, http.StatusCreated, rec.Body.String())
	}
	category, ok := gotCategory.(*int64)
	if !ok || category != nil {
		t.Fatalf("category argument = %v, want nil", gotCategory)
	}
}

func TestCreatePostContentLength(t *testing.T) {
	tests := []struct {
		name        string
		content     string
		wantStatus  int
		wantDBCall  bool
		wantMessage string
	}{
		{
			name:        "empty content",
			content:     "   ",
			wantStatus:  http.StatusBadRequest,
			wantMessage: "Content must be between 1 and 10000 characters",
		},
		{
			name:       "maximum content length",
			content:    strings.Repeat("é", maxPostContentLength),
			wantStatus: http.StatusCreated,
			wantDBCall: true,
		},
		{
			name:        "content exceeds maximum",
			content:     strings.Repeat("é", maxPostContentLength+1),
			wantStatus:  http.StatusBadRequest,
			wantMessage: "Content must be between 1 and 10000 characters",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			dbCalled := false
			db := postCreatorFunc(func(_ context.Context, _ string, _ ...any) pgx.Row {
				dbCalled = true
				return postRow{}
			})

			body := encodePostRequest(t, map[string]string{
				"post_type": "general",
				"title":     "A test post",
				"content":   test.content,
			})
			rec := performCreatePost(t, db, body)

			if rec.Code != test.wantStatus {
				t.Fatalf("got status %d, want %d: %s", rec.Code, test.wantStatus, rec.Body.String())
			}
			if dbCalled != test.wantDBCall {
				t.Fatalf("database called = %t, want %t", dbCalled, test.wantDBCall)
			}
			if test.wantMessage != "" && !strings.Contains(rec.Body.String(), test.wantMessage) {
				t.Fatalf("response %q does not contain %q", rec.Body.String(), test.wantMessage)
			}
		})
	}
}

func TestUpdatePostContentLength(t *testing.T) {
	tests := []struct {
		name        string
		content     string
		wantStatus  int
		wantDBCall  bool
		wantMessage string
	}{
		{
			name:        "empty content",
			content:     "   ",
			wantStatus:  http.StatusBadRequest,
			wantMessage: "Content is required",
		},
		{
			name:       "maximum content length",
			content:    strings.Repeat("é", maxPostContentLength),
			wantStatus: http.StatusOK,
			wantDBCall: true,
		},
		{
			name:        "content exceeds maximum",
			content:     strings.Repeat("é", maxPostContentLength+1),
			wantStatus:  http.StatusBadRequest,
			wantMessage: "Content must be between 1 and 10000 characters",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			dbCalled := false
			db := postCreatorFunc(func(_ context.Context, _ string, _ ...any) pgx.Row {
				dbCalled = true
				return postRow{}
			})

			body := encodePostRequest(t, map[string]string{
				"title":   "A test post",
				"content": test.content,
			})
			rec := performUpdatePost(t, db, body)

			if rec.Code != test.wantStatus {
				t.Fatalf("got status %d, want %d: %s", rec.Code, test.wantStatus, rec.Body.String())
			}
			if dbCalled != test.wantDBCall {
				t.Fatalf("database called = %t, want %t", dbCalled, test.wantDBCall)
			}
			if test.wantMessage != "" && !strings.Contains(rec.Body.String(), test.wantMessage) {
				t.Fatalf("response %q does not contain %q", rec.Body.String(), test.wantMessage)
			}
		})
	}
}

func TestCreatePostReturnsInternalServerErrorOnDatabaseError(t *testing.T) {
	db := postCreatorFunc(func(_ context.Context, _ string, _ ...any) pgx.Row {
		return postRow{err: errors.New("database failure")}
	})

	rec := performCreatePost(t, db, `{"category_id":3,"post_type":"general","title":"A test post","content":"Post body"}`)
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("got status %d, want %d: %s", rec.Code, http.StatusInternalServerError, rec.Body.String())
	}
}
