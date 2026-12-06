package handlers

import (
	"context"
	"errors"
	"fmt"
	"log"
	"mime"
	"mime/multipart"
	"net/http"
	"strconv"
	"strings"
	"time"

	"project250/backend/internal/images"
	"project250/backend/internal/middleware"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func UploadProfileAvatar(db *pgxpool.Pool, storage images.Storage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, ok := authenticatedProfileUserID(w, r)
		if !ok {
			return
		}
		if storage == nil {
			writeError(w, http.StatusServiceUnavailable, "Profile photo uploads are unavailable")
			return
		}

		defer func() {
			if r.MultipartForm != nil {
				_ = r.MultipartForm.RemoveAll()
			}
		}()
		fileHeader, contentType, err := parseProfileAvatarRequest(w, r)
		if err != nil {
			writeProfileAvatarRequestError(w, err)
			return
		}

		tx, err := db.Begin(r.Context())
		if err != nil {
			writeError(w, http.StatusInternalServerError, "Could not update profile photo")
			return
		}

		var oldAvatarURL string
		err = tx.QueryRow(r.Context(), `
			SELECT COALESCE(avatar_url, '')
			FROM users
			WHERE id = $1
			FOR UPDATE
		`, userID).Scan(&oldAvatarURL)
		if err != nil {
			if rollbackErr := rollbackProfileAvatarTransaction(tx, storage, nil); rollbackErr != nil {
				log.Printf("Could not roll back profile photo update: %v", rollbackErr)
			}
			if errors.Is(err, pgx.ErrNoRows) {
				writeError(w, http.StatusNotFound, "Profile not found")
				return
			}
			writeError(w, http.StatusInternalServerError, "Could not update profile photo")
			return
		}

		file, err := fileHeader.Open()
		if err != nil {
			failProfileAvatarUpdate(
				w, tx, storage, nil, http.StatusBadRequest, "Could not read the selected image",
			)
			return
		}
		asset, uploadErr := storage.Upload(
			r.Context(),
			fmt.Sprintf("connectsust/avatars/%d", userID),
			contentType,
			file,
		)
		closeErr := file.Close()
		if uploadErr != nil {
			failProfileAvatarUpdate(
				w, tx, storage, &asset, http.StatusBadGateway, "Could not upload profile photo",
			)
			return
		}
		if closeErr != nil {
			failProfileAvatarUpdate(
				w, tx, storage, &asset, http.StatusInternalServerError, "Could not read the selected image",
			)
			return
		}
		if asset.URL == "" || asset.PublicID == "" {
			failProfileAvatarUpdate(
				w, tx, storage, &asset, http.StatusBadGateway, "Image storage returned an invalid response",
			)
			return
		}

		profile, err := updateProfileAvatar(r.Context(), tx, userID, asset.URL)
		if err != nil {
			failProfileAvatarUpdate(
				w, tx, storage, &asset, http.StatusInternalServerError, "Could not update profile photo",
			)
			return
		}
		if err := tx.Commit(r.Context()); err != nil {
			failProfileAvatarUpdate(
				w, tx, storage, &asset, http.StatusInternalServerError, "Could not update profile photo",
			)
			return
		}

		cleanupPreviousProfileAvatar(storage, oldAvatarURL, userID)
		writeJSON(w, http.StatusOK, profile)
	}
}

func DeleteProfileAvatar(db *pgxpool.Pool, storage images.Storage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, ok := authenticatedProfileUserID(w, r)
		if !ok {
			return
		}
		if storage == nil {
			writeError(w, http.StatusServiceUnavailable, "Profile photo updates are unavailable")
			return
		}

		tx, err := db.Begin(r.Context())
		if err != nil {
			writeError(w, http.StatusInternalServerError, "Could not remove profile photo")
			return
		}

		var oldAvatarURL string
		err = tx.QueryRow(r.Context(), `
			SELECT COALESCE(avatar_url, '')
			FROM users
			WHERE id = $1
			FOR UPDATE
		`, userID).Scan(&oldAvatarURL)
		if err != nil {
			if rollbackErr := rollbackProfileAvatarTransaction(tx, storage, nil); rollbackErr != nil {
				log.Printf("Could not roll back profile photo removal: %v", rollbackErr)
			}
			if errors.Is(err, pgx.ErrNoRows) {
				writeError(w, http.StatusNotFound, "Profile not found")
				return
			}
			writeError(w, http.StatusInternalServerError, "Could not remove profile photo")
			return
		}

		profile, err := updateProfileAvatar(r.Context(), tx, userID, "")
		if err != nil {
			if rollbackErr := rollbackProfileAvatarTransaction(tx, storage, nil); rollbackErr != nil {
				log.Printf("Could not roll back profile photo removal: %v", rollbackErr)
			}
			writeError(w, http.StatusInternalServerError, "Could not remove profile photo")
			return
		}
		if err := tx.Commit(r.Context()); err != nil {
			if rollbackErr := rollbackProfileAvatarTransaction(tx, storage, nil); rollbackErr != nil {
				log.Printf("Could not roll back profile photo removal: %v", rollbackErr)
			}
			writeError(w, http.StatusInternalServerError, "Could not remove profile photo")
			return
		}

		cleanupPreviousProfileAvatar(storage, oldAvatarURL, userID)
		writeJSON(w, http.StatusOK, profile)
	}
}

func authenticatedProfileUserID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "Unauthorized")
		return 0, false
	}

	userID, err := strconv.ParseInt(user.ID, 10, 64)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "Invalid user ID")
		return 0, false
	}
	return userID, true
}

func parseProfileAvatarRequest(w http.ResponseWriter, r *http.Request) (*multipart.FileHeader, string, error) {
	r.Body = http.MaxBytesReader(w, r.Body, images.MaxSingleImageRequestSize)
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != "multipart/form-data" {
		return nil, "", errors.New("Expected a multipart image upload")
	}
	if err := r.ParseMultipartForm(1 << 20); err != nil {
		return nil, "", err
	}
	if len(r.MultipartForm.Value) != 0 || len(r.MultipartForm.File) != 1 {
		return nil, "", errors.New("Select exactly one image")
	}

	files := r.MultipartForm.File["image"]
	if len(files) != 1 {
		return nil, "", errors.New("Select exactly one image")
	}
	fileHeader := files[0]
	if fileHeader.Size <= 0 || fileHeader.Size > images.MaxPostImageSize {
		return nil, "", errors.New("Image must be no larger than 5 MiB")
	}

	file, err := fileHeader.Open()
	if err != nil {
		return nil, "", errors.New("Could not read the selected image")
	}
	contentType, detectErr := detectImageContentType(file)
	closeErr := file.Close()
	if detectErr != nil {
		return nil, "", detectErr
	}
	if closeErr != nil {
		return nil, "", errors.New("Could not read the selected image")
	}
	return fileHeader, contentType, nil
}

func writeProfileAvatarRequestError(w http.ResponseWriter, err error) {
	var maxBytesError *http.MaxBytesError
	if errors.As(err, &maxBytesError) || errors.Is(err, multipart.ErrMessageTooLarge) {
		writeError(w, http.StatusRequestEntityTooLarge, "Image upload is too large")
		return
	}
	writeError(w, http.StatusBadRequest, err.Error())
}

func updateProfileAvatar(
	ctx context.Context,
	tx pgx.Tx,
	userID int64,
	avatarURL string,
) (profileResponse, error) {
	var profile profileResponse
	err := tx.QueryRow(ctx, `
		UPDATE users
		SET avatar_url = $1, updated_at = NOW()
		WHERE id = $2
		RETURNING id, full_name, username, email,
		          COALESCE(bio, ''), COALESCE(avatar_url, ''),
		          role, is_verified
	`, avatarURL, userID).Scan(
		&profile.ID,
		&profile.FullName,
		&profile.Username,
		&profile.Email,
		&profile.Bio,
		&profile.AvatarURL,
		&profile.Role,
		&profile.IsVerified,
	)
	return profile, err
}

func rollbackProfileAvatarTransaction(tx pgx.Tx, storage images.Storage, asset *images.Asset) error {
	var cleanupErrors []error
	if err := tx.Rollback(context.Background()); err != nil && !errors.Is(err, pgx.ErrTxClosed) {
		cleanupErrors = append(cleanupErrors, err)
	}
	if asset != nil && asset.PublicID != "" {
		if err := cleanupUploadedImages(storage, []images.Asset{*asset}); err != nil {
			cleanupErrors = append(cleanupErrors, err)
		}
	}
	return errors.Join(cleanupErrors...)
}

func failProfileAvatarUpdate(
	w http.ResponseWriter,
	tx pgx.Tx,
	storage images.Storage,
	asset *images.Asset,
	status int,
	message string,
) {
	if err := rollbackProfileAvatarTransaction(tx, storage, asset); err != nil {
		log.Printf("Could not fully clean up failed profile photo update: %v", err)
		writeError(
			w,
			status,
			"Profile photo update failed and image cleanup could not be confirmed. Please contact support.",
		)
		return
	}
	writeError(w, status, message)
}

func cleanupPreviousProfileAvatar(storage images.Storage, avatarURL string, userID int64) {
	if avatarURL == "" {
		return
	}
	resolver, ok := storage.(images.AssetURLResolver)
	if !ok {
		return
	}
	publicID, ok := resolver.PublicIDFromURL(avatarURL)
	if !ok || !strings.HasPrefix(publicID, fmt.Sprintf("connectsust/avatars/%d/", userID)) {
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 110*time.Second)
	defer cancel()
	if err := storage.Delete(ctx, publicID); err != nil {
		log.Printf("Could not remove replaced profile photo for user %d: %v", userID, err)
	}
}
