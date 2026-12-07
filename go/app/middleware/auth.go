// app/middleware/auth.go

package middleware

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/json"
	"iam-box/app/api"
	"net/http"
	"strings"
)

type Auth struct {
	adminKey string
	readKey  string
}

func NewAuth(adminKey, readKey string) *Auth {
	return &Auth{adminKey: adminKey, readKey: readKey}
}

func (a *Auth) Admin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !keyMatches(r, a.adminKey) {
			unauthorized(w)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (a *Auth) Read(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		allowed := keyMatches(r, a.adminKey) ||
			(a.readKey != "" && keyMatches(r, a.readKey))
		if !allowed {
			unauthorized(w)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func keyMatches(r *http.Request, expected string) bool {
	if expected == "" {
		return false
	}

	provided := tokenFromRequest(r)
	if provided == "" {
		return false
	}

	got := sha256.Sum256([]byte(provided))
	want := sha256.Sum256([]byte(expected))
	return subtle.ConstantTimeCompare(got[:], want[:]) == 1
}

func tokenFromRequest(r *http.Request) string {
	if key := r.Header.Get("X-API-Key"); key != "" {
		return key
	}

	header := r.Header.Get("Authorization")
	if scheme, token, ok := strings.Cut(header, " "); ok && strings.EqualFold(scheme, "Bearer") {
		return strings.TrimSpace(token)
	}

	return ""
}

func unauthorized(w http.ResponseWriter) {
	w.Header().Set("WWW-Authenticate", "Bearer")
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusUnauthorized)
	_ = json.NewEncoder(w).Encode(api.ErrorResponse{Error: "unauthorized", Code: http.StatusUnauthorized})
}
