package middleware

import (
	"PVZService/internal/auth"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func doRequset(t *testing.T, h http.Handler, token string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	if token != "" {
		req.Header.Set("Authorization", token)
	}
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	return rr
}

func doRequsetWithContext(t *testing.T, h http.Handler, ctx context.Context) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/", nil).WithContext(ctx)
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	return rr
}

func TestAuth(t *testing.T) {
	t.Setenv("JWT_SECRET", "test-secret")
	token, _ := auth.GenerateToken("employee")

	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		role, ok := roleFromCntx(r.Context())
		if !ok || role != "employee" {
			http.Error(w, "no role", http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
	})
	h := Auth(next)
	cases := []struct {
		name  string
		token string
		want  int
	}{
		{"no header", "", http.StatusUnauthorized},
		{"wrong scheme", "Basic xyz", http.StatusUnauthorized},
		{"missing token", "Bearer", http.StatusUnauthorized},
		{"garbage token", "Bearer garbage", http.StatusUnauthorized},
		{"valid token", "Bearer " + token, http.StatusOK},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rr := doRequset(t, h, c.token)
			if rr.Code != c.want {
				t.Errorf("want %d got %d", c.want, rr.Code)
			}
		})
	}
}

func TestRequireRole(t *testing.T) {
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusOK) })

	ctxEmp := context.WithValue(context.Background(), roleKey, "employee")
	rr := doRequsetWithContext(t, RequireRole("employee, moderator")(next), ctxEmp)
	if rr.Code != http.StatusForbidden {
		t.Errorf("single-string roles: want 403 got %d", rr.Code)
	}

	h := RequireRole("employee", "moderator")(next)

	rr = doRequsetWithContext(t, h, ctxEmp)
	if rr.Code != http.StatusOK {
		t.Errorf("employee want 200 got %d", rr.Code)
	}

	ctxMod := context.WithValue(context.Background(), roleKey, "moderator")
	rr = doRequsetWithContext(t, h, ctxMod)
	if rr.Code != http.StatusOK {
		t.Errorf("moderator want 200 got %d", rr.Code)
	}

	ctxAdmin := context.WithValue(context.Background(), roleKey, "admin")
	rr = doRequsetWithContext(t, h, ctxAdmin)
	if rr.Code != http.StatusForbidden {
		t.Errorf("moderator want 403 got %d", rr.Code)
	}
	rr = doRequsetWithContext(t, h, context.Background())
	if rr.Code != http.StatusUnauthorized {
		t.Errorf("moderator want 401 got %d", rr.Code)
	}
}
