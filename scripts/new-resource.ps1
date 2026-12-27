param(
    [Parameter(Mandatory = $true)]
    [ValidateNotNullOrEmpty()]
    [string]$Name
)

$ErrorActionPreference = "Stop"
if ($Name -notmatch '^[A-Za-z][A-Za-z0-9]*$') {
    throw "Resource name must be a Go identifier containing only letters and digits, starting with a letter."
}

$ProjectRoot = Split-Path -Parent $PSScriptRoot
Push-Location $ProjectRoot
try {
    $PascalName = $Name.Substring(0, 1).ToUpperInvariant() + $Name.Substring(1)
    $SnakeName = [regex]::Replace($Name, '([A-Z]+)([A-Z][a-z])', '$1_$2')
    $SnakeName = [regex]::Replace($SnakeName, '([a-z0-9])([A-Z])', '$1_$2').ToLowerInvariant()
    if ($SnakeName -match '([^aeiou])y$') {
        $PluralName = $SnakeName.Substring(0, $SnakeName.Length - 1) + "ies"
    } elseif ($SnakeName -match '(s|x|z|ch|sh)$') {
        $PluralName = $SnakeName + "es"
    } else {
        $PluralName = $SnakeName + "s"
    }

    $Timestamp = Get-Date -Format "yyyyMMddHHmmssfff"
    $MigrationName = "${Timestamp}_create_${PluralName}_table"
    $MigrationUpPath = Join-Path "migrations" "$MigrationName.up.sql"
    $MigrationDownPath = Join-Path "migrations" "$MigrationName.down.sql"
    $Paths = @(
        (Join-Path "internal\domain" "$SnakeName.go"),
        (Join-Path "internal\repository" "${SnakeName}_repository.go"),
        (Join-Path "internal\service" "${SnakeName}_service.go"),
        (Join-Path "internal\handler" "${SnakeName}_handler.go"),
        $MigrationUpPath,
        $MigrationDownPath
    )
    foreach ($Path in $Paths) {
        if (Test-Path -LiteralPath $Path) {
            throw "Refusing to overwrite existing file: $Path"
        }
    }

    $RouterPath = "internal\routes\router.go"
    $RouterContent = [IO.File]::ReadAllText((Resolve-Path -LiteralPath $RouterPath))
    $Marker = "`t`t// generated resource registrations"
    if (-not $RouterContent.Contains($Marker)) {
        throw "Could not find the resource registration marker in $RouterPath."
    }
    $Registration = "Register${PascalName}Routes"
    if ($RouterContent.Contains("handler.$Registration(mux,")) {
        throw "Routes for $PascalName are already registered."
    }

    $DomainTemplate = @'
package domain

import (
	"errors"
	"strings"
	"time"

	"github.com/amarnathdbg101-coder/GoProjectStructure/pkg/validator"
)

var Err__NAME__NotFound = errors.New("__SNAKE__ not found")

type __NAME__ struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Create__NAME__Request struct {
	Name string `json:"name" validate:"required,min=2,max=255"`
}

func (r *Create__NAME__Request) Validate() error {
	r.Name = strings.TrimSpace(r.Name)
	return validator.Struct(r)
}
'@

    $RepositoryTemplate = @'
package repository

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/amarnathdbg101-coder/GoProjectStructure/internal/domain"
	"github.com/amarnathdbg101-coder/gox/dbx"
)

type __NAME__Repository interface {
	Create(context.Context, *domain.__NAME__) error
	GetByID(context.Context, int64) (*domain.__NAME__, error)
	List(context.Context, int64, int64) ([]*domain.__NAME__, int, error)
}

type sql__NAME__Repository struct {
	db *sql.DB
}

func New__NAME__Repository(db *sql.DB) __NAME__Repository {
	return &sql__NAME__Repository{db: db}
}

func (r *sql__NAME__Repository) Create(ctx context.Context, item *domain.__NAME__) error {
	const query = `INSERT INTO __PLURAL__ (name) VALUES ($1) RETURNING id, created_at, updated_at`
	err := r.db.QueryRowContext(ctx, query, item.Name).Scan(&item.ID, &item.CreatedAt, &item.UpdatedAt)
	if err != nil {
		return fmt.Errorf("insert __SNAKE__: %w", err)
	}
	return nil
}

func (r *sql__NAME__Repository) GetByID(ctx context.Context, id int64) (*domain.__NAME__, error) {
	const query = `SELECT id, name, created_at, updated_at FROM __PLURAL__ WHERE id = $1`
	var item domain.__NAME__
	err := r.db.QueryRowContext(ctx, query, id).Scan(&item.ID, &item.Name, &item.CreatedAt, &item.UpdatedAt)
	if dbx.IsNotFound(err) {
		return nil, domain.Err__NAME__NotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get __SNAKE__: %w", err)
	}
	return &item, nil
}

func (r *sql__NAME__Repository) List(ctx context.Context, limit, offset int64) ([]*domain.__NAME__, int, error) {
	var total int
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM __PLURAL__`).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count __PLURAL__: %w", err)
	}
	rows, err := r.db.QueryContext(ctx, `SELECT id, name, created_at, updated_at FROM __PLURAL__ ORDER BY id DESC LIMIT $1 OFFSET $2`, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("list __PLURAL__: %w", err)
	}
	defer rows.Close()

	items := make([]*domain.__NAME__, 0)
	for rows.Next() {
		var item domain.__NAME__
		if err := rows.Scan(&item.ID, &item.Name, &item.CreatedAt, &item.UpdatedAt); err != nil {
			return nil, 0, fmt.Errorf("scan __SNAKE__ row: %w", err)
		}
		items = append(items, &item)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate __SNAKE__ rows: %w", err)
	}
	return items, total, nil
}
'@

    $ServiceTemplate = @'
package service

import (
	"context"

	"github.com/amarnathdbg101-coder/GoProjectStructure/internal/domain"
	"github.com/amarnathdbg101-coder/GoProjectStructure/internal/repository"
)

type __NAME__Service interface {
	Create(context.Context, domain.Create__NAME__Request) (*domain.__NAME__, error)
	GetByID(context.Context, int64) (*domain.__NAME__, error)
	List(context.Context, int, int) ([]*domain.__NAME__, int, error)
}

type __snake__Service struct {
	repo repository.__NAME__Repository
}

func New__NAME__Service(repo repository.__NAME__Repository) __NAME__Service {
	return &__snake__Service{repo: repo}
}

func (s *__snake__Service) Create(ctx context.Context, req domain.Create__NAME__Request) (*domain.__NAME__, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	item := &domain.__NAME__{Name: req.Name}
	if err := s.repo.Create(ctx, item); err != nil {
		return nil, err
	}
	return item, nil
}

func (s *__snake__Service) GetByID(ctx context.Context, id int64) (*domain.__NAME__, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *__snake__Service) List(ctx context.Context, page, pageSize int) ([]*domain.__NAME__, int, error) {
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
	return s.repo.List(ctx, int64(pageSize), int64((page-1)*pageSize))
}
'@

    $HandlerTemplate = @'
package handler

import (
	"errors"
	"database/sql"
	"log/slog"
	"math"
	"net/http"
	"strconv"

	"github.com/amarnathdbg101-coder/GoProjectStructure/internal/domain"
	"github.com/amarnathdbg101-coder/GoProjectStructure/internal/repository"
	"github.com/amarnathdbg101-coder/GoProjectStructure/internal/service"
	"github.com/amarnathdbg101-coder/GoProjectStructure/pkg/middleware"
	"github.com/amarnathdbg101-coder/GoProjectStructure/pkg/response"
	"github.com/amarnathdbg101-coder/GoProjectStructure/pkg/validator"
)

type __NAME__Handler struct {
	service __SERVICE_TYPE__
}

func New__NAME__Handler(svc __SERVICE_TYPE__) *__NAME__Handler {
	return &__NAME__Handler{service: svc}
}

func Register__NAME__Routes(mux *http.ServeMux, db *sql.DB, jwtSecret string) {
	repo := repository.New__NAME__Repository(db)
	svc := service.New__NAME__Service(repo)
	h := New__NAME__Handler(svc)
	auth := middleware.RequireAuth(jwtSecret)
	base := "/api/v1/__PLURAL__"
	mux.Handle("POST "+base, auth(http.HandlerFunc(h.Create)))
	mux.Handle("GET "+base, auth(http.HandlerFunc(h.List)))
	mux.Handle("GET "+base+"/{id}", auth(http.HandlerFunc(h.GetByID)))
}

func (h *__NAME__Handler) Create(w http.ResponseWriter, r *http.Request) {
	var req domain.Create__NAME__Request
	if err := response.DecodeJSON(w, r, &req, 1048576); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	item, err := h.service.Create(r.Context(), req)
	if err != nil {
		var validationErrors *validator.ValidationErrors
		if errors.As(err, &validationErrors) {
			response.ErrorWithDetails(w, http.StatusUnprocessableEntity, validationErrors.Error(), validationErrors.Fields)
			return
		}
		slog.Error("create __SNAKE__ failed", "error", err)
		response.Error(w, http.StatusInternalServerError, "Failed to create __SNAKE__")
		return
	}
	response.Created(w, "__NAME__ created successfully", item)
}

func (h *__NAME__Handler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		response.Error(w, http.StatusBadRequest, "Invalid ID")
		return
	}
	item, err := h.service.GetByID(r.Context(), id)
	if errors.Is(err, domain.Err__NAME__NotFound) {
		response.Error(w, http.StatusNotFound, "__NAME__ not found")
		return
	}
	if err != nil {
		slog.Error("get __SNAKE__ failed", "error", err)
		response.Error(w, http.StatusInternalServerError, "Failed to retrieve __SNAKE__")
		return
	}
	response.Success(w, "__NAME__ retrieved", item)
}

func (h *__NAME__Handler) List(w http.ResponseWriter, r *http.Request) {
	page, err := parsePage(r.URL.Query().Get("page"), 1)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid page parameter")
		return
	}
	limit, err := parsePage(r.URL.Query().Get("limit"), 10)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid limit parameter")
		return
	}
	items, total, err := h.service.List(r.Context(), page, limit)
	if err != nil {
		if errors.Is(err, domain.ErrInvalidInput) {
			response.Error(w, http.StatusBadRequest, "Invalid pagination parameters")
			return
		}
		slog.Error("list __plural__ failed", "error", err)
		response.Error(w, http.StatusInternalServerError, "Failed to list __plural__")
		return
	}
	response.Success(w, "__Plural__ retrieved", map[string]any{"items": items, "total": total})
}

func parsePage(raw string, fallback int) (int, error) {
	if raw == "" {
		return fallback, nil
	}
	value, err := strconv.Atoi(raw)
	if err != nil || value < 1 {
		return 0, errors.New("must be a positive integer")
	}
	if value > math.MaxInt/100 {
		return 0, errors.New("page is too large")
	}
	return value, nil
}
'@

    $DomainTemplate = $DomainTemplate.Replace("__NAME__", $PascalName).Replace("__SNAKE__", $SnakeName)
    $RepositoryTemplate = $RepositoryTemplate.Replace("__NAME__", $PascalName).Replace("__SNAKE__", $SnakeName).Replace("__PLURAL__", $PluralName)
    $ServiceTemplate = $ServiceTemplate.Replace("__NAME__", $PascalName).Replace("__snake__", $SnakeName)
    $HandlerTemplate = $HandlerTemplate.Replace("__NAME__", $PascalName).Replace("__SNAKE__", $SnakeName).Replace("__PLURAL__", $PluralName).Replace("__Plural__", $PascalName + "s").Replace("__plural__", $PluralName)
    $HandlerTemplate = $HandlerTemplate.Replace("__SERVICE_TYPE__", "service.$($PascalName)Service")
    $UpSQL = @"
CREATE TABLE IF NOT EXISTS $PluralName (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
"@
    $DownSQL = "DROP TABLE IF EXISTS $PluralName;`n"

    $UTF8NoBOM = New-Object System.Text.UTF8Encoding($false)
    $GeneratedFiles = @(
        [pscustomobject]@{ Path = $Paths[0]; Content = $DomainTemplate },
        [pscustomobject]@{ Path = $Paths[1]; Content = $RepositoryTemplate },
        [pscustomobject]@{ Path = $Paths[2]; Content = $ServiceTemplate },
        [pscustomobject]@{ Path = $Paths[3]; Content = $HandlerTemplate },
        [pscustomobject]@{ Path = $MigrationUpPath; Content = $UpSQL },
        [pscustomobject]@{ Path = $MigrationDownPath; Content = $DownSQL }
    )
    foreach ($File in $GeneratedFiles) {
        [IO.File]::WriteAllText((Join-Path $ProjectRoot $File.Path), $File.Content, $UTF8NoBOM)
    }
    $RouteLine = "`t`thandler.$Registration(mux, db, cfg.JWTSecret.Reveal())"
    [IO.File]::WriteAllText(
        (Join-Path $ProjectRoot $RouterPath),
        $RouterContent.Replace($Marker, "$RouteLine`r`n$Marker"),
        $UTF8NoBOM
    )

    Write-Host "Created $PascalName resource and registered protected routes:" -ForegroundColor Green
    foreach ($Path in $Paths) {
        Write-Host "  $Path"
    }
} finally {
    Pop-Location
}
