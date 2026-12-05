package handlers

import (
	"context"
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
	*dest[1].(*interface{}) = time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	return nil
}

func performCreatePost(t *testing.T, db postCreator, body string) *httptest.ResponseRecorder {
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

	req := httptest.NewRequest(http.MethodPost, "/api/v1/posts", strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+tokenString)
	rec := httptest.NewRecorder()
	middleware.RequireAuth(testJWTSecret)(CreatePost(db)).ServeHTTP(rec, req)
	return rec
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

func TestCreatePostReturnsInternalServerErrorOnDatabaseError(t *testing.T) {
	db := postCreatorFunc(func(_ context.Context, _ string, _ ...any) pgx.Row {
		return postRow{err: errors.New("database failure")}
	})

	rec := performCreatePost(t, db, `{"category_id":3,"post_type":"general","title":"A test post","content":"Post body"}`)
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("got status %d, want %d: %s", rec.Code, http.StatusInternalServerError, rec.Body.String())
	}
}
