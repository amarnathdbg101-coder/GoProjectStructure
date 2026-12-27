package handler

import (
	"database/sql"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/amarnathdbg101-coder/GoProjectStructure/internal/repository"
	"github.com/amarnathdbg101-coder/GoProjectStructure/internal/service"
	"github.com/amarnathdbg101-coder/GoProjectStructure/pkg/config"
	"github.com/amarnathdbg101-coder/GoProjectStructure/pkg/middleware"
	"github.com/amarnathdbg101-coder/GoProjectStructure/pkg/response"
	"github.com/amarnathdbg101-coder/gox/dbx"
	"github.com/amarnathdbg101-coder/gox/mwx"
	"github.com/amarnathdbg101-coder/gox/obsx"
)

type RouterDeps struct {
	DB     *sql.DB
	Config config.Config
}

var (
	startTime = time.Now()
	metrics   = obsx.NewRegistry()
)

func NewRouter(deps RouterDeps) http.Handler {
	mux := http.NewServeMux()
	requests := metrics.Counter("http_requests_total")
	trackMetrics := func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			requests.Inc()
			next(w, r)
		}
	}

	mux.HandleFunc("GET /health", trackMetrics(func(w http.ResponseWriter, r *http.Request) {
		if deps.DB == nil {
			response.Error(w, http.StatusServiceUnavailable, "database unavailable")
			return
		}
		startPing := time.Now()
		if _, err := dbx.HealthCheck(r.Context(), deps.DB); err != nil {
			slog.Warn("health check database ping failed", "error", err)
			response.Error(w, http.StatusServiceUnavailable, "database unavailable")
			return
		}
		response.Success(w, "server is ready", map[string]any{
			"status":        "healthy",
			"uptime":        time.Since(startTime).Round(time.Second).String(),
			"database":      "connected",
			"db_latency_ms": time.Since(startPing).Milliseconds(),
			"environment":   deps.Config.Env,
		})
	}))
	mux.HandleFunc("GET /metrics", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
		if err := metrics.WritePrometheus(w); err != nil {
			slog.Warn("write metrics response", "error", err)
		}
	})
	mux.HandleFunc("GET /api/v1/welcome", trackMetrics(func(w http.ResponseWriter, _ *http.Request) {
		response.Success(w, "Welcome to Go Clean Architecture!", map[string]string{
			"starter": "GoProjectStructure",
			"version": "v2.1.0",
			"pattern": "Handler -> Service -> Repository -> PostgreSQL",
		})
	}))

	if deps.DB != nil {
		userRepo := repository.NewUserRepository(deps.DB)
		userService := service.NewUserService(userRepo, deps.Config.JWTSecret.Reveal())
		userHandler := NewUserHandler(userService)

		mux.HandleFunc("POST /api/v1/users/register", trackMetrics(userHandler.Register))
		mux.HandleFunc("POST /api/v1/users/login", trackMetrics(userHandler.Login))

		auth := middleware.RequireAuth(deps.Config.JWTSecret.Reveal())
		mux.Handle("GET /api/v1/users/me", auth(http.HandlerFunc(userHandler.Me)))
		admin := func(handler http.HandlerFunc) http.Handler {
			return auth(middleware.RequireRole("admin")(handler))
		}
		mux.Handle("GET /api/v1/users", admin(trackMetrics(userHandler.List)))
		mux.Handle("GET /api/v1/users/export/pdf", admin(trackMetrics(userHandler.ExportPDF)))
		mux.Handle("GET /api/v1/users/{id}", admin(trackMetrics(userHandler.GetByID)))

		// generated resource registrations
	}

	origins := strings.Split(deps.Config.AllowedOrigins, ",")
	for i := range origins {
		origins[i] = strings.TrimSpace(origins[i])
	}
	return mwx.Chain(
		mux,
		mwx.CORS(mwx.WithAllowedOrigins(origins...), mwx.WithStrictPreflight(true)),
		mwx.RateLimit(mwx.WithRate(
			float64(deps.Config.RateLimitPerMinute)/60,
			deps.Config.RateLimitPerMinute,
		)),
	)
}
