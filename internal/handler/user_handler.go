// Package handler provides HTTP endpoints and request decoding.
package handler

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/amarnathdbg101-coder/GoProjectStructure/internal/domain"
	"github.com/amarnathdbg101-coder/GoProjectStructure/internal/middleware"
	"github.com/amarnathdbg101-coder/GoProjectStructure/internal/service"
	"github.com/amarnathdbg101-coder/GoProjectStructure/pkg/response"
	"github.com/amarnathdbg101-coder/GoProjectStructure/pkg/validator"
	"github.com/go-chi/chi/v5"
)

// UserHandler manages HTTP endpoints related to user actions.
type UserHandler struct {
	svc       service.UserService
	jwtSecret string
}

// NewUserHandler constructs a UserHandler with UserService and JWT secret.
func NewUserHandler(svc service.UserService, jwtSecret string) *UserHandler {
	return &UserHandler{
		svc:       svc,
		jwtSecret: jwtSecret,
	}
}

// Register handles user registration POST /api/v1/users/register
func (h *UserHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req domain.CreateUserRequest

	if err := response.DecodeJSON(w, r, &req, 1048576); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	user, err := h.svc.Register(r.Context(), req)
	if err != nil {
		var valErr *validator.ValidationError
		switch {
		case errors.As(err, &valErr):
			response.JSON(w, http.StatusUnprocessableEntity, map[string]any{
				"success": false,
				"error":   "Validation failed",
				"details": valErr.Errors,
			})
		case errors.Is(err, domain.ErrEmailAlreadyExists):
			response.Error(w, http.StatusConflict, "Email is already registered")
		default:
			response.Error(w, http.StatusInternalServerError, "Failed to register user")
		}
		return
	}

	response.Created(w, "User registered successfully", user)
}

// Login handles user authentication POST /api/v1/users/login
func (h *UserHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req domain.LoginRequest

	if err := response.DecodeJSON(w, r, &req, 1048576); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	res, err := h.svc.Login(r.Context(), req, h.jwtSecret)
	if err != nil {
		var valErr *validator.ValidationError
		switch {
		case errors.As(err, &valErr):
			response.JSON(w, http.StatusUnprocessableEntity, map[string]any{
				"success": false,
				"error":   "Validation failed",
				"details": valErr.Errors,
			})
		case errors.Is(err, domain.ErrInvalidCredentials):
			response.Error(w, http.StatusUnauthorized, "Invalid email or password")
		default:
			response.Error(w, http.StatusInternalServerError, "Login failed")
		}
		return
	}

	response.Success(w, "Login successful", res)
}

// Me handles GET /api/v1/users/me (protected route)
func (h *UserHandler) Me(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	user, err := h.svc.GetByID(r.Context(), userID)
	if err != nil {
		if errors.Is(err, domain.ErrUserNotFound) {
			response.Error(w, http.StatusNotFound, "User not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, "Failed to retrieve user profile")
		return
	}

	response.Success(w, "Profile retrieved successfully", user)
}

// GetByID handles GET /api/v1/users/{id}
func (h *UserHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || id <= 0 {
		response.Error(w, http.StatusBadRequest, "Invalid user ID parameter")
		return
	}

	user, err := h.svc.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, domain.ErrUserNotFound) {
			response.Error(w, http.StatusNotFound, "User not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, "Failed to retrieve user")
		return
	}

	response.Success(w, "User retrieved successfully", user)
}

// List handles GET /api/v1/users?page=1&limit=10
func (h *UserHandler) List(w http.ResponseWriter, r *http.Request) {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))

	users, total, err := h.svc.List(r.Context(), page, limit)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to retrieve users list")
		return
	}

	response.Success(w, "Users retrieved successfully", map[string]any{
		"items": users,
		"total": total,
	})
}
