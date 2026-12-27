package config_test

import (
	"os"
	"testing"

	"github.com/amarnathdbg101-coder/GoProjectStructure/pkg/config"
)

func TestLoad_Defaults(t *testing.T) {
	isolateEnvFile(t)
	t.Setenv("DB", "postgres://postgres:password@localhost:5432/appdb")
	t.Setenv("JWT_SECRET", "super-secret-jwt-token-key-change-in-production-32chars")

	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Port != "8080" {
		t.Errorf("expected default port 8080, got %s", cfg.Port)
	}
	if cfg.Env != "development" {
		t.Errorf("expected default env development, got %s", cfg.Env)
	}
}

func TestLoad_CustomEnv(t *testing.T) {
	isolateEnvFile(t)
	t.Setenv("PORT", "9090")
	t.Setenv("ENV", "development")
	t.Setenv("JWT_SECRET", "super-secret-jwt-token-key-change-in-production-32chars")
	t.Setenv("DB", "postgres://user:pass@localhost:5432/test")

	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Port != "9090" {
		t.Errorf("expected custom port 9090, got %s", cfg.Port)
	}
}

func isolateEnvFile(t *testing.T) {
	t.Helper()
	original, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.Chdir(original); err != nil {
			t.Error(err)
		}
	})
}
