package middleware

import (
	"context"
	"math"
	"net/http"
	"strings"
	"time"

	"github.com/amarnathdbg101-coder/GoProjectStructure/pkg/response"
	"github.com/amarnathdbg101-coder/gox/authx"
)

type contextKey string

const (
	userIDKey contextKey = "auth_user_id"
	emailKey  contextKey = "auth_email"
	roleKey   contextKey = "auth_role"
)

func RequireAuth(jwtSecret string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			header := strings.TrimSpace(r.Header.Get("Authorization"))
			token, err := authx.ExtractBearerToken(header)
			if err != nil {
				response.Error(w, http.StatusUnauthorized, "Missing or invalid Bearer token")
				return
			}
			claims, err := authx.VerifyToken([]byte(jwtSecret), token)
			if err != nil {
				response.Error(w, http.StatusUnauthorized, "Invalid or expired authentication token")
				return
			}
			now := time.Now().Unix()
			if claims.ExpiresAt <= now || claims.IssuedAt <= 0 || claims.IssuedAt > now+60 {
				response.Error(w, http.StatusUnauthorized, "Invalid or expired authentication token")
				return
			}
			userID, ok := claimInt64(claims.Extra["user_id"])
			email, emailOK := claims.Extra["email"].(string)
			role, roleOK := claims.Extra["role"].(string)
			if !ok || userID <= 0 || !emailOK || email == "" || !roleOK || (role != "user" && role != "admin") {
				response.Error(w, http.StatusUnauthorized, "Invalid authentication token claims")
				return
			}
			ctx := context.WithValue(r.Context(), userIDKey, userID)
			ctx = context.WithValue(ctx, emailKey, email)
			ctx = context.WithValue(ctx, roleKey, role)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func RequireRole(role string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			actualRole, ok := GetRole(r.Context())
			if !ok || actualRole != role {
				response.Error(w, http.StatusForbidden, "Forbidden")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func GetUserID(ctx context.Context) (int64, bool) {
	id, ok := ctx.Value(userIDKey).(int64)
	return id, ok
}

func GetRole(ctx context.Context) (string, bool) {
	role, ok := ctx.Value(roleKey).(string)
	return role, ok
}

func claimInt64(value any) (int64, bool) {
	switch id := value.(type) {
	case float64:
		if id <= 0 || id > math.MaxInt64 || math.Trunc(id) != id {
			return 0, false
		}
		return int64(id), true
	case int64:
		return id, id > 0
	case int:
		return int64(id), id > 0
	default:
		return 0, false
	}
}
