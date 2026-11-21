// Package handler provides standard HTTP routing and endpoint registration.
package handler

import (
	"fmt"
	"net/http"
	"time"

	"github.com/amarnathdbg101-coder/GoProjectStructure/internal/config"
	"github.com/amarnathdbg101-coder/GoProjectStructure/internal/middleware"
	"github.com/amarnathdbg101-coder/GoProjectStructure/internal/repository"
	"github.com/amarnathdbg101-coder/GoProjectStructure/internal/service"
	"github.com/amarnathdbg101-coder/GoProjectStructure/pkg/response"
	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgxpool"
)

// RouterDeps holds all required dependencies to configure HTTP routes.
type RouterDeps struct {
	Pool   *pgxpool.Pool
	Config config.Config
}

var startTime = time.Now()

// NewRouter constructs a lightweight Chi router with production middleware and domain endpoints.
func NewRouter(deps RouterDeps) *chi.Mux {
	r := chi.NewRouter()

	// 1. Production Standard Middlewares
	r.Use(chimiddleware.RequestID)
	r.Use(chimiddleware.RealIP)
	r.Use(chimiddleware.Logger)
	r.Use(chimiddleware.Recoverer)
	r.Use(middleware.CORS(deps.Config.AllowedOrigins))
	r.Use(middleware.RateLimit(deps.Config.RateLimitPerMinute))

	// 2. Health & Readiness Probe
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		dbStatus := "disabled"
		var dbLatencyMs int64 = 0

		if deps.Pool != nil {
			startPing := time.Now()
			if err := deps.Pool.Ping(r.Context()); err != nil {
				dbStatus = fmt.Sprintf("unhealthy: %v", err)
			} else {
				dbStatus = "connected"
				dbLatencyMs = time.Since(startPing).Milliseconds()
			}
		}

		uptime := time.Since(startTime).Round(time.Second).String()

		response.Success(w, "server is operational", map[string]any{
			"status":        "healthy",
			"uptime":        uptime,
			"database":      dbStatus,
			"db_latency_ms": dbLatencyMs,
			"environment":   deps.Config.Env,
		})
	})

	// 3. API v1 domain routes
	r.Route("/api/v1", func(api chi.Router) {
		// Welcome endpoint
		api.Get("/welcome", func(w http.ResponseWriter, r *http.Request) {
			response.Success(w, "Welcome to Go Clean Architecture!", map[string]string{
				"starter": "GoProjectStructure",
				"version": "v1.4.0",
				"driver":  "native pgx/v5",
			})
		})

		// Users resource endpoints (when database pool is available)
		if deps.Pool != nil {
			userRepo := repository.NewUserRepository(deps.Pool)
			userSvc := service.NewUserService(userRepo)
			userHandler := NewUserHandler(userSvc, deps.Config.JWTSecret)

			api.Route("/users", func(users chi.Router) {
				// Public routes
				users.Post("/register", userHandler.Register)
				users.Post("/login", userHandler.Login)
				users.Get("/", userHandler.List)
				users.Get("/{id}", userHandler.GetByID)

				// Protected routes (Require JWT Bearer token)
				users.Group(func(protected chi.Router) {
					protected.Use(middleware.RequireAuth(deps.Config.JWTSecret))
					protected.Get("/me", userHandler.Me)
				})
			})
		}
	})

	return r
}
