package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"math"
	"mime"
	"mime/multipart"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"project250/backend/internal/images"
	"project250/backend/internal/middleware"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

var phonePattern = regexp.MustCompile(`^(?:\+?88)?01[3-9][0-9]{8}$`)

const maxPostContentLength = 10000

type createPostRequest struct {
	CategoryID   *int64   `json:"category_id"`
	PostType     string   `json:"post_type"`
	Title        string   `json:"title"`
	Content      string   `json:"content"`
	Price        *float64 `json:"price"`
	Location     string   `json:"location"`
	ContactPhone string   `json:"contact_phone"`
}

type postCreator interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}

type PostTransaction interface {
	QueryRow(context.Context, string, ...any) pgx.Row
	Exec(context.Context, string, ...any) (pgconn.CommandTag, error)
	Commit(context.Context) error
	Rollback(context.Context) error
}

type CreatePostOptions struct {
	ImageStorage     images.Storage
	BeginTransaction func(context.Context) (PostTransaction, error)
}

type postImageFile struct {
	header      *multipart.FileHeader
	contentType string
}

func CreatePost(db postCreator, options ...CreatePostOptions) http.HandlerFunc {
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

		defer func() {
			if r.MultipartForm != nil {
				if err := r.MultipartForm.RemoveAll(); err != nil {
					log.Printf("Could not remove temporary post image files: %v", err)
				}
			}
		}()

		req, files, err := parseCreatePostRequest(w, r)
		if err != nil {
			var maxBytesErr *http.MaxBytesError
			if errors.As(err, &maxBytesErr) {
				writeError(w, http.StatusRequestEntityTooLarge, "Upload request exceeds the maximum allowed size")
			} else {
				writeError(w, http.StatusBadRequest, err.Error())
			}
			return
		}
		if validationError := validateCreatePostRequest(&req); validationError != "" {
			writeError(w, http.StatusBadRequest, validationError)
			return
		}

		var postOptions CreatePostOptions
		if len(options) > 0 {
			postOptions = options[0]
		}

		if len(files) > 0 {
			if postOptions.ImageStorage == nil {
				writeError(w, http.StatusServiceUnavailable, "Image uploads are not configured")
				return
			}
			if postOptions.BeginTransaction == nil {
				writeError(w, http.StatusInternalServerError, "Could not create post")
				return
			}

			createPostWithImages(w, r, postOptions, userID, req, files)
			return
		}

		createPostRecord(w, r, db, userID, req)
	}
}

func parseCreatePostRequest(w http.ResponseWriter, r *http.Request) (createPostRequest, []postImageFile, error) {
	mediaType, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if mediaType != "multipart/form-data" {
		r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
		var req createPostRequest
		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&req); err != nil {
			return req, nil, fmt.Errorf("Invalid request")
		}
		return req, nil, nil
	}

	r.Body = http.MaxBytesReader(w, r.Body, images.MaxPostImageRequestSize)
	if err := r.ParseMultipartForm(8 << 20); err != nil {
		return createPostRequest{}, nil, err
	}
	if r.MultipartForm == nil {
		return createPostRequest{}, nil, fmt.Errorf("Invalid multipart request")
	}

	for field := range r.MultipartForm.File {
		if field != "images" {
			return createPostRequest{}, nil, fmt.Errorf("Unexpected uploaded file field")
		}
	}

	var req createPostRequest
	fields := map[string]*string{
		"post_type":     &req.PostType,
		"title":         &req.Title,
		"content":       &req.Content,
		"location":      &req.Location,
		"contact_phone": &req.ContactPhone,
	}
	for name, destination := range fields {
		value, err := multipartValue(r.MultipartForm, name)
		if err != nil {
			return createPostRequest{}, nil, err
		}
		*destination = value
	}

	categoryID, err := multipartValue(r.MultipartForm, "category_id")
	if err != nil {
		return createPostRequest{}, nil, err
	}
	if categoryID != "" {
		value, err := strconv.ParseInt(categoryID, 10, 64)
		if err != nil {
			return createPostRequest{}, nil, fmt.Errorf("Invalid category_id")
		}
		req.CategoryID = &value
	}

	price, err := multipartValue(r.MultipartForm, "price")
	if err != nil {
		return createPostRequest{}, nil, err
	}
	if price != "" {
		value, err := strconv.ParseFloat(price, 64)
		if err != nil {
			return createPostRequest{}, nil, fmt.Errorf("Invalid price")
		}
		req.Price = &value
	}

	headers := r.MultipartForm.File["images"]
	if len(headers) > images.MaxPostImageCount {
		return createPostRequest{}, nil, fmt.Errorf("You can upload at most %d images", images.MaxPostImageCount)
	}
	files := make([]postImageFile, 0, len(headers))
	for _, header := range headers {
		if header.Size == 0 {
			return createPostRequest{}, nil, fmt.Errorf("Selected images cannot be empty")
		}
		if header.Size > images.MaxPostImageSize {
			return createPostRequest{}, nil, fmt.Errorf("Each image must be 5 MB or smaller")
		}

		file, err := header.Open()
		if err != nil {
			return createPostRequest{}, nil, fmt.Errorf("Could not read uploaded image")
		}
		contentType, detectErr := detectImageContentType(file)
		closeErr := file.Close()
		if detectErr != nil {
			return createPostRequest{}, nil, detectErr
		}
		if closeErr != nil {
			return createPostRequest{}, nil, fmt.Errorf("Could not read uploaded image")
		}
		files = append(files, postImageFile{header: header, contentType: contentType})
	}

	return req, files, nil
}

func multipartValue(form *multipart.Form, name string) (string, error) {
	values := form.Value[name]
	if len(values) > 1 {
		return "", fmt.Errorf("Field %s must only be provided once", name)
	}
	if len(values) == 0 {
		return "", nil
	}
	return values[0], nil
}

func detectImageContentType(file multipart.File) (string, error) {
	header := make([]byte, 12)
	count, readErr := io.ReadFull(file, header)
	if readErr != nil && readErr != io.ErrUnexpectedEOF && readErr != io.EOF {
		return "", fmt.Errorf("Could not read uploaded image")
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return "", fmt.Errorf("Could not read uploaded image")
	}

	header = header[:count]
	switch {
	case bytes.HasPrefix(header, []byte{0xff, 0xd8, 0xff}):
		return "image/jpeg", nil
	case bytes.HasPrefix(header, []byte{0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a}):
		return "image/png", nil
	case len(header) >= 12 &&
		string(header[:4]) == "RIFF" &&
		string(header[8:12]) == "WEBP":
		return "image/webp", nil
	default:
		return "", fmt.Errorf("Only JPEG, PNG, and WebP images are supported")
	}
}

func validateCreatePostRequest(req *createPostRequest) string {
	req.Title = strings.TrimSpace(req.Title)
	req.Content = strings.TrimSpace(req.Content)
	req.PostType = strings.TrimSpace(req.PostType)
	req.Location = strings.TrimSpace(req.Location)
	req.ContactPhone = strings.TrimSpace(req.ContactPhone)

	if req.CategoryID != nil && *req.CategoryID <= 0 {
		return "category_id must be greater than zero"
	}

	if req.Title == "" || utf8.RuneCountInString(req.Title) > 200 {
		return "Title must be between 1 and 200 characters"
	}

	if req.Content == "" || utf8.RuneCountInString(req.Content) > maxPostContentLength {
		return "Content must be between 1 and 10000 characters"
	}

	validTypes := map[string]bool{
		"general":     true,
		"lost_found":  true,
		"marketplace": true,
		"to_let":      true,
		"giveaway":    true,
		"service":     true,
	}

	if !validTypes[req.PostType] {
		return "Invalid post_type"
	}

	if req.Price != nil && (*req.Price < 0 || math.IsNaN(*req.Price) || math.IsInf(*req.Price, 0)) {
		if math.IsNaN(*req.Price) || math.IsInf(*req.Price, 0) {
			return "Please enter a valid price"
		}
		return "Price cannot be negative"
	}

	req.ContactPhone = strings.NewReplacer(" ", "", "-", "").Replace(req.ContactPhone)

	if req.ContactPhone != "" && !phonePattern.MatchString(req.ContactPhone) {
		return "Enter a valid Bangladeshi mobile number, for example 01XXXXXXXXX"
	}

	return ""
}

func createPostRecord(w http.ResponseWriter, r *http.Request, db postCreator, userID int64, req createPostRequest) {
	var postID int64
	var createdAt interface{}

	err := db.QueryRow(r.Context(), `
			INSERT INTO posts (
				user_id, category_id, post_type,
				title, content, price, location, contact_phone
			)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
			RETURNING id, created_at
		`,
		userID,
		req.CategoryID,
		req.PostType,
		req.Title,
		req.Content,
		req.Price,
		req.Location,
		req.ContactPhone,
	).Scan(&postID, &createdAt)

	if err != nil {
		writeError(w, http.StatusInternalServerError, "Could not create post")
		return
	}

	writeJSON(w, http.StatusCreated, map[string]interface{}{
		"message":    "Post created successfully",
		"post_id":    postID,
		"created_at": createdAt,
	})
}

func createPostWithImages(
	w http.ResponseWriter,
	r *http.Request,
	options CreatePostOptions,
	userID int64,
	req createPostRequest,
	files []postImageFile,
) {
	tx, err := options.BeginTransaction(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Could not create post")
		return
	}

	var postID int64
	var createdAt interface{}
	err = tx.QueryRow(r.Context(), `
		INSERT INTO posts (
			user_id, category_id, post_type,
			title, content, price, location, contact_phone
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, created_at
	`,
		userID,
		req.CategoryID,
		req.PostType,
		req.Title,
		req.Content,
		req.Price,
		req.Location,
		req.ContactPhone,
	).Scan(&postID, &createdAt)
	if err != nil {
		if rollbackErr := rollbackPostTransaction(tx); rollbackErr != nil {
			log.Printf("Could not roll back failed post creation: %v", rollbackErr)
		}
		writeError(w, http.StatusInternalServerError, "Could not create post")
		return
	}

	uploaded := make([]images.Asset, 0, len(files))
	for _, upload := range files {
		file, openErr := upload.header.Open()
		if openErr != nil {
			writeImageCreationFailure(w, tx, options.ImageStorage, uploaded, postID, http.StatusBadRequest)
			return
		}

		asset, uploadErr := options.ImageStorage.Upload(
			r.Context(),
			fmt.Sprintf("connectsust/posts/%d", postID),
			upload.contentType,
			file,
		)
		closeErr := file.Close()
		if asset.PublicID != "" {
			uploaded = append(uploaded, asset)
		}
		if uploadErr == nil && (asset.URL == "" || asset.PublicID == "") {
			uploadErr = fmt.Errorf("Cloudinary returned incomplete image metadata")
		}
		if uploadErr != nil || closeErr != nil {
			if uploadErr != nil {
				log.Printf("Could not upload image for post %d: %v", postID, uploadErr)
			}
			if closeErr != nil {
				log.Printf("Could not close uploaded image for post %d: %v", postID, closeErr)
			}
			writeImageCreationFailure(w, tx, options.ImageStorage, uploaded, postID, http.StatusBadGateway)
			return
		}

		if _, err := tx.Exec(r.Context(), `
			INSERT INTO post_images (post_id, image_url)
			VALUES ($1, $2)
		`, postID, asset.URL); err != nil {
			writeImageCreationFailure(w, tx, options.ImageStorage, uploaded, postID, http.StatusInternalServerError)
			return
		}
	}

	if err := tx.Commit(r.Context()); err != nil {
		rollbackErr := rollbackPostTransaction(tx)
		cleanupErr := cleanupUploadedImages(options.ImageStorage, uploaded)
		if rollbackErr != nil || cleanupErr != nil {
			log.Printf(
				"Could not fully clean up failed post %d (rollback: %v, Cloudinary: %v)",
				postID,
				rollbackErr,
				cleanupErr,
			)
		}
		writeError(w, http.StatusInternalServerError, "Could not create post")
		return
	}

	writeJSON(w, http.StatusCreated, map[string]interface{}{
		"message":    "Post created successfully",
		"post_id":    postID,
		"created_at": createdAt,
	})
}

func writeImageCreationFailure(
	w http.ResponseWriter,
	tx PostTransaction,
	storage images.Storage,
	uploaded []images.Asset,
	postID int64,
	status int,
) {
	rollbackErr := rollbackPostTransaction(tx)
	cleanupErr := cleanupUploadedImages(storage, uploaded)
	if rollbackErr != nil || cleanupErr != nil {
		log.Printf(
			"Could not fully clean up failed post %d (rollback: %v, Cloudinary: %v)",
			postID,
			rollbackErr,
			cleanupErr,
		)
		writeError(w, status, "Post image upload failed and cleanup could not be confirmed. Please contact support.")
		return
	}

	if status == http.StatusBadRequest {
		writeError(w, status, "Could not read uploaded image")
		return
	}
	if status == http.StatusBadGateway {
		writeError(w, status, "Could not upload post images. Please try again.")
		return
	}
	writeError(w, status, "Could not save post images")
}

func rollbackPostTransaction(tx PostTransaction) error {
	if err := tx.Rollback(context.Background()); err != nil && !errors.Is(err, pgx.ErrTxClosed) {
		return err
	}
	return nil
}

func cleanupUploadedImages(storage images.Storage, uploaded []images.Asset) error {
	if storage == nil || len(uploaded) == 0 {
		return nil
	}

	var cleanupErrors []error
	ctx, cancel := context.WithTimeout(context.Background(), 110*time.Second)
	defer cancel()
	for index := len(uploaded) - 1; index >= 0; index-- {
		if uploaded[index].PublicID == "" {
			continue
		}
		if err := storage.Delete(ctx, uploaded[index].PublicID); err != nil {
			cleanupErrors = append(cleanupErrors, err)
		}
	}
	return errors.Join(cleanupErrors...)
}
