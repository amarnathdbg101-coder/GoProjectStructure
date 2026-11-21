// Package middleware provides authentication and authorization guards.
package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/amarnathdbg101-coder/GoProjectStructure/pkg/jwt"
	"github.com/amarnathdbg101-coder/GoProjectStructure/pkg/response"
)

type contextKey string

const (
	userIDKey contextKey = "auth_user_id"
	emailKey  contextKey = "auth_email"
	roleKey   contextKey = "auth_role"
)

// RequireAuth validates the Bearer JWT token from the Authorization header
// and injects authenticated user claims into the request context.
func RequireAuth(jwtSecret string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
				response.Error(w, http.StatusUnauthorized, "Missing or invalid Authorization header (expected Bearer <token>)")
				return
			}

			tokenString := strings.TrimPrefix(authHeader, "Bearer ")
			claims, err := jwt.Validate(tokenString, jwtSecret)
			if err != nil {
				response.Error(w, http.StatusUnauthorized, "Invalid or expired authentication token")
				return
			}

			// Inject user identity into context
			ctx := context.WithValue(r.Context(), userIDKey, claims.UserID)
			ctx = context.WithValue(ctx, emailKey, claims.Email)
			ctx = context.WithValue(ctx, roleKey, claims.Role)

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// GetUserID extracts the authenticated user ID from context.
func GetUserID(ctx context.Context) (int64, bool) {
	id, ok := ctx.Value(userIDKey).(int64)
	return id, ok
}

// GetRole extracts the authenticated user role from context.
func GetRole(ctx context.Context) (string, bool) {
	role, ok := ctx.Value(roleKey).(string)
	return role, ok
}
