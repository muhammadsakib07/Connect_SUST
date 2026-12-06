package middleware

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"project250/backend/internal/email"

	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5"
)

func RequireRole(requiredRole string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			user, ok := UserFromContext(r.Context())

			if !ok {
				http.Error(w, "Unauthorized", http.StatusUnauthorized)
				return
			}

			if user.Role != requiredRole {
				http.Error(w, "Forbidden: insufficient permissions", http.StatusForbidden)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

type contextKey string

const userKey contextKey = "user"

type Claims struct {
	Username string `json:"username"`
	Role     string `json:"role"`
	jwt.RegisteredClaims
}

type AuthUser struct {
	ID       string
	Username string
	Role     string
}

type authDatabase interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}

func RequireAuth(secret string, db authDatabase, adminEmail string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			parts := strings.SplitN(authHeader, " ", 2)

			if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
				http.Error(w, "Missing or invalid authorization header", http.StatusUnauthorized)
				return
			}

			token, err := jwt.ParseWithClaims(
				parts[1],
				&Claims{},
				func(token *jwt.Token) (interface{}, error) {
					if token.Method != jwt.SigningMethodHS256 {
						return nil, jwt.ErrSignatureInvalid
					}
					return []byte(secret), nil
				},
				jwt.WithIssuer("ConnectSUST"),
				jwt.WithExpirationRequired(),
			)

			if err != nil || !token.Valid {
				http.Error(w, "Invalid or expired token", http.StatusUnauthorized)
				return
			}

			claims, ok := token.Claims.(*Claims)
			if !ok || claims.Subject == "" {
				http.Error(w, "Invalid token claims", http.StatusUnauthorized)
				return
			}

			userID, err := strconv.ParseInt(claims.Subject, 10, 64)
			if err != nil || userID < 1 {
				http.Error(w, "Invalid token claims", http.StatusUnauthorized)
				return
			}

			var (
				isVerified   bool
				emailAddress string
				role         string
			)
			err = db.QueryRow(r.Context(), `
				SELECT is_verified, email, role
				FROM users
				WHERE id = $1
			`, userID).Scan(&isVerified, &emailAddress, &role)
			if errors.Is(err, pgx.ErrNoRows) {
				http.Error(w, "Invalid or expired token", http.StatusUnauthorized)
				return
			}
			if err != nil {
				http.Error(w, "Authentication failed", http.StatusInternalServerError)
				return
			}
			isStudentEmail := email.IsSUSTAddress(email.NormalizeSUSTAddress(emailAddress))
			isConfiguredAdmin := email.IsConfiguredGmailAddress(emailAddress, adminEmail) &&
				role == "admin"
			if !isVerified || (!isStudentEmail && !isConfiguredAdmin) {
				http.Error(w, "Email verification is required", http.StatusUnauthorized)
				return
			}

			user := AuthUser{
				ID:       claims.Subject,
				Username: claims.Username,
				Role:     role,
			}

			ctx := context.WithValue(r.Context(), userKey, user)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func UserFromContext(ctx context.Context) (AuthUser, bool) {
	user, ok := ctx.Value(userKey).(AuthUser)
	return user, ok
}
