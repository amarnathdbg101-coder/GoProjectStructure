package config

import (
	"testing"

	"github.com/amarnathdbg101-coder/gox/envx"
)

func TestConfigValidate(t *testing.T) {
	base := Config{
		Env:                 "development",
		JWTSecret:           envx.NewSecret("insecure-dev-secret"),
		AllowedOrigins:      "*",
		ReadTimeoutSeconds:  15,
		WriteTimeoutSeconds: 30,
		IdleTimeoutSeconds:  60,
		DBMaxOpenConns:      25,
		DBMaxIdleConns:      5,
	}

	if err := base.Validate(); err != nil {
		t.Fatalf("expected valid development config, got error: %v", err)
	}

	prodBad := base
	prodBad.Env = "production"
	if err := prodBad.Validate(); err == nil {
		t.Fatal("expected production config with insecure secret to fail validation")
	}

	prodGood := base
	prodGood.Env = "production"
	prodGood.JWTSecret = envx.NewSecret("a-very-strong-production-secret-key-at-least-32-chars")
	prodGood.AllowedOrigins = "https://app.example.com, https://admin.example.com"
	if err := prodGood.Validate(); err != nil {
		t.Fatalf("expected valid production config, got error: %v", err)
	}

	origins := prodGood.Origins()
	if len(origins) != 2 || origins[0] != "https://app.example.com" || origins[1] != "https://admin.example.com" {
		t.Fatalf("unexpected parsed origins: %#v", origins)
	}
}
