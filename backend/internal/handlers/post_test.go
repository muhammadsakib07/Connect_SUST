package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"project250/backend/internal/images"
	"project250/backend/internal/middleware"

	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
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

	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	return performAuthenticatedRequest(t, handler, req)
}

func performAuthenticatedRequest(
	t *testing.T,
	handler http.Handler,
	req *http.Request,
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

	req.SetPathValue("id", "42")
	req.Header.Set("Authorization", "Bearer "+tokenString)
	rec := httptest.NewRecorder()
	authDB := authDBStub{
		queryRow: func(string, ...any) pgx.Row {
			return authRow{values: []any{true, "student@student.sust.edu", "student"}}
		},
	}
	middleware.RequireAuth(testJWTSecret, authDB, "")(handler).ServeHTTP(rec, req)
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

type postTransactionStub struct {
	execErr    error
	committed  bool
	rolledBack bool
	imageURL   string
}

func (tx *postTransactionStub) QueryRow(context.Context, string, ...any) pgx.Row {
	return postRow{}
}

func (tx *postTransactionStub) Exec(_ context.Context, _ string, args ...any) (pgconn.CommandTag, error) {
	if len(args) > 1 {
		tx.imageURL, _ = args[1].(string)
	}
	return pgconn.NewCommandTag("INSERT 0 1"), tx.execErr
}

func (tx *postTransactionStub) Commit(context.Context) error {
	tx.committed = true
	return nil
}

func (tx *postTransactionStub) Rollback(context.Context) error {
	tx.rolledBack = true
	return nil
}

type postImageStorageStub struct {
	asset      images.Asset
	uploadErr  error
	deleteErr  error
	deletedIDs []string
}

func (storage *postImageStorageStub) Upload(
	_ context.Context,
	_ string,
	_ string,
	file io.Reader,
) (images.Asset, error) {
	_, _ = io.Copy(io.Discard, file)
	return storage.asset, storage.uploadErr
}

func (*postImageStorageStub) PublicIDFromURL(string) (string, bool) {
	return "", false
}

func (storage *postImageStorageStub) Delete(_ context.Context, publicID string) error {
	storage.deletedIDs = append(storage.deletedIDs, publicID)
	return storage.deleteErr
}

func createMultipartPostRequest(t *testing.T) *http.Request {
	t.Helper()
	body := &bytes.Buffer{}
	form := multipart.NewWriter(body)
	for name, value := range map[string]string{
		"post_type": "general",
		"title":     "A post with a photo",
		"content":   "Post body",
	} {
		if err := form.WriteField(name, value); err != nil {
			t.Fatal(err)
		}
	}
	file, err := form.CreateFormFile("images", "photo.png")
	if err != nil {
		t.Fatal(err)
	}
	_, err = file.Write([]byte{0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a})
	if err != nil {
		t.Fatal(err)
	}
	if err := form.Close(); err != nil {
		t.Fatal(err)
	}

	req := httptest.NewRequest(http.MethodPost, "/api/v1/posts", body)
	req.Header.Set("Content-Type", form.FormDataContentType())
	return req
}

func TestCreatePostRollsBackAndDeletesImagesWhenDatabaseSaveFails(t *testing.T) {
	tx := &postTransactionStub{execErr: errors.New("database failure")}
	storage := &postImageStorageStub{
		asset: images.Asset{
			URL:      "https://res.cloudinary.com/test/image/upload/post.png",
			PublicID: "connectsust/posts/42/photo",
		},
	}
	options := CreatePostOptions{
		ImageStorage: storage,
		BeginTransaction: func(context.Context) (PostTransaction, error) {
			return tx, nil
		},
	}
	handler := CreatePost(postCreatorFunc(func(context.Context, string, ...any) pgx.Row {
		t.Fatal("multipart post creation must use its transaction")
		return nil
	}), options)

	rec := performAuthenticatedRequest(t, handler, createMultipartPostRequest(t))
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("got status %d, want %d: %s", rec.Code, http.StatusInternalServerError, rec.Body.String())
	}
	if !tx.rolledBack || tx.committed {
		t.Fatalf("transaction state = rolled back %t, committed %t; want rollback only", tx.rolledBack, tx.committed)
	}
	if len(storage.deletedIDs) != 1 || storage.deletedIDs[0] != storage.asset.PublicID {
		t.Fatalf("deleted assets = %v, want [%q]", storage.deletedIDs, storage.asset.PublicID)
	}
}

func TestCreatePostWithImagesCommitsImageURL(t *testing.T) {
	tx := &postTransactionStub{}
	storage := &postImageStorageStub{
		asset: images.Asset{
			URL:      "https://res.cloudinary.com/test/image/upload/post.png",
			PublicID: "connectsust/posts/42/photo",
		},
	}
	options := CreatePostOptions{
		ImageStorage: storage,
		BeginTransaction: func(context.Context) (PostTransaction, error) {
			return tx, nil
		},
	}
	handler := CreatePost(postCreatorFunc(func(context.Context, string, ...any) pgx.Row {
		t.Fatal("multipart post creation must use its transaction")
		return nil
	}), options)

	rec := performAuthenticatedRequest(t, handler, createMultipartPostRequest(t))
	if rec.Code != http.StatusCreated {
		t.Fatalf("got status %d, want %d: %s", rec.Code, http.StatusCreated, rec.Body.String())
	}
	if !tx.committed || tx.rolledBack {
		t.Fatalf("transaction state = committed %t, rolled back %t; want commit only", tx.committed, tx.rolledBack)
	}
	if tx.imageURL != storage.asset.URL {
		t.Fatalf("stored image URL = %q, want %q", tx.imageURL, storage.asset.URL)
	}
	if len(storage.deletedIDs) != 0 {
		t.Fatalf("deleted assets = %v, want none", storage.deletedIDs)
	}
}

func TestParseCreatePostRequestRejectsNonImageFiles(t *testing.T) {
	req := createMultipartPostRequest(t)
	body := &bytes.Buffer{}
	form := multipart.NewWriter(body)
	if err := form.WriteField("post_type", "general"); err != nil {
		t.Fatal(err)
	}
	file, err := form.CreateFormFile("images", "not-an-image.txt")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := file.Write([]byte("not an image")); err != nil {
		t.Fatal(err)
	}
	if err := form.Close(); err != nil {
		t.Fatal(err)
	}
	req.Body = io.NopCloser(bytes.NewReader(body.Bytes()))
	req.ContentLength = int64(body.Len())
	req.Header.Set("Content-Type", form.FormDataContentType())

	_, _, err = parseCreatePostRequest(httptest.NewRecorder(), req)
	if err == nil || !strings.Contains(err.Error(), "Only JPEG, PNG, and WebP") {
		t.Fatalf("parseCreatePostRequest() error = %v, want unsupported image error", err)
	}
	if req.MultipartForm != nil {
		req.MultipartForm.RemoveAll()
	}
}
