// app/api/request.go

package api

import (
	"errors"
	"net/http"
	"strconv"
)

const (
	DefaultLimit = 100
	MaxLimit     = 1000
)

func ParseIntQuery(r *http.Request, key string, defaultVal int) int {
	val := r.URL.Query().Get(key)
	if val == "" {
		return defaultVal
	}

	intVal, err := strconv.Atoi(val)
	if err != nil {
		return defaultVal
	}

	return intVal
}

func ParsePagination(r *http.Request, defaultLimit int) (limit, offset int, err error) {
	limit = ParseIntQuery(r, "limit", defaultLimit)
	offset = ParseIntQuery(r, "offset", 0)

	if limit < 1 {
		return 0, 0, errors.New("limit must be at least 1")
	}
	if limit > MaxLimit {
		return 0, 0, errors.New("limit must not exceed 1000")
	}
	if offset < 0 {
		return 0, 0, errors.New("offset must not be negative")
	}

	return limit, offset, nil
}
