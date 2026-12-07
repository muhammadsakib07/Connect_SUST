package cloudinary

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"path"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"project250/backend/internal/images"
)

const maxCloudinaryResponseSize = 1 << 20

var cloudNamePattern = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)
var storageFolderPattern = regexp.MustCompile(`^connectsust/(posts|avatars)/[0-9]+$`)

type Storage struct {
	cloudName string
	apiKey    string
	apiSecret string
	baseURL   string
	client    *http.Client
}

func New(cloudName, apiKey, apiSecret string) (*Storage, error) {
	cloudName = strings.TrimSpace(cloudName)
	apiKey = strings.TrimSpace(apiKey)
	apiSecret = strings.TrimSpace(apiSecret)

	if cloudName == "" && apiKey == "" && apiSecret == "" {
		return nil, nil
	}
	if cloudName == "" || apiKey == "" || apiSecret == "" {
		return nil, fmt.Errorf("CLOUDINARY_CLOUD_NAME, CLOUDINARY_API_KEY, and CLOUDINARY_API_SECRET must all be configured")
	}
	if !cloudNamePattern.MatchString(cloudName) {
		return nil, fmt.Errorf("CLOUDINARY_CLOUD_NAME contains invalid characters")
	}

	return &Storage{
		cloudName: cloudName,
		apiKey:    apiKey,
		apiSecret: apiSecret,
		baseURL:   "https://api.cloudinary.com",
		client:    &http.Client{Timeout: 20 * time.Second},
	}, nil
}

func (s *Storage) Upload(
	ctx context.Context,
	folder string,
	contentType string,
	file io.Reader,
) (images.Asset, error) {
	if !storageFolderPattern.MatchString(folder) {
		return images.Asset{}, fmt.Errorf("invalid Cloudinary storage folder")
	}

	randomID := make([]byte, 16)
	if _, err := rand.Read(randomID); err != nil {
		return images.Asset{}, fmt.Errorf("could not create upload identifier")
	}

	extension, ok := imageExtension(contentType)
	if !ok {
		return images.Asset{}, fmt.Errorf("unsupported image type")
	}

	asset := images.Asset{
		PublicID: fmt.Sprintf("%s/%s", folder, hex.EncodeToString(randomID)),
	}
	params := map[string]string{
		"public_id": asset.PublicID,
		"timestamp": strconv.FormatInt(time.Now().Unix(), 10),
	}

	body := &bytes.Buffer{}
	form := multipart.NewWriter(body)
	for key, value := range map[string]string{
		"timestamp": params["timestamp"],
		"public_id": params["public_id"],
		"api_key":   s.apiKey,
		"signature": s.signature(params),
	} {
		if err := form.WriteField(key, value); err != nil {
			return asset, fmt.Errorf("could not prepare image upload")
		}
	}

	part, err := form.CreateFormFile("file", "image."+extension)
	if err != nil {
		return asset, fmt.Errorf("could not prepare image upload")
	}
	if _, err := io.Copy(part, file); err != nil {
		return asset, fmt.Errorf("could not read image for upload")
	}
	if err := form.Close(); err != nil {
		return asset, fmt.Errorf("could not prepare image upload")
	}

	endpoint := fmt.Sprintf(
		"%s/v1_1/%s/image/upload",
		s.baseURL,
		url.PathEscape(s.cloudName),
	)
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, body)
	if err != nil {
		return asset, fmt.Errorf("could not prepare image upload")
	}
	request.Header.Set("Content-Type", form.FormDataContentType())

	response, err := s.client.Do(request)
	if err != nil {
		return asset, fmt.Errorf("Cloudinary image upload request failed")
	}
	defer response.Body.Close()

	var result struct {
		SecureURL string `json:"secure_url"`
		PublicID  string `json:"public_id"`
	}
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return asset, fmt.Errorf("Cloudinary image upload failed with status %d", response.StatusCode)
	}
	if err := json.NewDecoder(io.LimitReader(response.Body, maxCloudinaryResponseSize)).Decode(&result); err != nil {
		return asset, fmt.Errorf("Cloudinary returned an invalid image response")
	}
	if result.SecureURL == "" || result.PublicID != asset.PublicID {
		return asset, fmt.Errorf("Cloudinary returned an incomplete image response")
	}
	resolvedPublicID, ok := s.PublicIDFromURL(result.SecureURL)
	if !ok || resolvedPublicID != asset.PublicID {
		return asset, fmt.Errorf("Cloudinary returned an invalid image URL")
	}

	asset.URL = result.SecureURL
	return asset, nil
}

func (s *Storage) Delete(ctx context.Context, publicID string) error {
	params := map[string]string{
		"public_id": publicID,
		"timestamp": strconv.FormatInt(time.Now().Unix(), 10),
	}

	body := &bytes.Buffer{}
	form := multipart.NewWriter(body)
	for key, value := range map[string]string{
		"public_id": params["public_id"],
		"timestamp": params["timestamp"],
		"api_key":   s.apiKey,
		"signature": s.signature(params),
	} {
		if err := form.WriteField(key, value); err != nil {
			return fmt.Errorf("could not prepare image cleanup request")
		}
	}
	if err := form.Close(); err != nil {
		return fmt.Errorf("could not prepare image cleanup request")
	}

	endpoint := fmt.Sprintf(
		"%s/v1_1/%s/image/destroy",
		s.baseURL,
		url.PathEscape(s.cloudName),
	)
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, body)
	if err != nil {
		return fmt.Errorf("could not prepare image cleanup request")
	}
	request.Header.Set("Content-Type", form.FormDataContentType())

	response, err := s.client.Do(request)
	if err != nil {
		return fmt.Errorf("Cloudinary image cleanup request failed")
	}
	defer response.Body.Close()

	var result struct {
		Result string `json:"result"`
	}
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return fmt.Errorf("Cloudinary image cleanup failed with status %d", response.StatusCode)
	}
	if err := json.NewDecoder(io.LimitReader(response.Body, maxCloudinaryResponseSize)).Decode(&result); err != nil {
		return fmt.Errorf("Cloudinary returned an invalid image cleanup response")
	}
	if result.Result != "ok" && result.Result != "not found" {
		return fmt.Errorf("Cloudinary did not confirm image cleanup")
	}

	return nil
}

func (s *Storage) PublicIDFromURL(value string) (string, bool) {
	parsed, err := url.Parse(value)
	if err != nil ||
		parsed.Scheme != "https" ||
		parsed.Host != "res.cloudinary.com" ||
		parsed.User != nil ||
		parsed.Port() != "" ||
		parsed.RawQuery != "" ||
		parsed.Fragment != "" {
		return "", false
	}

	prefix := fmt.Sprintf("/%s/image/upload/", s.cloudName)
	if !strings.HasPrefix(parsed.Path, prefix) {
		return "", false
	}

	publicPath := strings.TrimPrefix(parsed.Path, prefix)
	segments := strings.Split(publicPath, "/")
	if len(segments) < 2 {
		return "", false
	}
	if versionPattern.MatchString(segments[0]) {
		segments = segments[1:]
	}
	if len(segments) < 2 {
		return "", false
	}

	last := segments[len(segments)-1]
	extension := strings.ToLower(strings.TrimPrefix(path.Ext(last), "."))
	if extension != "jpg" && extension != "jpeg" && extension != "png" && extension != "webp" {
		return "", false
	}
	segments[len(segments)-1] = strings.TrimSuffix(last, path.Ext(last))
	publicID := strings.Join(segments, "/")
	if len(segments) < 4 || !storageFolderPattern.MatchString(strings.Join(segments[:3], "/")) {
		return "", false
	}
	return publicID, true
}

func (s *Storage) signature(params map[string]string) string {
	keys := make([]string, 0, len(params))
	for key := range params {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	var value strings.Builder
	for index, key := range keys {
		if index > 0 {
			value.WriteByte('&')
		}
		value.WriteString(key)
		value.WriteByte('=')
		value.WriteString(params[key])
	}
	value.WriteString(s.apiSecret)
	digest := sha1.Sum([]byte(value.String()))
	return hex.EncodeToString(digest[:])
}

var versionPattern = regexp.MustCompile(`^v[0-9]+$`)

func imageExtension(contentType string) (string, bool) {
	switch contentType {
	case "image/jpeg":
		return "jpg", true
	case "image/png":
		return "png", true
	case "image/webp":
		return "webp", true
	default:
		return "", false
	}
}
