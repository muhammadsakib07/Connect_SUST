
package handlers


import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/mail"
	"regexp"
	"strings"
	"time"
	"strconv"

	"github.com/jackc/pgx/v5"
    "github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

type loginRequest struct {
    Identifier string `json:"identifier"`
    Password   string `json:"password"`
}

type loginClaims struct {
    Username string `json:"username"`
    Role     string `json:"role"`
    jwt.RegisteredClaims
}

func Login(db *pgxpool.Pool, jwtSecret string) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        var req loginRequest

        decoder := json.NewDecoder(r.Body)
        decoder.DisallowUnknownFields()

        if err := decoder.Decode(&req); err != nil {
            writeError(w, http.StatusBadRequest, "Invalid request")
            return
        }

        req.Identifier = strings.ToLower(strings.TrimSpace(req.Identifier))

        if req.Identifier == "" || req.Password == "" {
            writeError(w, http.StatusBadRequest, "Username/email and password are required")
            return
        }

        var (
            id           int64
            username     string
            passwordHash string
            role         string
        )

        err := db.QueryRow(r.Context(), `
            SELECT id, username, password_hash, role
            FROM users
            WHERE username = $1 OR email = $1
        `, req.Identifier).Scan(
            &id, &username, &passwordHash, &role,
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

        if len(jwtSecret) < 32 {
            writeError(w, http.StatusInternalServerError, "Authentication is not configured")
            return
        }

        now := time.Now()

        claims := loginClaims{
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

type errorResponse struct {
	Error string `json:"error"`
}

func Register(db *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

		var req registerRequest

		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()

		if err := decoder.Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "Invalid JSON request")
			return
		}

		if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
			writeError(w, http.StatusBadRequest, "Request must contain only one JSON object")
			return
		}

		req.FullName = strings.TrimSpace(req.FullName)
		req.Username = strings.ToLower(strings.TrimSpace(req.Username))
		req.Email = strings.ToLower(strings.TrimSpace(req.Email))

		if len(req.FullName) < 2 || len(req.FullName) > 100 {
			writeError(w, http.StatusBadRequest, "Full name must be between 2 and 100 characters")
			return
		}

		usernamePattern := regexp.MustCompile(`^[a-z0-9_]{3,30}$`)
		if !usernamePattern.MatchString(req.Username) {
			writeError(w, http.StatusBadRequest, "Username must contain 3-30 lowercase letters, numbers or underscores")
			return
		}

		email, err := mail.ParseAddress(req.Email)
		if err != nil || email.Address != req.Email || len(req.Email) > 255 {
			writeError(w, http.StatusBadRequest, "Enter a valid email address")
			return
		}

		if len(req.Password) < 8 || len(req.Password) > 72 {
			writeError(w, http.StatusBadRequest, "Password must be between 8 and 72 bytes")
			return
		}

		passwordHash, err := bcrypt.GenerateFromPassword(
			[]byte(req.Password),
			bcrypt.DefaultCost,
		)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "Could not process password")
			return
		}

		var user registerResponse

		err = db.QueryRow(r.Context(), `
			INSERT INTO users (full_name, username, email, password_hash)
			VALUES ($1, $2, $3, $4)
			RETURNING id, full_name, username, email, created_at
		`,
			req.FullName,
			req.Username,
			req.Email,
			string(passwordHash),
		).Scan(
			&user.ID,
			&user.FullName,
			&user.Username,
			&user.Email,
			&user.CreatedAt,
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

		writeJSON(w, http.StatusCreated, user)
	}
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, errorResponse{Error: message})
}
