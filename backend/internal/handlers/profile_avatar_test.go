package handlers

import (
	"bytes"
	"context"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

	"project250/backend/internal/images"
)

type profileAvatarStorageStub struct {
	publicID string
	deleted  []string
}

func (*profileAvatarStorageStub) Upload(context.Context, string, string, io.Reader) (images.Asset, error) {
	return images.Asset{}, nil
}

func (s *profileAvatarStorageStub) Delete(_ context.Context, publicID string) error {
	s.deleted = append(s.deleted, publicID)
	return nil
}

func (s *profileAvatarStorageStub) PublicIDFromURL(string) (string, bool) {
	return s.publicID, true
}

func TestParseProfileAvatarRequestAcceptsSupportedImage(t *testing.T) {
	request, recorder := profileAvatarRequest(t, []byte{0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a})
	_, contentType, err := parseProfileAvatarRequest(recorder, request)
	if request.MultipartForm != nil {
		defer request.MultipartForm.RemoveAll()
	}
	if err != nil {
		t.Fatalf("parseProfileAvatarRequest() error = %v", err)
	}
	if contentType != "image/png" {
		t.Fatalf("content type = %q, want image/png", contentType)
	}
}

func TestParseProfileAvatarRequestRejectsUnsupportedImage(t *testing.T) {
	request, recorder := profileAvatarRequest(t, []byte("not an image"))
	_, _, err := parseProfileAvatarRequest(recorder, request)
	if request.MultipartForm != nil {
		defer request.MultipartForm.RemoveAll()
	}
	if err == nil {
		t.Fatal("parseProfileAvatarRequest() accepted unsupported file content")
	}
}

func TestParseProfileAvatarRequestRejectsOversizedImage(t *testing.T) {
	request, recorder := profileAvatarRequest(
		t,
		make([]byte, images.MaxPostImageSize+1),
	)
	_, _, err := parseProfileAvatarRequest(recorder, request)
	if request.MultipartForm != nil {
		defer request.MultipartForm.RemoveAll()
	}
	if err == nil {
		t.Fatal("parseProfileAvatarRequest() accepted an image larger than 5 MiB")
	}
}

func TestCleanupPreviousProfileAvatarOnlyDeletesOwnAvatar(t *testing.T) {
	storage := &profileAvatarStorageStub{publicID: "connectsust/avatars/8/image"}
	cleanupPreviousProfileAvatar(storage, "https://example.test/other.jpg", 7)
	if len(storage.deleted) != 0 {
		t.Fatalf("deleted assets = %v, want none for another user's avatar", storage.deleted)
	}

	storage.publicID = "connectsust/avatars/7/image"
	cleanupPreviousProfileAvatar(storage, "https://example.test/own.jpg", 7)
	if len(storage.deleted) != 1 || storage.deleted[0] != storage.publicID {
		t.Fatalf("deleted assets = %v, want only current user's avatar", storage.deleted)
	}
}

func profileAvatarRequest(t *testing.T, data []byte) (*http.Request, *httptest.ResponseRecorder) {
	t.Helper()

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	file, err := writer.CreateFormFile("image", "avatar.png")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := file.Write(data); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}

	request := httptest.NewRequest(http.MethodPost, "/api/v1/me/profile/avatar", &body)
	request.Header.Set("Content-Type", writer.FormDataContentType())
	return request, httptest.NewRecorder()
}
