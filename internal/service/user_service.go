package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/amarnathdbg101-coder/GoProjectStructure/internal/domain"
	"github.com/amarnathdbg101-coder/GoProjectStructure/internal/repository"
	"github.com/amarnathdbg101-coder/gox/authx"
)

type UserService interface {
	Register(ctx context.Context, req domain.CreateUserRequest) (*domain.UserResponse, error)
	Login(ctx context.Context, req domain.LoginRequest) (*domain.LoginResponse, error)
	GetByID(ctx context.Context, id int64) (*domain.UserResponse, error)
	List(ctx context.Context, page, pageSize int) ([]*domain.UserResponse, int, error)
}

type userService struct {
	repo      repository.UserRepository
	jwtSecret string
}

func NewUserService(repo repository.UserRepository, jwtSecret string) UserService {
	return &userService{repo: repo, jwtSecret: jwtSecret}
}

func (s *userService) Register(ctx context.Context, req domain.CreateUserRequest) (*domain.UserResponse, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	hashedPassword, err := authx.HashPassword(req.Password)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}
	user := &domain.User{
		Email:        req.Email,
		PasswordHash: hashedPassword,
		FullName:     req.FullName,
		Role:         "user",
	}
	if err := s.repo.Create(ctx, user); err != nil {
		return nil, fmt.Errorf("create user: %w", err)
	}
	return user.ToResponse(), nil
}

func (s *userService) Login(ctx context.Context, req domain.LoginRequest) (*domain.LoginResponse, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	user, err := s.repo.GetByEmail(ctx, req.Email)
	if err != nil {
		if errors.Is(err, domain.ErrUserNotFound) {
			return nil, domain.ErrInvalidCredentials
		}
		return nil, fmt.Errorf("find user for login: %w", err)
	}
	if err := authx.VerifyPassword(req.Password, user.PasswordHash); err != nil {
		return nil, domain.ErrInvalidCredentials
	}

	now := time.Now()
	token, err := authx.SignToken([]byte(s.jwtSecret), authx.Claims{
		ExpiresAt: now.Add(72 * time.Hour).Unix(),
		IssuedAt:  now.Unix(),
		Extra: map[string]any{
			"user_id": user.ID,
			"email":   user.Email,
			"role":    user.Role,
		},
	})
	if err != nil {
		return nil, fmt.Errorf("sign login token: %w", err)
	}
	return &domain.LoginResponse{Token: token, User: user.ToResponse()}, nil
}

func (s *userService) GetByID(ctx context.Context, id int64) (*domain.UserResponse, error) {
	user, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return user.ToResponse(), nil
}

func (s *userService) List(ctx context.Context, page, pageSize int) ([]*domain.UserResponse, int, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 10
	}
	if pageSize > 100 {
		pageSize = 100
	}
	if page > 1_000_000 {
		return nil, 0, domain.ErrInvalidInput
	}

	users, total, err := s.repo.List(ctx, int64(pageSize), int64((page-1)*pageSize))
	if err != nil {
		return nil, 0, err
	}
	responses := make([]*domain.UserResponse, len(users))
	for i, user := range users {
		responses[i] = user.ToResponse()
	}
	return responses, total, nil
}
