// app/middleware/auth_test.go

package middleware_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	appmw "iam-box/app/middleware"
)

func okHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
}

func run(t *testing.T, guard func(http.Handler) http.Handler, header, value string) int {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	if header != "" {
		req.Header.Set(header, value)
	}
	rec := httptest.NewRecorder()
	guard(http.HandlerFunc(okHandler)).ServeHTTP(rec, req)
	return rec.Code
}

func TestAdminGuard(t *testing.T) {
	auth := appmw.NewAuth("admin-secret", "read-secret")

	if code := run(t, auth.Admin, "", ""); code != http.StatusUnauthorized {
		t.Fatalf("no key: got %d, want 401", code)
	}
	if code := run(t, auth.Admin, "Authorization", "Bearer wrong"); code != http.StatusUnauthorized {
		t.Fatalf("wrong key: got %d, want 401", code)
	}
	if code := run(t, auth.Admin, "Authorization", "Bearer read-secret"); code != http.StatusUnauthorized {
		t.Fatalf("read key on admin route: got %d, want 401", code)
	}
	if code := run(t, auth.Admin, "Authorization", "Bearer admin-secret"); code != http.StatusOK {
		t.Fatalf("admin key: got %d, want 200", code)
	}
	if code := run(t, auth.Admin, "X-API-Key", "admin-secret"); code != http.StatusOK {
		t.Fatalf("admin key via X-API-Key: got %d, want 200", code)
	}
}

func TestReadGuard(t *testing.T) {
	auth := appmw.NewAuth("admin-secret", "read-secret")

	if code := run(t, auth.Read, "Authorization", "Bearer read-secret"); code != http.StatusOK {
		t.Fatalf("read key: got %d, want 200", code)
	}
	if code := run(t, auth.Read, "Authorization", "Bearer admin-secret"); code != http.StatusOK {
		t.Fatalf("admin key on read route: got %d, want 200", code)
	}
	if code := run(t, auth.Read, "Authorization", "Bearer nope"); code != http.StatusUnauthorized {
		t.Fatalf("bad key: got %d, want 401", code)
	}
}

func TestEmptyAdminKeyFailsClosed(t *testing.T) {
	auth := appmw.NewAuth("", "")

	if code := run(t, auth.Admin, "", ""); code != http.StatusUnauthorized {
		t.Fatalf("empty admin key: got %d, want 401", code)
	}

	if code := run(t, auth.Read, "", ""); code != http.StatusUnauthorized {
		t.Fatalf("empty keys on read route: got %d, want 401", code)
	}
}
