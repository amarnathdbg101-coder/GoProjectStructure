package middleware_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/amarnathdbg101-coder/GoProjectStructure/pkg/middleware"
	"github.com/amarnathdbg101-coder/gox/authx"
)

const testSecret = "test-secret-with-at-least-32-characters-long"

func TestRequireAuthRejectsTokenWithoutIdentity(t *testing.T) {
	token, err := authx.SignToken([]byte(testSecret), authx.Claims{
		ExpiresAt: time.Now().Add(time.Hour).Unix(),
		IssuedAt:  time.Now().Unix(),
	})
	if err != nil {
		t.Fatal(err)
	}
	handler := middleware.RequireAuth(testSecret)(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		t.Fatal("handler must not receive a token without identity claims")
	}))
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected status 401, got %d", rec.Code)
	}
}

func TestRequireAuthAddsIdentityToContext(t *testing.T) {
	token, err := authx.SignToken([]byte(testSecret), authx.Claims{
		ExpiresAt: time.Now().Add(time.Hour).Unix(),
		IssuedAt:  time.Now().Unix(),
		Extra: map[string]any{
			"user_id": int64(42),
			"email":   "user@example.com",
			"role":    "user",
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	handler := middleware.RequireAuth(testSecret)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if id, ok := middleware.GetUserID(r.Context()); !ok || id != 42 {
			t.Errorf("expected user ID 42, got %d (present=%v)", id, ok)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("expected status 204, got %d", rec.Code)
	}
}

func TestRequireRoleBlocksNonAdminClaims(t *testing.T) {
	token, err := authx.SignToken([]byte(testSecret), authx.Claims{
		ExpiresAt: time.Now().Add(time.Hour).Unix(),
		IssuedAt:  time.Now().Unix(),
		Extra: map[string]any{
			"user_id": int64(42),
			"email":   "user@example.com",
			"role":    "user",
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	handler := middleware.RequireAuth(testSecret)(
		middleware.RequireRole("admin")(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			t.Fatal("a regular user must not access an admin route")
		})),
	)
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected status 403, got %d", rec.Code)
	}
}
