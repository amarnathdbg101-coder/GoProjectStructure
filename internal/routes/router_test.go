package routes

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/amarnathdbg101-coder/GoProjectStructure/pkg/config"
)

func TestHealthWithoutDB(t *testing.T) {
	cfg := config.Config{
		Env:            "test",
		AllowedOrigins: "http://localhost:3000",
	}

	h := New(nil, cfg)
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503 when DB is nil, got %d", rec.Code)
	}
}
