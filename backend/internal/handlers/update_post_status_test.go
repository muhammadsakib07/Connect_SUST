package handlers

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
)

func TestUpdatePostStatusReturnsNotFoundForMissingPost(t *testing.T) {
	db := postCreatorFunc(func(_ context.Context, _ string, _ ...any) pgx.Row {
		return postRow{err: pgx.ErrNoRows}
	})

	rec := performAuthenticatedPost(
		t,
		UpdatePostStatus(db),
		"/api/v1/posts/42/status",
		`{"status":"closed"}`,
	)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("got status %d, want %d: %s", rec.Code, http.StatusNotFound, rec.Body.String())
	}
}

func TestUpdatePostStatusReturnsGenericInternalError(t *testing.T) {
	const databaseError = "database connection failed"
	db := postCreatorFunc(func(_ context.Context, _ string, _ ...any) pgx.Row {
		return postRow{err: errors.New(databaseError)}
	})

	rec := performAuthenticatedPost(
		t,
		UpdatePostStatus(db),
		"/api/v1/posts/42/status",
		`{"status":"closed"}`,
	)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("got status %d, want %d: %s", rec.Code, http.StatusInternalServerError, rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), databaseError) {
		t.Fatalf("database error was exposed to client: %s", rec.Body.String())
	}
}
