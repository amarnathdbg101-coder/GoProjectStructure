package jwt_test

import (
	"testing"
	"time"

	"github.com/amarnathdbg101-coder/GoProjectStructure/pkg/jwt"
)

func TestGenerateAndValidate(t *testing.T) {
	secret := "test-secret-key-at-least-32-chars-long"
	userID := int64(42)
	email := "test@example.com"
	role := "admin"

	// 1. Generate valid token
	token, err := jwt.Generate(userID, email, role, secret, 1*time.Hour)
	if err != nil {
		t.Fatalf("Generate() failed: %v", err)
	}

	// 2. Validate token
	claims, err := jwt.Validate(token, secret)
	if err != nil {
		t.Fatalf("Validate() failed: %v", err)
	}

	if claims.UserID != userID {
		t.Errorf("expected userID %d, got %d", userID, claims.UserID)
	}
	if claims.Email != email {
		t.Errorf("expected email %s, got %s", email, claims.Email)
	}
	if claims.Role != role {
		t.Errorf("expected role %s, got %s", role, claims.Role)
	}
}

func TestValidate_ExpiredToken(t *testing.T) {
	secret := "test-secret-key"
	token, err := jwt.Generate(1, "exp@example.com", "user", secret, -1*time.Minute)
	if err != nil {
		t.Fatalf("Generate() failed: %v", err)
	}

	_, err = jwt.Validate(token, secret)
	if err == nil {
		t.Errorf("expected error for expired token, got nil")
	}
}

func TestValidate_TamperedToken(t *testing.T) {
	secret := "test-secret-key"
	token, err := jwt.Generate(1, "user@example.com", "user", secret, 1*time.Hour)
	if err != nil {
		t.Fatalf("Generate() failed: %v", err)
	}

	tamperedToken := token + "tamper"
	_, err = jwt.Validate(tamperedToken, secret)
	if err == nil {
		t.Errorf("expected error for tampered token, got nil")
	}
}
