package handlers

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"math/big"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"project250/backend/internal/email"
	"project250/backend/internal/middleware"

	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"golang.org/x/crypto/bcrypt"
)

const (
	verificationLifetime = 5 * time.Minute
	verificationResend   = time.Minute
	maxVerificationTries = 5
)

type authDatabase interface {
	QueryRow(context.Context, string, ...any) pgx.Row
	Exec(context.Context, string, ...any) (pgconn.CommandTag, error)
}

type loginRequest struct {
	Identifier string `json:"identifier"`
	Password   string `json:"password"`
}

func Login(db authDatabase, jwtSecret, adminEmail string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req loginRequest
		if err := decodeSingleJSON(r, &req); err != nil {
			writeError(w, http.StatusBadRequest, "Invalid request")
			return
		}

		req.Identifier = strings.ToLower(strings.TrimSpace(req.Identifier))
		if req.Identifier == "" || req.Password == "" {
			writeError(w, http.StatusBadRequest, "Username/email and password are required")
			return
		}
		if strings.Contains(req.Identifier, "@") &&
			!isSUSTEmail(req.Identifier) &&
			!email.IsConfiguredGmailAddress(req.Identifier, adminEmail) {
			writeError(w, http.StatusBadRequest, "Use a valid @student.sust.edu email address or the configured admin email")
			return
		}

		var (
			id           int64
			username     string
			emailAddress string
			passwordHash string
			role         string
			isVerified   bool
		)

		err := db.QueryRow(r.Context(), `
            SELECT id, username, email, password_hash, role, is_verified
            FROM users
            WHERE username = $1 OR lower(btrim(email)) = $1
        `, req.Identifier).Scan(
			&id, &username, &emailAddress, &passwordHash, &role, &isVerified,
		)

		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				writeError(w, http.StatusUnauthorized, "Invalid credentials")
				return
			}

			writeError(w, http.StatusInternalServerError, "Login failed")
			return
		}

		if err := bcrypt.CompareHashAndPassword(
			[]byte(passwordHash),
			[]byte(req.Password),
		); err != nil {
			writeError(w, http.StatusUnauthorized, "Invalid credentials")
			return
		}

		isStudentEmail := isSUSTEmail(normalizeSUSTEmail(emailAddress))
		isConfiguredAdmin := email.IsConfiguredGmailAddress(emailAddress, adminEmail) &&
			role == "admin" &&
			email.IsConfiguredGmailAddress(req.Identifier, adminEmail)
		if !isVerified || (!isStudentEmail && !isConfiguredAdmin) {
			writeError(w, http.StatusForbidden, "Email verification is required before logging in")
			return
		}

		if len(jwtSecret) < 32 {
			writeError(w, http.StatusInternalServerError, "Authentication is not configured")
			return
		}

		now := time.Now()
		claims := middleware.Claims{
			Username: username,
			Role:     role,
			RegisteredClaims: jwt.RegisteredClaims{
				Subject:   strconv.FormatInt(id, 10),
				Issuer:    "ConnectSUST",
				IssuedAt:  jwt.NewNumericDate(now),
				ExpiresAt: jwt.NewNumericDate(now.Add(24 * time.Hour)),
			},
		}

		token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
		tokenString, err := token.SignedString([]byte(jwtSecret))
		if err != nil {
			writeError(w, http.StatusInternalServerError, "Could not generate token")
			return
		}

		writeJSON(w, http.StatusOK, map[string]interface{}{
			"access_token": tokenString,
			"token_type":   "Bearer",
			"expires_in":   86400,
			"user": map[string]interface{}{
				"id":       id,
				"username": username,
				"role":     role,
			},
		})
	}
}

type registerRequest struct {
	FullName string `json:"full_name"`
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type registerResponse struct {
	ID        int64     `json:"id"`
	FullName  string    `json:"full_name"`
	Username  string    `json:"username"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
}

func Register(db authDatabase, mailer email.OTPMailer) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

		var req registerRequest
		if err := decodeSingleJSON(r, &req); err != nil {
			writeError(w, http.StatusBadRequest, "Invalid JSON request")
			return
		}

		req.FullName = strings.TrimSpace(req.FullName)
		req.Username = strings.ToLower(strings.TrimSpace(req.Username))
		req.Email = normalizeSUSTEmail(req.Email)

		if utf8.RuneCountInString(req.FullName) < 2 || utf8.RuneCountInString(req.FullName) > 100 {
			writeError(w, http.StatusBadRequest, "Full name must be between 2 and 100 characters")
			return
		}

		usernamePattern := regexp.MustCompile(`^[a-z0-9_]{3,30}$`)
		if !usernamePattern.MatchString(req.Username) {
			writeError(w, http.StatusBadRequest, "Username must contain 3-30 lowercase letters, numbers or underscores")
			return
		}

		if !isSUSTEmail(req.Email) || len(req.Email) > 255 {
			writeError(w, http.StatusBadRequest, "Use a valid @student.sust.edu email address")
			return
		}

		if len(req.Password) < 8 || len(req.Password) > 72 {
			writeError(w, http.StatusBadRequest, "Password must be between 8 and 72 bytes")
			return
		}

		if !emailReady(w, mailer) {
			return
		}

		passwordHash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "Could not process password")
			return
		}

		code, err := generateOTP()
		if err != nil {
			writeError(w, http.StatusInternalServerError, "Could not create verification code")
			return
		}
		otpHash, err := hashOTP(code)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "Could not create verification code")
			return
		}

		var user registerResponse
		err = db.QueryRow(r.Context(), `
			INSERT INTO users (full_name, username, email, password_hash, is_verified)
			VALUES ($1, $2, $3, $4, FALSE)
			RETURNING id, full_name, username, email, created_at
		`, req.FullName, req.Username, req.Email, string(passwordHash)).Scan(
			&user.ID, &user.FullName, &user.Username, &user.Email, &user.CreatedAt,
		)
		if err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == "23505" {
				switch pgErr.ConstraintName {
				case "users_username_key":
					writeError(w, http.StatusConflict, "Username already exists")
				case "users_email_key":
					writeError(w, http.StatusConflict, "Email already registered")
				default:
					writeError(w, http.StatusConflict, "Account already exists")
				}
				return
			}
			writeError(w, http.StatusInternalServerError, "Could not create account")
			return
		}

		now := time.Now()
		_, err = db.Exec(r.Context(), `
			INSERT INTO email_verifications (user_id, otp_hash, expires_at, attempts, last_sent_at)
			VALUES ($1, $2, $3, 0, $4)
		`, user.ID, string(otpHash), now.Add(verificationLifetime), now)
		if err != nil {
			cleanupUnverifiedAccount(db, r.Context(), user.ID)
			writeError(w, http.StatusInternalServerError, "Could not create email verification")
			return
		}

		if err := mailer.SendOTP(r.Context(), req.Email, code); err != nil {
			cleanupUnverifiedAccount(db, r.Context(), user.ID)
			log.Printf("OTP email delivery failed during registration: %v", err)
			writeError(w, http.StatusServiceUnavailable, "Email could not be sent; account registration was not completed")
			return
		}

		writeJSON(w, http.StatusCreated, user)
	}
}

type verifyEmailRequest struct {
	Email string `json:"email"`
	Code  string `json:"code"`
}

func VerifyEmail(db authDatabase) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
		var req verifyEmailRequest
		if err := decodeSingleJSON(r, &req); err != nil {
			writeError(w, http.StatusBadRequest, "Invalid request")
			return
		}
		req.Email = normalizeSUSTEmail(req.Email)
		if !isSUSTEmail(req.Email) || !isSixDigitOTP(req.Code) {
			writeError(w, http.StatusBadRequest, "Invalid or expired verification code")
			return
		}

		var (
			userID   int64
			otpHash  string
			expires  time.Time
			attempts int
			verified bool
		)
		err := db.QueryRow(r.Context(), `
			SELECT u.id, v.otp_hash, v.expires_at, v.attempts, u.is_verified
			FROM users u
			JOIN email_verifications v ON v.user_id = u.id
			WHERE u.email = $1
		`, req.Email).Scan(&userID, &otpHash, &expires, &attempts, &verified)
		if errors.Is(err, pgx.ErrNoRows) {
			writeError(w, http.StatusBadRequest, "Invalid or expired verification code")
			return
		}
		if err != nil {
			writeError(w, http.StatusInternalServerError, "Could not verify email")
			return
		}
		now := time.Now()
		if verified || !now.Before(expires) || attempts >= maxVerificationTries {
			writeError(w, http.StatusBadRequest, "Invalid or expired verification code")
			return
		}

		var attemptCount int
		err = db.QueryRow(r.Context(), `
			UPDATE email_verifications
			SET attempts = attempts + 1
			WHERE user_id = $1 AND otp_hash = $2 AND expires_at > $3 AND attempts < $4
			RETURNING attempts
		`, userID, otpHash, now, maxVerificationTries).Scan(&attemptCount)
		if errors.Is(err, pgx.ErrNoRows) {
			writeError(w, http.StatusBadRequest, "Invalid or expired verification code")
			return
		}
		if err != nil {
			writeError(w, http.StatusInternalServerError, "Could not verify email")
			return
		}

		if !otpMatches(otpHash, req.Code, expires, now, attemptCount) {
			writeError(w, http.StatusBadRequest, "Invalid or expired verification code")
			return
		}

		err = db.QueryRow(r.Context(), `
			WITH consumed AS (
				DELETE FROM email_verifications
				WHERE user_id = $1 AND otp_hash = $2 AND expires_at > $3 AND attempts <= $4
				RETURNING user_id
			)
			UPDATE users
			SET is_verified = TRUE, updated_at = $3
			WHERE id IN (SELECT user_id FROM consumed)
			  AND email = $5
			  AND is_verified = FALSE
			RETURNING id
		`, userID, otpHash, now, maxVerificationTries, req.Email).Scan(&userID)
		if errors.Is(err, pgx.ErrNoRows) {
			writeError(w, http.StatusBadRequest, "Invalid or expired verification code")
			return
		}
		if err != nil {
			writeError(w, http.StatusInternalServerError, "Could not verify email")
			return
		}

		writeJSON(w, http.StatusOK, map[string]string{
			"message": "Email verified. You can now log in.",
		})
	}
}

type resendOTPRequest struct {
	Email string `json:"email"`
}

func ResendOTP(db authDatabase, mailer email.OTPMailer) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
		var req resendOTPRequest
		if err := decodeSingleJSON(r, &req); err != nil {
			writeError(w, http.StatusBadRequest, "Invalid request")
			return
		}
		req.Email = normalizeSUSTEmail(req.Email)
		if !isSUSTEmail(req.Email) {
			writeError(w, http.StatusBadRequest, "Use a valid @student.sust.edu email address")
			return
		}
		if !emailReady(w, mailer) {
			return
		}

		var userID int64
		var isVerified bool
		err := db.QueryRow(r.Context(), `
			SELECT id, is_verified FROM users WHERE email = $1
		`, req.Email).Scan(&userID, &isVerified)
		if errors.Is(err, pgx.ErrNoRows) {
			writeError(w, http.StatusNotFound, "Account not found")
			return
		}
		if err != nil {
			writeError(w, http.StatusInternalServerError, "Could not resend verification code")
			return
		}
		if isVerified {
			writeError(w, http.StatusConflict, "Email is already verified")
			return
		}

		code, err := generateOTP()
		if err != nil {
			writeError(w, http.StatusInternalServerError, "Could not create verification code")
			return
		}
		otpHash, err := hashOTP(code)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "Could not create verification code")
			return
		}

		now := time.Now()
		err = db.QueryRow(r.Context(), `
			INSERT INTO email_verifications (user_id, otp_hash, expires_at, attempts, last_sent_at)
			VALUES ($1, $2, $3, 0, $4)
			ON CONFLICT (user_id) DO UPDATE
			SET otp_hash = EXCLUDED.otp_hash,
			    expires_at = EXCLUDED.expires_at,
			    attempts = 0,
			    last_sent_at = EXCLUDED.last_sent_at
			WHERE email_verifications.last_sent_at <= $4 - INTERVAL '1 minute'
			RETURNING user_id
		`, userID, string(otpHash), now.Add(verificationLifetime), now).Scan(&userID)
		if errors.Is(err, pgx.ErrNoRows) {
			w.Header().Set("Retry-After", strconv.Itoa(int(verificationResend.Seconds())))
			writeError(w, http.StatusTooManyRequests, "Please wait one minute before requesting another code")
			return
		}
		if err != nil {
			writeError(w, http.StatusInternalServerError, "Could not resend verification code")
			return
		}

		if err := mailer.SendOTP(r.Context(), req.Email, code); err != nil {
			log.Printf("OTP email delivery failed during resend: %v", err)
			writeError(w, http.StatusServiceUnavailable, "Email could not be sent; please wait one minute and try again")
			return
		}

		writeJSON(w, http.StatusOK, map[string]string{
			"message": "A new verification code was sent to your SUST email.",
		})
	}
}

type migrateEmailRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Email    string `json:"email"`
}

func MigrateEmail(db authDatabase, mailer email.OTPMailer) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
		var req migrateEmailRequest
		if err := decodeSingleJSON(r, &req); err != nil {
			writeError(w, http.StatusBadRequest, "Invalid request")
			return
		}
		req.Username = strings.ToLower(strings.TrimSpace(req.Username))
		req.Email = normalizeSUSTEmail(req.Email)
		if req.Username == "" || req.Password == "" {
			writeError(w, http.StatusBadRequest, "Username and password are required")
			return
		}
		if !isSUSTEmail(req.Email) || len(req.Email) > 255 {
			writeError(w, http.StatusBadRequest, "Use a valid @student.sust.edu email address")
			return
		}
		if !emailReady(w, mailer) {
			return
		}

		var userID int64
		var passwordHash string
		var isVerified bool
		err := db.QueryRow(r.Context(), `
			SELECT id, password_hash, is_verified FROM users WHERE username = $1
		`, req.Username).Scan(&userID, &passwordHash, &isVerified)
		if errors.Is(err, pgx.ErrNoRows) {
			writeError(w, http.StatusUnauthorized, "Invalid credentials")
			return
		}
		if err != nil {
			writeError(w, http.StatusInternalServerError, "Could not retrieve account")
			return
		}
		if bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(req.Password)) != nil {
			writeError(w, http.StatusUnauthorized, "Invalid credentials")
			return
		}
		if isVerified {
			writeError(w, http.StatusConflict, "Account is already verified")
			return
		}

		var existingID int64
		err = db.QueryRow(r.Context(), `
			SELECT id FROM users WHERE email = $1 AND id <> $2
		`, req.Email, userID).Scan(&existingID)
		if err == nil {
			writeError(w, http.StatusConflict, "Email already registered")
			return
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			writeError(w, http.StatusInternalServerError, "Could not check email address")
			return
		}

		now := time.Now()
		var lastSent time.Time
		err = db.QueryRow(r.Context(), `
			SELECT last_sent_at FROM email_verifications WHERE user_id = $1
		`, userID).Scan(&lastSent)
		if err == nil && now.Before(lastSent.Add(verificationResend)) {
			w.Header().Set("Retry-After", strconv.Itoa(int(time.Until(lastSent.Add(verificationResend)).Seconds())+1))
			writeError(w, http.StatusTooManyRequests, "Please wait before requesting another code")
			return
		}
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			writeError(w, http.StatusInternalServerError, "Could not check verification status")
			return
		}

		code, err := generateOTP()
		if err != nil {
			writeError(w, http.StatusInternalServerError, "Could not create verification code")
			return
		}
		otpHash, err := hashOTP(code)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "Could not create verification code")
			return
		}
		if err := mailer.SendOTP(r.Context(), req.Email, code); err != nil {
			log.Printf("OTP email delivery failed during account migration: %v", err)
			writeError(w, http.StatusServiceUnavailable, "Email could not be sent; account details were not changed")
			return
		}

		err = db.QueryRow(r.Context(), `
			WITH updated AS (
				UPDATE users
				SET email = $1, is_verified = FALSE, updated_at = $2
				WHERE id = $3 AND is_verified = FALSE
				RETURNING id
			)
			INSERT INTO email_verifications (user_id, otp_hash, expires_at, attempts, last_sent_at)
			SELECT id, $4, $5, 0, $2 FROM updated
			ON CONFLICT (user_id) DO UPDATE
			SET otp_hash = EXCLUDED.otp_hash,
			    expires_at = EXCLUDED.expires_at,
			    attempts = 0,
			    last_sent_at = EXCLUDED.last_sent_at
			WHERE email_verifications.last_sent_at <= $2 - INTERVAL '1 minute'
			RETURNING user_id
		`, req.Email, now, userID, string(otpHash), now.Add(verificationLifetime)).Scan(&userID)
		if errors.Is(err, pgx.ErrNoRows) {
			writeError(w, http.StatusTooManyRequests, "Please wait before requesting another code")
			return
		}
		if err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == "23505" {
				writeError(w, http.StatusConflict, "Email already registered")
				return
			}
			writeError(w, http.StatusInternalServerError, "Could not update account email")
			return
		}

		writeJSON(w, http.StatusOK, map[string]string{
			"message": "Verification code sent. Verify the new SUST email before logging in.",
			"email":   req.Email,
		})
	}
}

func normalizeSUSTEmail(value string) string {
	return email.NormalizeSUSTAddress(value)
}

func isSUSTEmail(value string) bool {
	return email.IsSUSTAddress(value)
}

func generateOTP() (string, error) {
	value, err := rand.Int(rand.Reader, big.NewInt(1_000_000))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%06d", value.Int64()), nil
}

func hashOTP(code string) ([]byte, error) {
	return bcrypt.GenerateFromPassword([]byte(code), bcrypt.DefaultCost)
}

func isSixDigitOTP(code string) bool {
	if len(code) != 6 {
		return false
	}
	for _, digit := range code {
		if digit < '0' || digit > '9' {
			return false
		}
	}
	return true
}

func otpMatches(hash, code string, expiresAt, now time.Time, attempts int) bool {
	if !isSixDigitOTP(code) || !now.Before(expiresAt) || attempts > maxVerificationTries {
		return false
	}
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(code)) == nil
}

func decodeSingleJSON(r *http.Request, destination any) error {
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(destination); err != nil {
		return err
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return errors.New("request must contain exactly one JSON object")
	}
	return nil
}

func emailReady(w http.ResponseWriter, mailer email.OTPMailer) bool {
	if err := mailer.Validate(); err != nil {
		writeError(w, http.StatusServiceUnavailable, "Email delivery is not configured or available: "+err.Error())
		return false
	}
	return true
}

func cleanupUnverifiedAccount(db authDatabase, ctx context.Context, userID int64) {
	if _, err := db.Exec(ctx, `DELETE FROM users WHERE id = $1 AND is_verified = FALSE`, userID); err != nil {
		log.Printf("Could not remove incomplete unverified registration")
	}
}
