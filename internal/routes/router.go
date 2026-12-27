// Package routes wires repositories, services, handlers, and HTTP routes using stdlib http.ServeMux.
package routes

import (
	"database/sql"
	"log/slog"
	"net/http"
	"time"

	"github.com/amarnathdbg101-coder/GoProjectStructure/internal/handler"
	"github.com/amarnathdbg101-coder/GoProjectStructure/internal/repository"
	"github.com/amarnathdbg101-coder/GoProjectStructure/internal/service"
	"github.com/amarnathdbg101-coder/GoProjectStructure/pkg/config"
	"github.com/amarnathdbg101-coder/GoProjectStructure/pkg/middleware"
	"github.com/amarnathdbg101-coder/GoProjectStructure/pkg/response"
	"github.com/amarnathdbg101-coder/gox/dbx"
	"github.com/amarnathdbg101-coder/gox/mwx"
)

var startTime = time.Now()

// New registers all API routes on http.NewServeMux() and wraps them with CORS middleware.
func New(db *sql.DB, cfg config.Config) http.Handler {
	mux := http.NewServeMux()

	// 1. Health Check
	mux.HandleFunc("GET /health", healthHandler(db, cfg.Env))

	// 2. Resource Routes
	if db != nil {
		jwtSecret := cfg.JWTSecret.Reveal()

		// Auth & User routes
		userRepo := repository.NewUserRepository(db)
		userSvc := service.NewUserService(userRepo, jwtSecret)
		userHandler := handler.NewUserHandler(userSvc)

		auth := middleware.RequireAuth(jwtSecret)
		admin := func(h http.HandlerFunc) http.Handler {
			return auth(middleware.RequireRole("admin")(h))
		}

		mux.HandleFunc("POST /api/v1/users/register", userHandler.Register)
		mux.HandleFunc("POST /api/v1/users/login", userHandler.Login)
		mux.Handle("GET /api/v1/users/me", auth(http.HandlerFunc(userHandler.Me)))
		mux.Handle("GET /api/v1/users", admin(userHandler.List))
		mux.Handle("GET /api/v1/users/{id}", admin(userHandler.GetByID))

		// generated resource registrations
	}

	return mwx.Chain(
		mux,
		mwx.CORS(mwx.WithAllowedOrigins(cfg.Origins()...), mwx.WithStrictPreflight(true)),
	)
}

func healthHandler(db *sql.DB, env string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if db == nil {
			response.Error(w, http.StatusServiceUnavailable, "database unavailable")
			return
		}
		start := time.Now()
		if _, err := dbx.HealthCheck(r.Context(), db); err != nil {
			slog.Warn("health check failed", "error", err)
			response.Error(w, http.StatusServiceUnavailable, "database unavailable")
			return
		}
		response.Success(w, "server is ready", map[string]any{
			"status":        "healthy",
			"uptime":        time.Since(startTime).Round(time.Second).String(),
			"database":      "connected",
			"db_latency_ms": time.Since(start).Milliseconds(),
			"environment":   env,
		})
	}
}
