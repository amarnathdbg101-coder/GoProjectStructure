package validator_test

import (
	"testing"

	"github.com/amarnathdbg101-coder/GoProjectStructure/pkg/validator"
)

type TestUser struct {
	Email    string `validate:"required,email"`
	Password string `validate:"required,min=6"`
	Age      int    `validate:"min=18"`
}

func TestValidateStruct(t *testing.T) {
	// Valid struct
	valid := TestUser{
		Email:    "test@example.com",
		Password: "password123",
		Age:      21,
	}
	if err := validator.ValidateStruct(valid); err != nil {
		t.Errorf("expected valid struct, got error: %v", err)
	}

	// Invalid struct
	invalid := TestUser{
		Email:    "not-an-email",
		Password: "123",
		Age:      15,
	}
	err := validator.ValidateStruct(invalid)
	if err == nil {
		t.Fatalf("expected validation error, got nil")
	}

	valErr, ok := err.(*validator.ValidationError)
	if !ok {
		t.Fatalf("expected *validator.ValidationError, got %T", err)
	}

	if _, ok := valErr.Errors["email"]; !ok {
		t.Errorf("expected error for 'email'")
	}
	if _, ok := valErr.Errors["password"]; !ok {
		t.Errorf("expected error for 'password'")
	}
	if _, ok := valErr.Errors["age"]; !ok {
		t.Errorf("expected error for 'age'")
	}
}
