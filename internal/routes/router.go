// Package routes handles route registration and wiring using Go 1.22+ stdlib http.ServeMux.
package routes

import (
	"database/sql"
	"net/http"
	"time"

	"github.com/amarnathdbg101-coder/GoProjectStructure/internal/handler"
	"github.com/amarnathdbg101-coder/GoProjectStructure/internal/repository"
	"github.com/amarnathdbg101-coder/GoProjectStructure/internal/service"
	"github.com/amarnathdbg101-coder/GoProjectStructure/pkg/config"
	"github.com/amarnathdbg101-coder/GoProjectStructure/pkg/middleware"
	"github.com/amarnathdbg101-coder/GoProjectStructure/pkg/response"
)

var startTime = time.Now()

// New configures all HTTP endpoints and returns the wrapped handler.
func New(db *sql.DB, cfg config.Config) http.Handler {
	jwtSecret := cfg.JWTSecret.Reveal()
	return NewRouter(db, jwtSecret)
}

// NewRouter configures all HTTP endpoints and returns the wrapped handler.
func NewRouter(db *sql.DB, jwtSecret string) http.Handler {
	mux := http.NewServeMux()

	// 1. Health & Readiness Check
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		if db == nil {
			response.Error(w, http.StatusServiceUnavailable, "database unavailable")
			return
		}
		start := time.Now()
		if err := db.PingContext(r.Context()); err != nil {
			response.Error(w, http.StatusServiceUnavailable, "database ping failed")
			return
		}
		response.Success(w, "API is healthy and operational", map[string]any{
			"status":        "healthy",
			"uptime":        time.Since(startTime).Round(time.Second).String(),
			"db_latency_ms": time.Since(start).Milliseconds(),
		})
	})

	// 2. Register Feature Sub-Routes (ShopSilo Style)
	if db != nil {
		registerUserRoutes(mux, db, jwtSecret)
		// generated resource registrations
	}

	return mux
}

// registerUserRoutes registers user domain endpoints.
func registerUserRoutes(mux *http.ServeMux, db *sql.DB, jwtSecret string) {
	userRepo := repository.NewUserRepository(db)
	userSvc := service.NewUserService(userRepo, jwtSecret)
	userHandler := handler.NewUserHandler(userSvc)

	auth := middleware.RequireAuth(jwtSecret)

	// Public routes
	mux.HandleFunc("POST /api/v1/users/register", userHandler.Register)
	mux.HandleFunc("POST /api/v1/users/login", userHandler.Login)

	// Protected routes
	mux.Handle("GET /api/v1/users/me", auth(http.HandlerFunc(userHandler.Me)))
	mux.Handle("GET /api/v1/users", auth(http.HandlerFunc(userHandler.List)))
	mux.Handle("GET /api/v1/users/export/pdf", auth(http.HandlerFunc(userHandler.ExportPDF)))
	mux.Handle("GET /api/v1/users/{id}", auth(http.HandlerFunc(userHandler.GetByID)))
}
