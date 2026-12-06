package handlers

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"project250/backend/internal/email"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"golang.org/x/crypto/bcrypt"
)

type authRow struct {
	values []any
	err    error
}

func (r authRow) Scan(dest ...any) error {
	if r.err != nil {
		return r.err
	}
	if len(dest) != len(r.values) {
		return errors.New("unexpected scan destination count")
	}
	for i := range dest {
		value := reflect.ValueOf(dest[i])
		if value.Kind() != reflect.Ptr || !value.Elem().CanSet() {
			return errors.New("invalid scan destination")
		}
		source := reflect.ValueOf(r.values[i])
		if !source.IsValid() || !source.Type().AssignableTo(value.Elem().Type()) {
			return errors.New("unexpected scan value")
		}
		value.Elem().Set(source)
	}
	return nil
}

type authDBStub struct {
	queryRow func(string, ...any) pgx.Row
	exec     func(string, ...any) (pgconn.CommandTag, error)
}

func (db authDBStub) QueryRow(_ context.Context, query string, args ...any) pgx.Row {
	if db.queryRow == nil {
		return authRow{err: errors.New("unexpected query")}
	}
	return db.queryRow(query, args...)
}

func (db authDBStub) Exec(_ context.Context, query string, args ...any) (pgconn.CommandTag, error) {
	if db.exec == nil {
		return pgconn.NewCommandTag("DELETE 0"), nil
	}
	return db.exec(query, args...)
}

type otpMailerStub struct {
	validateErr error
	sendErr     error
	sentCode    string
}

func (m *otpMailerStub) Validate() error {
	return m.validateErr
}

func (m *otpMailerStub) SendOTP(_ context.Context, _, code string) error {
	m.sentCode = code
	return m.sendErr
}

var _ email.OTPMailer = (*otpMailerStub)(nil)

const testAdminEmail = "connectsust.admin@gmail.com"

func TestSUSTEmailValidationRequiresExactDomain(t *testing.T) {
	tests := []struct {
		email string
		valid bool
	}{
		{"student@student.sust.edu", true},
		{" Student@Student.SUST.EDU ", true},
		{"student@student.sust.edu.example", false},
		{"student@notstudent.sust.edu", false},
		{"student@sust.edu", false},
		{"student@@student.sust.edu", false},
		{"Name <student@student.sust.edu>", false},
		{"@student.sust.edu", false},
	}

	for _, test := range tests {
		t.Run(test.email, func(t *testing.T) {
			normalized := normalizeSUSTEmail(test.email)
			if got := isSUSTEmail(normalized); got != test.valid {
				t.Fatalf("isSUSTEmail(%q) = %t, want %t", normalized, got, test.valid)
			}
		})
	}
}

func TestOTPValidationRejectsExpiredIncorrectAndUsedCodes(t *testing.T) {
	now := time.Now()
	hash, err := hashOTP("123456")
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name     string
		code     string
		expires  time.Time
		attempts int
		valid    bool
	}{
		{"correct code", "123456", now.Add(time.Minute), 1, true},
		{"incorrect code", "123457", now.Add(time.Minute), 1, false},
		{"expired code", "123456", now.Add(-time.Second), 1, false},
		{"used code", "123456", now.Add(time.Minute), maxVerificationTries + 1, false},
		{"malformed code", "12345x", now.Add(time.Minute), 1, false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := otpMatches(string(hash), test.code, test.expires, now, test.attempts); got != test.valid {
				t.Fatalf("otpMatches() = %t, want %t", got, test.valid)
			}
		})
	}
}

func TestVerifyEmailMarksAccountVerifiedAndDoesNotReturnOTP(t *testing.T) {
	hash, err := hashOTP("004219")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	var queryCount int
	db := authDBStub{
		queryRow: func(query string, _ ...any) pgx.Row {
			queryCount++
			switch {
			case strings.Contains(query, "JOIN email_verifications"):
				return authRow{values: []any{int64(7), string(hash), now.Add(time.Minute), 0, false}}
			case strings.Contains(query, "UPDATE email_verifications"):
				return authRow{values: []any{1}}
			case strings.Contains(query, "WITH consumed AS"):
				return authRow{values: []any{int64(7)}}
			default:
				return authRow{err: errors.New("unexpected query")}
			}
		},
	}

	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/verify-email",
		strings.NewReader(`{"email":"student@student.sust.edu","code":"004219"}`))
	rec := httptest.NewRecorder()
	VerifyEmail(db).ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("got status %d, want %d: %s", rec.Code, http.StatusOK, rec.Body.String())
	}
	if queryCount != 3 {
		t.Fatalf("verification queries = %d, want 3", queryCount)
	}
	if strings.Contains(rec.Body.String(), "004219") {
		t.Fatal("verification response exposed the OTP")
	}
}

func TestVerifyEmailRejectsIncorrectOTP(t *testing.T) {
	hash, err := hashOTP("123456")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	var queryCount int
	db := authDBStub{
		queryRow: func(query string, _ ...any) pgx.Row {
			queryCount++
			switch {
			case strings.Contains(query, "JOIN email_verifications"):
				return authRow{values: []any{int64(7), string(hash), now.Add(time.Minute), 0, false}}
			case strings.Contains(query, "UPDATE email_verifications"):
				return authRow{values: []any{1}}
			default:
				return authRow{err: errors.New("OTP should not be consumed")}
			}
		},
	}

	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/verify-email",
		strings.NewReader(`{"email":"student@student.sust.edu","code":"123457"}`))
	rec := httptest.NewRecorder()
	VerifyEmail(db).ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("got status %d, want %d", rec.Code, http.StatusBadRequest)
	}
	if queryCount != 2 {
		t.Fatalf("verification queries = %d, want 2", queryCount)
	}
}

func TestRegisterRejectsNonSUSTDomainBeforeDatabaseOrEmail(t *testing.T) {
	dbCalled := false
	db := authDBStub{
		queryRow: func(string, ...any) pgx.Row {
			dbCalled = true
			return authRow{err: errors.New("database should not be called")}
		},
	}
	mailer := &otpMailerStub{}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", strings.NewReader(
		`{"full_name":"Student Name","username":"student_1","email":"student@student.sust.edu.example","password":"password123"}`,
	))
	rec := httptest.NewRecorder()
	Register(db, mailer).ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("got status %d, want %d", rec.Code, http.StatusBadRequest)
	}
	if dbCalled || mailer.sentCode != "" {
		t.Fatal("invalid domain reached the database or email sender")
	}
}

func TestRegisterRejectsDuplicateAccount(t *testing.T) {
	db := authDBStub{
		queryRow: func(string, ...any) pgx.Row {
			return authRow{err: &pgconn.PgError{
				Code:           "23505",
				ConstraintName: "users_email_key",
			}}
		},
	}
	mailer := &otpMailerStub{}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", strings.NewReader(
		`{"full_name":"Student Name","username":"student_1","email":"student@student.sust.edu","password":"password123"}`,
	))
	rec := httptest.NewRecorder()
	Register(db, mailer).ServeHTTP(rec, req)

	if rec.Code != http.StatusConflict {
		t.Fatalf("got status %d, want %d: %s", rec.Code, http.StatusConflict, rec.Body.String())
	}
	if mailer.sentCode != "" {
		t.Fatal("duplicate account received an OTP")
	}
}

func TestRegisterRejectsConfiguredAdminGmail(t *testing.T) {
	dbCalled := false
	db := authDBStub{
		queryRow: func(string, ...any) pgx.Row {
			dbCalled = true
			return authRow{err: errors.New("admin Gmail must not register")}
		},
	}
	mailer := &otpMailerStub{}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", strings.NewReader(
		`{"full_name":"Admin Account","username":"connectsust_admin","email":"connectsust.admin@gmail.com","password":"password123"}`,
	))
	rec := httptest.NewRecorder()
	Register(db, mailer).ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("got status %d, want %d: %s", rec.Code, http.StatusBadRequest, rec.Body.String())
	}
	if dbCalled || mailer.sentCode != "" {
		t.Fatal("configured admin Gmail reached the database or email sender")
	}
}

func TestLoginRejectsUnverifiedAccount(t *testing.T) {
	passwordHash, err := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.DefaultCost)
	if err != nil {
		t.Fatal(err)
	}
	db := authDBStub{
		queryRow: func(string, ...any) pgx.Row {
			return authRow{values: []any{
				int64(7),
				"student_1",
				"Student@Student.SUST.EDU",
				string(passwordHash),
				"student",
				false,
			}}
		},
	}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login",
		strings.NewReader(`{"identifier":"student_1","password":"password123"}`))
	rec := httptest.NewRecorder()
	Login(db, "test-secret-with-at-least-thirty-two-characters", testAdminEmail).ServeHTTP(rec, req)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("got status %d, want %d: %s", rec.Code, http.StatusForbidden, rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), "access_token") {
		t.Fatal("unverified account received an access token")
	}
}

func TestLoginRejectsNonSUSTEmailBeforeDatabase(t *testing.T) {
	dbCalled := false
	db := authDBStub{
		queryRow: func(string, ...any) pgx.Row {
			dbCalled = true
			return authRow{err: errors.New("database should not be called")}
		},
	}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login",
		strings.NewReader(`{"identifier":"student@gmail.com","password":"password123"}`))
	rec := httptest.NewRecorder()
	Login(db, "test-secret-with-at-least-thirty-two-characters", testAdminEmail).ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("got status %d, want %d: %s", rec.Code, http.StatusBadRequest, rec.Body.String())
	}
	if dbCalled || strings.Contains(rec.Body.String(), "access_token") {
		t.Fatal("non-SUST email reached the database or received an access token")
	}
}

func TestLoginRejectsVerifiedNonSUSTAccountByUsername(t *testing.T) {
	passwordHash, err := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.DefaultCost)
	if err != nil {
		t.Fatal(err)
	}
	db := authDBStub{
		queryRow: func(string, ...any) pgx.Row {
			return authRow{values: []any{
				int64(7),
				"student_1",
				"student@gmail.com",
				string(passwordHash),
				"student",
				true,
			}}
		},
	}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login",
		strings.NewReader(`{"identifier":"student_1","password":"password123"}`))
	rec := httptest.NewRecorder()
	Login(db, "test-secret-with-at-least-thirty-two-characters", testAdminEmail).ServeHTTP(rec, req)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("got status %d, want %d: %s", rec.Code, http.StatusForbidden, rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), "access_token") {
		t.Fatal("verified non-SUST account received an access token")
	}
}

func TestLoginAllowsVerifiedSUSTAccount(t *testing.T) {
	passwordHash, err := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.DefaultCost)
	if err != nil {
		t.Fatal(err)
	}
	db := authDBStub{
		queryRow: func(string, ...any) pgx.Row {
			return authRow{values: []any{
				int64(7),
				"student_1",
				"Student@Student.SUST.EDU",
				string(passwordHash),
				"student",
				true,
			}}
		},
	}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login",
		strings.NewReader(`{"identifier":"student@student.sust.edu","password":"password123"}`))
	rec := httptest.NewRecorder()
	Login(db, "test-secret-with-at-least-thirty-two-characters", testAdminEmail).ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("got status %d, want %d: %s", rec.Code, http.StatusOK, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"access_token"`) {
		t.Fatal("verified SUST account did not receive an access token")
	}
	if strings.Contains(rec.Body.String(), "password123") {
		t.Fatal("login response exposed the password")
	}
}

func TestLoginAllowsVerifiedConfiguredGmailAdmin(t *testing.T) {
	passwordHash, err := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.DefaultCost)
	if err != nil {
		t.Fatal(err)
	}
	db := authDBStub{
		queryRow: func(string, ...any) pgx.Row {
			return authRow{values: []any{
				int64(7),
				"connectsust_admin",
				testAdminEmail,
				string(passwordHash),
				"admin",
				true,
			}}
		},
	}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login",
		strings.NewReader(`{"identifier":" ConnectSUST.Admin@Gmail.Com ","password":"password123"}`))
	rec := httptest.NewRecorder()
	Login(db, "test-secret-with-at-least-thirty-two-characters", " ConnectSUST.Admin@Gmail.Com ").ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("got status %d, want %d: %s", rec.Code, http.StatusOK, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"access_token"`) {
		t.Fatal("verified configured Gmail admin did not receive an access token")
	}
}

func TestLoginRequiresConfiguredAdminEmailInsteadOfUsername(t *testing.T) {
	passwordHash, err := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.DefaultCost)
	if err != nil {
		t.Fatal(err)
	}
	db := authDBStub{
		queryRow: func(string, ...any) pgx.Row {
			return authRow{values: []any{
				int64(7),
				"connectsust_admin",
				testAdminEmail,
				string(passwordHash),
				"admin",
				true,
			}}
		},
	}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login",
		strings.NewReader(`{"identifier":"connectsust_admin","password":"password123"}`))
	rec := httptest.NewRecorder()
	Login(db, "test-secret-with-at-least-thirty-two-characters", testAdminEmail).ServeHTTP(rec, req)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("got status %d, want %d: %s", rec.Code, http.StatusForbidden, rec.Body.String())
	}
}

func TestLoginRejectsConfiguredGmailWithoutAdminAccountState(t *testing.T) {
	passwordHash, err := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.DefaultCost)
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name     string
		role     string
		verified bool
	}{
		{name: "student role", role: "student", verified: true},
		{name: "unverified admin", role: "admin", verified: false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			db := authDBStub{
				queryRow: func(string, ...any) pgx.Row {
					return authRow{values: []any{
						int64(7),
						"connectsust_admin",
						testAdminEmail,
						string(passwordHash),
						test.role,
						test.verified,
					}}
				},
			}
			req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login",
				strings.NewReader(`{"identifier":"connectsust.admin@gmail.com","password":"password123"}`))
			rec := httptest.NewRecorder()
			Login(db, "test-secret-with-at-least-thirty-two-characters", testAdminEmail).ServeHTTP(rec, req)

			if rec.Code != http.StatusForbidden {
				t.Fatalf("got status %d, want %d: %s", rec.Code, http.StatusForbidden, rec.Body.String())
			}
			if strings.Contains(rec.Body.String(), `"access_token"`) {
				t.Fatal("ineligible configured Gmail account received an access token")
			}
		})
	}
}

func TestLoginRejectsOtherGmailEvenWhenAdminEmailIsConfigured(t *testing.T) {
	dbCalled := false
	db := authDBStub{
		queryRow: func(string, ...any) pgx.Row {
			dbCalled = true
			return authRow{err: errors.New("unconfigured Gmail must not reach the database")}
		},
	}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login",
		strings.NewReader(`{"identifier":"another.person@gmail.com","password":"password123"}`))
	rec := httptest.NewRecorder()
	Login(db, "test-secret-with-at-least-thirty-two-characters", testAdminEmail).ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("got status %d, want %d: %s", rec.Code, http.StatusBadRequest, rec.Body.String())
	}
	if dbCalled || strings.Contains(rec.Body.String(), `"access_token"`) {
		t.Fatal("unconfigured Gmail reached the database or received an access token")
	}
}

func TestLoginRejectsConfiguredGmailWithIncorrectPassword(t *testing.T) {
	passwordHash, err := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.DefaultCost)
	if err != nil {
		t.Fatal(err)
	}
	db := authDBStub{
		queryRow: func(string, ...any) pgx.Row {
			return authRow{values: []any{
				int64(7),
				"connectsust_admin",
				testAdminEmail,
				string(passwordHash),
				"admin",
				true,
			}}
		},
	}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login",
		strings.NewReader(`{"identifier":"connectsust.admin@gmail.com","password":"incorrect-test-password"}`))
	rec := httptest.NewRecorder()
	Login(db, "test-secret-with-at-least-thirty-two-characters", testAdminEmail).ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("got status %d, want %d: %s", rec.Code, http.StatusUnauthorized, rec.Body.String())
	}
}

func TestRegisterAllowsSUSTStudent(t *testing.T) {
	now := time.Now()
	db := authDBStub{
		queryRow: func(query string, args ...any) pgx.Row {
			if !strings.Contains(query, "INSERT INTO users") {
				return authRow{err: errors.New("unexpected query")}
			}
			if got := args[2]; got != "student@student.sust.edu" {
				t.Fatalf("registration email = %v, want SUST student email", got)
			}
			return authRow{values: []any{
				int64(12),
				"Student Name",
				"student_12",
				"student@student.sust.edu",
				now,
			}}
		},
	}
	mailer := &otpMailerStub{}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", strings.NewReader(
		`{"full_name":"Student Name","username":"student_12","email":"student@student.sust.edu","password":"password123"}`,
	))
	rec := httptest.NewRecorder()
	Register(db, mailer).ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("got status %d, want %d: %s", rec.Code, http.StatusCreated, rec.Body.String())
	}
	if mailer.sentCode == "" {
		t.Fatal("SUST student registration did not send a verification code")
	}
}
