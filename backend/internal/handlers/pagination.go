package handlers

import (
	"errors"
	"net/http"
	"strconv"
)

const (
	defaultPageSize = 20
	maxPageSize     = 50
	maxPageOffset   = 10000
)

var (
	errInvalidPageSize   = errors.New("Limit must be between 1 and 50")
	errInvalidPageOffset = errors.New("Offset must be between 0 and 10000")
)

func parsePagination(r *http.Request) (int, int, error) {
	limit := defaultPageSize
	offset := 0

	if value := r.URL.Query().Get("limit"); value != "" {
		parsed, err := strconv.Atoi(value)
		if err != nil || parsed < 1 || parsed > maxPageSize {
			return 0, 0, errInvalidPageSize
		}
		limit = parsed
	}

	if value := r.URL.Query().Get("offset"); value != "" {
		parsed, err := strconv.Atoi(value)
		if err != nil || parsed < 0 || parsed > maxPageOffset {
			return 0, 0, errInvalidPageOffset
		}
		offset = parsed
	}

	return limit, offset, nil
}

func trimPage[T any](items []T, limit int) ([]T, bool) {
	hasMore := len(items) > limit
	if hasMore {
		items = items[:limit]
	}
	return items, hasMore
}
