// Package service implements application business logic and orchestration.
package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/amarnathdbg101-coder/GoProjectStructure/internal/domain"
	"github.com/amarnathdbg101-coder/GoProjectStructure/internal/repository"
	"github.com/amarnathdbg101-coder/GoProjectStructure/pkg/jwt"
	"golang.org/x/crypto/bcrypt"
)

// UserService defines business logic operations for managing and authenticating users.
type UserService interface {
	Register(ctx context.Context, req domain.CreateUserRequest) (*domain.UserResponse, error)
	Login(ctx context.Context, req domain.LoginRequest, jwtSecret string) (*domain.LoginResponse, error)
	GetByID(ctx context.Context, id int64) (*domain.UserResponse, error)
	List(ctx context.Context, page, pageSize int) ([]*domain.UserResponse, int, error)
}

type userService struct {
	repo repository.UserRepository
}

// NewUserService constructs a UserService with its required repository dependency.
func NewUserService(repo repository.UserRepository) UserService {
	return &userService{repo: repo}
}

// Register validates user input, hashes the password using bcrypt, and stores the user.
func (s *userService) Register(ctx context.Context, req domain.CreateUserRequest) (*domain.UserResponse, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}

	existing, err := s.repo.GetByEmail(ctx, req.Email)
	if err != nil && !errors.Is(err, domain.ErrUserNotFound) {
		return nil, fmt.Errorf("service: check existing email error: %w", err)
	}
	if existing != nil {
		return nil, domain.ErrEmailAlreadyExists
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), 12)
	if err != nil {
		return nil, fmt.Errorf("service: failed to hash password: %w", err)
	}

	user := &domain.User{
		Email:        req.Email,
		PasswordHash: string(hashedPassword),
		FullName:     req.FullName,
		Role:         req.Role,
	}

	if err := s.repo.Create(ctx, user); err != nil {
		return nil, fmt.Errorf("service: create user error: %w", err)
	}

	return user.ToResponse(), nil
}

// Login verifies email and password, returning a signed JWT token on success.
func (s *userService) Login(ctx context.Context, req domain.LoginRequest, jwtSecret string) (*domain.LoginResponse, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}

	user, err := s.repo.GetByEmail(ctx, req.Email)
	if err != nil {
		if errors.Is(err, domain.ErrUserNotFound) {
			return nil, domain.ErrInvalidCredentials
		}
		return nil, fmt.Errorf("service: query user error: %w", err)
	}

	// Verify password hash against input
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		return nil, domain.ErrInvalidCredentials
	}

	// Generate 72-hour JWT token
	token, err := jwt.Generate(user.ID, user.Email, user.Role, jwtSecret, 72*time.Hour)
	if err != nil {
		return nil, fmt.Errorf("service: failed to generate jwt: %w", err)
	}

	return &domain.LoginResponse{
		Token: token,
		User:  user.ToResponse(),
	}, nil
}

// GetByID finds user by ID and converts to client response DTO.
func (s *userService) GetByID(ctx context.Context, id int64) (*domain.UserResponse, error) {
	user, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return user.ToResponse(), nil
}

// List returns a paginated list of user response DTOs along with total count.
func (s *userService) List(ctx context.Context, page, pageSize int) ([]*domain.UserResponse, int, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}
	offset := (page - 1) * pageSize

	users, total, err := s.repo.List(ctx, pageSize, offset)
	if err != nil {
		return nil, 0, err
	}

	responses := make([]*domain.UserResponse, len(users))
	for i, u := range users {
		responses[i] = u.ToResponse()
	}

	return responses, total, nil
}
