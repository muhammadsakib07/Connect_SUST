package middleware

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5"
)

const authTestSecret = "test-secret-with-at-least-thirty-two-characters"
const authTestAdminEmail = "connectsust.admin@gmail.com"

type accountRow struct {
	verified bool
	email    string
	role     string
	err      error
}

func (row accountRow) Scan(dest ...any) error {
	if row.err != nil {
		return row.err
	}
	*dest[0].(*bool) = row.verified
	*dest[1].(*string) = row.email
	*dest[2].(*string) = row.role
	return nil
}

type accountDB struct {
	row pgx.Row
}

func (db accountDB) QueryRow(context.Context, string, ...any) pgx.Row {
	return db.row
}

func TestRequireAuthChecksCurrentVerifiedSUSTAccount(t *testing.T) {
	tests := []struct {
		name       string
		row        pgx.Row
		wantStatus int
	}{
		{
			name:       "verified SUST account",
			row:        accountRow{verified: true, email: "student@student.sust.edu", role: "student"},
			wantStatus: http.StatusNoContent,
		},
		{
			name:       "unverified SUST account",
			row:        accountRow{verified: false, email: "student@student.sust.edu", role: "student"},
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:       "verified non-SUST account",
			row:        accountRow{verified: true, email: "student@gmail.com", role: "student"},
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:       "verified configured Gmail admin",
			row:        accountRow{verified: true, email: authTestAdminEmail, role: "admin"},
			wantStatus: http.StatusNoContent,
		},
		{
			name:       "configured Gmail with student role",
			row:        accountRow{verified: true, email: authTestAdminEmail, role: "student"},
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:       "unverified configured Gmail admin",
			row:        accountRow{verified: false, email: authTestAdminEmail, role: "admin"},
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:       "different Gmail admin",
			row:        accountRow{verified: true, email: "other@gmail.com", role: "admin"},
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:       "deleted account",
			row:        accountRow{err: pgx.ErrNoRows},
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:       "database failure",
			row:        accountRow{err: errors.New("database unavailable")},
			wantStatus: http.StatusInternalServerError,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			now := time.Now()
			token := jwt.NewWithClaims(jwt.SigningMethodHS256, &Claims{
				Username: "student_1",
				Role:     "student",
				RegisteredClaims: jwt.RegisteredClaims{
					Subject:   "7",
					Issuer:    "ConnectSUST",
					IssuedAt:  jwt.NewNumericDate(now),
					ExpiresAt: jwt.NewNumericDate(now.Add(time.Hour)),
				},
			})
			tokenString, err := token.SignedString([]byte(authTestSecret))
			if err != nil {
				t.Fatal(err)
			}

			nextCalled := false
			next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				nextCalled = true
				w.WriteHeader(http.StatusNoContent)
			})
			handler := RequireAuth(authTestSecret, accountDB{row: test.row}, authTestAdminEmail)(next)
			req := httptest.NewRequest(http.MethodGet, "/protected", nil)
			req.Header.Set("Authorization", "Bearer "+tokenString)
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)

			if rec.Code != test.wantStatus {
				t.Fatalf("got status %d, want %d: %s", rec.Code, test.wantStatus, strings.TrimSpace(rec.Body.String()))
			}
			if nextCalled != (test.wantStatus == http.StatusNoContent) {
				t.Fatalf("next handler called = %t, want %t", nextCalled, test.wantStatus == http.StatusNoContent)
			}
		})
	}
}

func TestRequireRoleUsesCurrentDatabaseRole(t *testing.T) {
	now := time.Now()
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, &Claims{
		Username: "student_1",
		Role:     "admin",
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   "7",
			Issuer:    "ConnectSUST",
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(time.Hour)),
		},
	})
	tokenString, err := token.SignedString([]byte(authTestSecret))
	if err != nil {
		t.Fatal(err)
	}

	handler := RequireAuth(authTestSecret, accountDB{
		row: accountRow{verified: true, email: "student@student.sust.edu", role: "student"},
	}, authTestAdminEmail)(RequireRole("admin")(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})))
	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/overview", nil)
	req.Header.Set("Authorization", "Bearer "+tokenString)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("got status %d, want %d", rec.Code, http.StatusForbidden)
	}
}

func TestRequireAuthRejectsStaleConfiguredAdminSessionAfterRoleChange(t *testing.T) {
	now := time.Now()
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, &Claims{
		Username: "connectsust_admin",
		Role:     "admin",
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   "7",
			Issuer:    "ConnectSUST",
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(time.Hour)),
		},
	})
	tokenString, err := token.SignedString([]byte(authTestSecret))
	if err != nil {
		t.Fatal(err)
	}

	handler := RequireAuth(authTestSecret, accountDB{
		row: accountRow{verified: true, email: authTestAdminEmail, role: "student"},
	}, authTestAdminEmail)(RequireRole("admin")(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})))
	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/overview", nil)
	req.Header.Set("Authorization", "Bearer "+tokenString)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("got status %d, want %d", rec.Code, http.StatusUnauthorized)
	}
}
