package handler

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/amarnathdbg101-coder/GoProjectStructure/internal/domain"
	"github.com/amarnathdbg101-coder/GoProjectStructure/internal/service"
	"github.com/amarnathdbg101-coder/GoProjectStructure/pkg/middleware"
	"github.com/amarnathdbg101-coder/GoProjectStructure/pkg/response"
	"github.com/amarnathdbg101-coder/GoProjectStructure/pkg/validator"
	"github.com/amarnathdbg101-coder/gox/docx"
)

type UserHandler struct {
	svc service.UserService
}

func NewUserHandler(svc service.UserService) *UserHandler {
	return &UserHandler{svc: svc}
}

func (h *UserHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req domain.CreateUserRequest
	if err := response.DecodeJSON(w, r, &req, 1048576); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	user, err := h.svc.Register(r.Context(), req)
	if err != nil {
		if writeValidationError(w, err) {
			return
		}
		if errors.Is(err, domain.ErrEmailAlreadyExists) {
			response.Error(w, http.StatusConflict, "Email is already registered")
			return
		}
		slog.Error("register user failed", "error", err)
		response.Error(w, http.StatusInternalServerError, "Failed to register user")
		return
	}
	response.Created(w, "User registered successfully", user)
}

func (h *UserHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req domain.LoginRequest
	if err := response.DecodeJSON(w, r, &req, 1048576); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	result, err := h.svc.Login(r.Context(), req)
	if err != nil {
		if writeValidationError(w, err) {
			return
		}
		if errors.Is(err, domain.ErrInvalidCredentials) {
			response.Error(w, http.StatusUnauthorized, "Invalid email or password")
			return
		}
		slog.Error("login failed", "error", err)
		response.Error(w, http.StatusInternalServerError, "Login failed")
		return
	}
	response.Success(w, "Login successful", result)
}

func (h *UserHandler) Me(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	user, err := h.svc.GetByID(r.Context(), userID)
	if err != nil {
		writeUserLookupError(w, err)
		return
	}
	response.Success(w, "Profile retrieved successfully", user)
}

func (h *UserHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		response.Error(w, http.StatusBadRequest, "Invalid user ID parameter")
		return
	}
	user, err := h.svc.GetByID(r.Context(), id)
	if err != nil {
		writeUserLookupError(w, err)
		return
	}
	response.Success(w, "User retrieved successfully", user)
}

func (h *UserHandler) List(w http.ResponseWriter, r *http.Request) {
	page, err := queryInt(r, "page", 1)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid page parameter")
		return
	}
	limit, err := queryInt(r, "limit", 10)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid limit parameter")
		return
	}
	users, total, err := h.svc.List(r.Context(), page, limit)
	if err != nil {
		if errors.Is(err, domain.ErrInvalidInput) {
			response.Error(w, http.StatusBadRequest, "Invalid pagination parameters")
			return
		}
		slog.Error("list users failed", "error", err)
		response.Error(w, http.StatusInternalServerError, "Failed to retrieve users")
		return
	}
	response.Success(w, "Users retrieved successfully", map[string]any{
		"items": users,
		"total": total,
	})
}

func (h *UserHandler) ExportPDF(w http.ResponseWriter, r *http.Request) {
	users, _, err := h.svc.List(r.Context(), 1, 100)
	if err != nil {
		slog.Error("fetch users for PDF failed", "error", err)
		response.Error(w, http.StatusInternalServerError, "Failed to fetch users for PDF export")
		return
	}
	pdf := docx.NewPDF()
	pdf.SetFont(docx.FontHelveticaBold)
	pdf.SetFontSize(18)
	pdf.DrawText(50, 40, "Users Report")
	pdf.SetFont(docx.FontHelvetica)
	pdf.SetFontSize(10)
	pdf.DrawLine(50, 55, 550, 55)
	headers := []string{"ID", "Email", "Full Name", "Role"}
	rows := make([][]string, len(users))
	for i, user := range users {
		rows[i] = []string{
			strconv.FormatInt(user.ID, 10),
			user.Email,
			user.FullName,
			user.Role,
		}
	}
	pdf.DrawTable(50, 70, headers, rows, []float64{50, 200, 150, 100})
	pdf.DrawPageNumbers()
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", "attachment; filename=\"users_report.pdf\"")
	w.WriteHeader(http.StatusOK)
	if _, err := w.Write(pdf.Bytes()); err != nil {
		slog.Warn("write PDF response failed", "error", err)
	}
}

func writeValidationError(w http.ResponseWriter, err error) bool {
	var validationErrors *validator.ValidationErrors
	if !errors.As(err, &validationErrors) {
		return false
	}
	response.ErrorWithDetails(w, http.StatusUnprocessableEntity, validationErrors.Error(), validationErrors.Fields)
	return true
}

func writeUserLookupError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrUserNotFound):
		response.Error(w, http.StatusNotFound, "User not found")
	default:
		slog.Error("user lookup failed", "error", err)
		response.Error(w, http.StatusInternalServerError, "Failed to retrieve user")
	}
}

func queryInt(r *http.Request, key string, fallback int) (int, error) {
	raw := r.URL.Query().Get(key)
	if raw == "" {
		return fallback, nil
	}
	value, err := strconv.Atoi(raw)
	if err != nil || value < 1 {
		return 0, fmt.Errorf("invalid %s", key)
	}
	return value, nil
}
