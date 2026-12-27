package handler_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/amarnathdbg101-coder/GoProjectStructure/internal/handler"
	"github.com/amarnathdbg101-coder/GoProjectStructure/pkg/config"
	"github.com/amarnathdbg101-coder/GoProjectStructure/pkg/response"
)

func TestHealthEndpoint(t *testing.T) {
	cfg := config.Config{Env: "test", AllowedOrigins: "*"}
	r := handler.NewRouter(handler.RouterDeps{DB: nil, Config: cfg})

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()

	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected status 503 without a database, got %d", rec.Code)
	}

	var res response.Response
	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if res.Success {
		t.Errorf("expected success false without a database")
	}
}

func TestCORSPreflight(t *testing.T) {
	cfg := config.Config{Env: "test", AllowedOrigins: "*"}
	r := handler.NewRouter(handler.RouterDeps{DB: nil, Config: cfg})

	req := httptest.NewRequest(http.MethodOptions, "/api/v1/welcome", nil)
	req.Header.Set("Origin", "http://example.com")
	req.Header.Set("Access-Control-Request-Method", "GET")
	rec := httptest.NewRecorder()

	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("expected status 204 for OPTIONS preflight, got %d", rec.Code)
	}

	allowOrigin := rec.Header().Get("Access-Control-Allow-Origin")
	if allowOrigin != "*" {
		t.Errorf("expected Access-Control-Allow-Origin '*', got '%s'", allowOrigin)
	}
}

func TestWelcomeEndpoint(t *testing.T) {
	cfg := config.Config{Env: "test", AllowedOrigins: "*"}
	r := handler.NewRouter(handler.RouterDeps{DB: nil, Config: cfg})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/welcome", nil)
	rec := httptest.NewRecorder()

	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}
}
