// app/api/request_test.go

package api_test

import (
	"net/http/httptest"
	"testing"

	"iam-box/app/api"
)

func TestParsePagination(t *testing.T) {
	cases := []struct {
		name       string
		query      string
		wantLimit  int
		wantOffset int
		wantErr    bool
	}{
		{"defaults", "", 100, 0, false},
		{"valid", "?limit=10&offset=5", 10, 5, false},
		{"max limit", "?limit=1000", 1000, 0, false},
		{"over max", "?limit=1001", 0, 0, true},
		{"zero limit", "?limit=0", 0, 0, true},
		{"negative limit", "?limit=-1", 0, 0, true},
		{"negative offset", "?offset=-5", 0, 0, true},
		{"malformed limit falls back", "?limit=abc", 100, 0, false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest("GET", "/x"+tc.query, nil)
			limit, offset, err := api.ParsePagination(req, api.DefaultLimit)

			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected an error, got limit=%d offset=%d", limit, offset)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if limit != tc.wantLimit || offset != tc.wantOffset {
				t.Fatalf("got limit=%d offset=%d, want %d/%d", limit, offset, tc.wantLimit, tc.wantOffset)
			}
		})
	}
}
