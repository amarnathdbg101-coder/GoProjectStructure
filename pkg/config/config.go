// Package config manages application configuration loaded from environment variables and local .env file.
package config

import (
	"github.com/amarnathdbg101-coder/gox/envx"
)

// Config holds all configuration properties for the backend server and database.
type Config struct {
	Port               string      `env:"PORT" default:"8080"`
	Env                string      `env:"ENV" default:"development"`
	DB                 envx.Secret `env:"DB,required"`
	JWTSecret          envx.Secret `env:"JWT_SECRET,required"`
	AllowedOrigins     string      `env:"ALLOWED_ORIGINS" default:"*"`
	RateLimitPerMinute int         `env:"RATE_LIMIT_PER_MINUTE" default:"60"`
}

// Load reads settings from .env (via gox/envx) and OS environment variables.
func Load() (Config, error) {
	_ = envx.LoadFile() // Optional: load .env file if present
	var cfg Config
	err := envx.Load(&cfg)
	return cfg, err
}
