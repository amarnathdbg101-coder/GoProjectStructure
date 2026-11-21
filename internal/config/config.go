// Package config manages application configuration loaded from environment variables and local .env file.
package config

import (
	"log/slog"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

// Config holds all configuration properties for the backend server and database.
type Config struct {
	Port               string
	Env                string
	DatabaseURL        string
	JWTSecret          string
	AllowedOrigins     string
	RateLimitPerMinute int
	ReadTimeout        time.Duration
	WriteTimeout       time.Duration
	IdleTimeout        time.Duration
}

// Load reads settings from .env (via godotenv) and OS environment variables, applying sane defaults.
func Load() Config {
	// Auto-load .env file if it exists (fails silently if file is not found)
	_ = godotenv.Load(".env")

	port := getEnv("PORT", "8080")
	env := getEnv("ENV", "development")
	dbURL := getEnv("DATABASE_URL", "postgres://postgres:password@localhost:5432/appdb?sslmode=disable")
	jwtSecret := getEnv("JWT_SECRET", "super-secret-jwt-token-key-change-in-production-32chars")
	allowedOrigins := getEnv("ALLOWED_ORIGINS", "*")
	rateLimit := getEnvAsInt("RATE_LIMIT_PER_MINUTE", 60)

	readTimeout := getEnvAsDuration("SERVER_READ_TIMEOUT_SEC", 15) * time.Second
	writeTimeout := getEnvAsDuration("SERVER_WRITE_TIMEOUT_SEC", 15) * time.Second
	idleTimeout := getEnvAsDuration("SERVER_IDLE_TIMEOUT_SEC", 60) * time.Second

	return Config{
		Port:               port,
		Env:                env,
		DatabaseURL:        dbURL,
		JWTSecret:          jwtSecret,
		AllowedOrigins:     allowedOrigins,
		RateLimitPerMinute: rateLimit,
		ReadTimeout:        readTimeout,
		WriteTimeout:       writeTimeout,
		IdleTimeout:        idleTimeout,
	}
}

func getEnv(key, defaultVal string) string {
	if val, exists := os.LookupEnv(key); exists && val != "" {
		return val
	}
	return defaultVal
}

func getEnvAsInt(key string, defaultVal int) int {
	valStr := getEnv(key, "")
	if valStr == "" {
		return defaultVal
	}
	n, err := strconv.Atoi(valStr)
	if err != nil {
		return defaultVal
	}
	return n
}

func getEnvAsDuration(key string, defaultSec int) time.Duration {
	valStr := getEnv(key, "")
	if valStr == "" {
		return time.Duration(defaultSec)
	}
	sec, err := strconv.Atoi(valStr)
	if err != nil {
		slog.Warn("invalid duration configuration, using default", "key", key, "defaultSec", defaultSec)
		return time.Duration(defaultSec)
	}
	return time.Duration(sec)
}
