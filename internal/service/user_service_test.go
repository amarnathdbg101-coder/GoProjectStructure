package service

import (
	"context"
	"testing"
	"time"

	"github.com/amarnathdbg101-coder/GoProjectStructure/internal/domain"
)

type fakeUserRepo struct {
	users  map[string]*domain.User
	nextID int64
}

func newFakeUserRepo() *fakeUserRepo {
	return &fakeUserRepo{users: make(map[string]*domain.User), nextID: 1}
}

func (f *fakeUserRepo) Create(_ context.Context, user *domain.User) error {
	if _, exists := f.users[user.Email]; exists {
		return domain.ErrEmailAlreadyExists
	}
	user.ID = f.nextID
	f.nextID++
	now := time.Now()
	user.CreatedAt = now
	user.UpdatedAt = now
	cp := *user
	f.users[user.Email] = &cp
	return nil
}

func (f *fakeUserRepo) GetByID(_ context.Context, id int64) (*domain.User, error) {
	for _, u := range f.users {
		if u.ID == id {
			cp := *u
			return &cp, nil
		}
	}
	return nil, domain.ErrUserNotFound
}

func (f *fakeUserRepo) GetByEmail(_ context.Context, email string) (*domain.User, error) {
	u, ok := f.users[email]
	if !ok {
		return nil, domain.ErrUserNotFound
	}
	cp := *u
	return &cp, nil
}

func (f *fakeUserRepo) List(_ context.Context, limit, offset int64) ([]*domain.User, int, error) {
	out := make([]*domain.User, 0, len(f.users))
	for _, u := range f.users {
		cp := *u
		out = append(out, &cp)
	}
	return out, len(out), nil
}

func TestUserRegisterAndLogin(t *testing.T) {
	svc := NewUserService(newFakeUserRepo(), "test-secret-key-at-least-32-characters-long")
	ctx := context.Background()

	registered, err := svc.Register(ctx, domain.CreateUserRequest{
		Email:    "  User@Example.com ",
		Password: "StrongPassword123!",
		FullName: "Test User",
	})
	if err != nil {
		t.Fatalf("register failed: %v", err)
	}
	if registered.Email != "user@example.com" {
		t.Fatalf("expected normalized email, got %q", registered.Email)
	}
	if registered.Role != "user" {
		t.Fatalf("expected default role 'user', got %q", registered.Role)
	}

	loginResp, err := svc.Login(ctx, domain.LoginRequest{
		Email:    "user@example.com",
		Password: "StrongPassword123!",
	})
	if err != nil {
		t.Fatalf("login failed: %v", err)
	}
	if loginResp.Token == "" {
		t.Fatal("expected non-empty JWT token")
	}

	if _, err := svc.Login(ctx, domain.LoginRequest{
		Email:    "user@example.com",
		Password: "WrongPassword!",
	}); err == nil {
		t.Fatal("expected login with wrong password to fail")
	}
}
