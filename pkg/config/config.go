// Package config manages application configuration loaded from environment variables and local .env file.
// It validates required values and provides helper methods for timeouts, logging, and environment checks.
package config

import (
	"fmt"
	"strings"
	"time"

	"github.com/amarnathdbg101-coder/gox/envx"
)

// Config holds all configuration properties for the backend server, database, and security layers.
type Config struct {
	AppName             string      `env:"APP_NAME" default:"GoStarter"`
	AppURL              string      `env:"APP_URL" default:"http://localhost:8080"`
	Port                string      `env:"PORT" default:"8080"`
	Env                 string      `env:"ENV" default:"development"`
	LogLevel            string      `env:"LOG_LEVEL" default:"info"`
	DatabaseURL         envx.Secret `env:"DATABASE_URL,required"`
	JWTSecret           envx.Secret `env:"JWT_SECRET,required"`
	AllowedOrigins      string      `env:"ALLOWED_ORIGINS" default:"http://localhost:3000"`
	ReadTimeoutSeconds  int         `env:"SERVER_READ_TIMEOUT_SEC" default:"15"`
	WriteTimeoutSeconds int         `env:"SERVER_WRITE_TIMEOUT_SEC" default:"30"`
	IdleTimeoutSeconds  int         `env:"SERVER_IDLE_TIMEOUT_SEC" default:"60"`
	DBMaxOpenConns      int         `env:"DB_MAX_OPEN_CONNS" default:"25"`
	DBMaxIdleConns      int         `env:"DB_MAX_IDLE_CONNS" default:"5"`
}

// Load reads settings from .env (optional) and OS environment variables, then validates them.
func Load() (Config, error) {
	_ = envx.LoadFile() // Optional: load local .env file when present
	var cfg Config
	if err := envx.Load(&cfg); err != nil {
		return Config{}, fmt.Errorf("load env config: %w", err)
	}
	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

// Validate checks critical configuration invariants before the server boots.
func (c Config) Validate() error {
	if c.IsProduction() {
		secret := c.JWTSecret.Reveal()
		if len(secret) < 32 || strings.Contains(strings.ToLower(secret), "insecure") {
			return fmt.Errorf("JWT_SECRET must be at least 32 characters and not use the default development value in production")
		}
		if strings.TrimSpace(c.AllowedOrigins) == "*" {
			return fmt.Errorf("ALLOWED_ORIGINS must use explicit origins in production, not '*'")
		}
	}
	if c.ReadTimeoutSeconds <= 0 || c.WriteTimeoutSeconds <= 0 || c.IdleTimeoutSeconds <= 0 {
		return fmt.Errorf("server timeout values must be positive integers")
	}
	if c.DBMaxOpenConns <= 0 || c.DBMaxIdleConns < 0 || c.DBMaxIdleConns > c.DBMaxOpenConns {
		return fmt.Errorf("invalid database pool limits: max_open=%d max_idle=%d", c.DBMaxOpenConns, c.DBMaxIdleConns)
	}
	return nil
}

// IsProduction returns true when ENV is set to "production" or "prod".
func (c Config) IsProduction() bool {
	env := strings.ToLower(strings.TrimSpace(c.Env))
	return env == "production" || env == "prod"
}

// ReadTimeout returns the configured HTTP read timeout duration.
func (c Config) ReadTimeout() time.Duration {
	return time.Duration(c.ReadTimeoutSeconds) * time.Second
}

// WriteTimeout returns the configured HTTP write timeout duration.
func (c Config) WriteTimeout() time.Duration {
	return time.Duration(c.WriteTimeoutSeconds) * time.Second
}

// IdleTimeout returns the configured HTTP idle keep-alive timeout duration.
func (c Config) IdleTimeout() time.Duration {
	return time.Duration(c.IdleTimeoutSeconds) * time.Second
}

// Origins returns the parsed slice of allowed CORS origins.
func (c Config) Origins() []string {
	parts := strings.Split(c.AllowedOrigins, ",")
	origins := make([]string, 0, len(parts))
	for _, part := range parts {
		trimmed := strings.TrimSpace(part)
		if trimmed != "" {
			origins = append(origins, trimmed)
		}
	}
	return origins
}
