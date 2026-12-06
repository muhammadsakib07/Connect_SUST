package handlers

import (
	"net/http/httptest"
	"reflect"
	"testing"
)

func TestParsePagination(t *testing.T) {
	tests := []struct {
		name       string
		query      string
		wantLimit  int
		wantOffset int
		wantErr    string
	}{
		{
			name:       "defaults",
			wantLimit:  defaultPageSize,
			wantOffset: 0,
		},
		{
			name:    "negative page size",
			query:   "?limit=-1",
			wantErr: errInvalidPageSize.Error(),
		},
		{
			name:    "negative offset",
			query:   "?offset=-1",
			wantErr: errInvalidPageOffset.Error(),
		},
		{
			name:       "maximum values",
			query:      "?limit=50&offset=10000",
			wantLimit:  maxPageSize,
			wantOffset: maxPageOffset,
		},
		{
			name:    "excessive page size",
			query:   "?limit=51",
			wantErr: errInvalidPageSize.Error(),
		},
		{
			name:    "excessive offset",
			query:   "?offset=10001",
			wantErr: errInvalidPageOffset.Error(),
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			req := httptest.NewRequest("GET", "/posts"+test.query, nil)
			limit, offset, err := parsePagination(req)

			if test.wantErr != "" {
				if err == nil || err.Error() != test.wantErr {
					t.Fatalf("error = %v, want %q", err, test.wantErr)
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if limit != test.wantLimit || offset != test.wantOffset {
				t.Fatalf("pagination = (%d, %d), want (%d, %d)", limit, offset, test.wantLimit, test.wantOffset)
			}
		})
	}
}

func TestTrimPage(t *testing.T) {
	tests := []struct {
		name        string
		items       []int
		limit       int
		wantItems   []int
		wantHasMore bool
	}{
		{
			name:      "fewer than limit",
			items:     []int{1, 2},
			limit:     3,
			wantItems: []int{1, 2},
		},
		{
			name:      "exactly limit",
			items:     []int{1, 2, 3},
			limit:     3,
			wantItems: []int{1, 2, 3},
		},
		{
			name:        "extra row indicates another page",
			items:       []int{1, 2, 3, 4},
			limit:       3,
			wantItems:   []int{1, 2, 3},
			wantHasMore: true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			gotItems, gotHasMore := trimPage(test.items, test.limit)
			if !reflect.DeepEqual(gotItems, test.wantItems) {
				t.Fatalf("items = %v, want %v", gotItems, test.wantItems)
			}
			if gotHasMore != test.wantHasMore {
				t.Fatalf("hasMore = %v, want %v", gotHasMore, test.wantHasMore)
			}
		})
	}
}
