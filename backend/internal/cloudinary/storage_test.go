package cloudinary

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestNewRequiresCompleteConfiguration(t *testing.T) {
	storage, err := New("", "", "")
	if err != nil || storage != nil {
		t.Fatalf("New with no configuration = (%v, %v), want (nil, nil)", storage, err)
	}

	if _, err := New("cloud", "key", ""); err == nil {
		t.Fatal("New with partial configuration succeeded")
	}
}

func TestUploadAndDeleteUseSignedRequests(t *testing.T) {
	var storage *Storage
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseMultipartForm(1 << 20); err != nil {
			t.Errorf("ParseMultipartForm() error = %v", err)
			return
		}

		params := map[string]string{
			"public_id": r.FormValue("public_id"),
			"timestamp": r.FormValue("timestamp"),
		}
		if got, want := r.FormValue("signature"), storage.signature(params); got != want {
			t.Errorf("signature = %q, want %q", got, want)
		}
		if r.FormValue("api_key") != storage.apiKey {
			t.Errorf("api_key = %q, want configured key", r.FormValue("api_key"))
		}

		switch r.URL.Path {
		case "/v1_1/test-cloud/image/upload":
			file, _, err := r.FormFile("file")
			if err != nil {
				t.Errorf("FormFile() error = %v", err)
			} else {
				data, readErr := io.ReadAll(file)
				file.Close()
				if readErr != nil || !bytes.Equal(data, []byte("image data")) {
					t.Errorf("uploaded file data = %q, read error = %v", data, readErr)
				}
			}
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(map[string]string{
				"secure_url": "https://res.cloudinary.com/test-cloud/image/upload/v123/" +
					r.FormValue("public_id") + ".png",
				"public_id": r.FormValue("public_id"),
			})
		case "/v1_1/test-cloud/image/destroy":
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(map[string]string{"result": "ok"})
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	var err error
	storage, err = New("test-cloud", "test-key", "test-secret")
	if err != nil {
		t.Fatal(err)
	}
	storage.baseURL = server.URL

	asset, err := storage.Upload(context.Background(), "connectsust/posts/42", "image/png", bytes.NewReader([]byte("image data")))
	if err != nil {
		t.Fatalf("Upload() error = %v", err)
	}
	if asset.URL == "" || asset.PublicID == "" {
		t.Fatalf("Upload() asset = %#v, want URL and public ID", asset)
	}
	if err := storage.Delete(context.Background(), asset.PublicID); err != nil {
		t.Fatalf("Delete() error = %v", err)
	}
}

func TestPublicIDFromURLOnlyAcceptsThisCloudAndVersionedImageURLs(t *testing.T) {
	storage, err := New("test-cloud", "test-key", "test-secret")
	if err != nil {
		t.Fatal(err)
	}

	publicID, ok := storage.PublicIDFromURL(
		"https://res.cloudinary.com/test-cloud/image/upload/v123/connectsust/avatars/42/photo.jpg",
	)
	if !ok || publicID != "connectsust/avatars/42/photo" {
		t.Fatalf("PublicIDFromURL() = (%q, %t), want own Cloudinary public ID", publicID, ok)
	}

	for _, value := range []string{
		"https://example.com/image.jpg",
		"https://res.cloudinary.com/other-cloud/image/upload/v123/connectsust/avatars/42/photo.jpg",
		"https://res.cloudinary.com/test-cloud/image/upload/v123/users/7/photo.jpg",
	} {
		if publicID, ok := storage.PublicIDFromURL(value); ok {
			t.Errorf("PublicIDFromURL(%q) = (%q, true), want rejection", value, publicID)
		}
	}
}
