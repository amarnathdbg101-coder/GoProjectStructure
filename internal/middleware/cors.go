// Package middleware provides standard HTTP middlewares for security and cross-cutting concerns.
package middleware

import (
	"net/http"
)

// CORS handles Cross-Origin Resource Sharing headers for Web and Flutter client apps.
// It intercepts OPTIONS preflight requests and sends appropriate CORS headers without external dependencies.
func CORS(allowedOrigins string) func(http.Handler) http.Handler {
	if allowedOrigins == "" {
		allowedOrigins = "*"
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Access-Control-Allow-Origin", allowedOrigins)
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Accept, Authorization, Content-Type, X-Request-ID")
			w.Header().Set("Access-Control-Expose-Headers", "Link, X-Total-Count, X-Request-ID")
			w.Header().Set("Access-Control-Max-Age", "300")

			// Handle preflight OPTIONS request immediately
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
