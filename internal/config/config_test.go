package config_test

import (
	"os"
	"testing"

	"github.com/amarnathdbg101-coder/GoProjectStructure/internal/config"
)

func TestLoad_Defaults(t *testing.T) {
	_ = os.Unsetenv("PORT")
	_ = os.Unsetenv("ENV")

	cfg := config.Load()
	if cfg.Port != "8080" {
		t.Errorf("expected default port 8080, got %s", cfg.Port)
	}
	if cfg.Env != "development" {
		t.Errorf("expected default env development, got %s", cfg.Env)
	}
}

func TestLoad_CustomEnv(t *testing.T) {
	_ = os.Setenv("PORT", "9090")
	_ = os.Setenv("ENV", "production")
	defer func() {
		_ = os.Unsetenv("PORT")
		_ = os.Unsetenv("ENV")
	}()

	cfg := config.Load()
	if cfg.Port != "9090" {
		t.Errorf("expected custom port 9090, got %s", cfg.Port)
	}
	if cfg.Env != "production" {
		t.Errorf("expected custom env production, got %s", cfg.Env)
	}
}
