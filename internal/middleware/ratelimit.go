// Package middleware provides in-memory rate limiting to protect endpoints from spam and brute-force attacks.
package middleware

import (
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/amarnathdbg101-coder/GoProjectStructure/pkg/response"
)

type clientRecord struct {
	tokens     int
	lastRefill time.Time
}

// RateLimit implements an in-memory token-bucket rate limiter per IP address using sync.Mutex.
func RateLimit(requestsPerMinute int) func(http.Handler) http.Handler {
	if requestsPerMinute <= 0 {
		requestsPerMinute = 60
	}

	var mu sync.Mutex
	clients := make(map[string]*clientRecord)

	// Clean up stale IP records every 5 minutes to avoid memory leaks
	go func() {
		ticker := time.NewTicker(5 * time.Minute)
		for range ticker.C {
			mu.Lock()
			cutoff := time.Now().Add(-5 * time.Minute)
			for ip, record := range clients {
				if record.lastRefill.Before(cutoff) {
					delete(clients, ip)
				}
			}
			mu.Unlock()
		}
	}()

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ip := extractIP(r)

			mu.Lock()
			now := time.Now()
			record, exists := clients[ip]
			if !exists {
				record = &clientRecord{tokens: requestsPerMinute, lastRefill: now}
				clients[ip] = record
			}

			// Refill tokens based on elapsed time
			elapsed := now.Sub(record.lastRefill)
			if elapsed >= time.Minute {
				record.tokens = requestsPerMinute
				record.lastRefill = now
			}

			if record.tokens <= 0 {
				mu.Unlock()
				w.Header().Set("Retry-After", "60")
				response.Error(w, http.StatusTooManyRequests, "Too many requests. Please slow down and retry in a minute.")
				return
			}

			record.tokens--
			mu.Unlock()

			next.ServeHTTP(w, r)
		})
	}
}

// extractIP extracts the client IP address from standard headers or RemoteAddr.
func extractIP(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		parts := strings.Split(xff, ",")
		return strings.TrimSpace(parts[0])
	}
	if realIP := r.Header.Get("X-Real-IP"); realIP != "" {
		return strings.TrimSpace(realIP)
	}

	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
