package domain_test

import (
	"testing"

	"github.com/amarnathdbg101-coder/GoProjectStructure/internal/domain"
)

func TestCreateUserRequest_Validate(t *testing.T) {
	tests := []struct {
		name    string
		req     domain.CreateUserRequest
		wantErr bool
	}{
		{
			name: "Valid request",
			req: domain.CreateUserRequest{
				Email:    "test@example.com",
				Password: "password123",
				FullName: "Test User",
				Role:     "user",
			},
			wantErr: false,
		},
		{
			name: "Invalid email",
			req: domain.CreateUserRequest{
				Email:    "invalid-email",
				Password: "password123",
				FullName: "Test User",
			},
			wantErr: true,
		},
		{
			name: "Short password",
			req: domain.CreateUserRequest{
				Email:    "test@example.com",
				Password: "123",
				FullName: "Test User",
			},
			wantErr: true,
		},
		{
			name: "Missing name",
			req: domain.CreateUserRequest{
				Email:    "test@example.com",
				Password: "password123",
				FullName: "   ",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.req.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr = %v", err, tt.wantErr)
			}
		})
	}
}

func TestLoginRequest_Validate(t *testing.T) {
	valid := domain.LoginRequest{Email: "user@example.com", Password: "secretpassword"}
	if err := valid.Validate(); err != nil {
		t.Errorf("expected valid, got: %v", err)
	}

	invalid := domain.LoginRequest{Email: "bademail", Password: ""}
	if err := invalid.Validate(); err == nil {
		t.Errorf("expected validation error, got nil")
	}
}
