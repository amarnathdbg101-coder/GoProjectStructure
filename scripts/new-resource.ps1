# PowerShell 1-Click Clean Architecture Resource Scaffolder
param (
    [Parameter(Mandatory=$true, Position=0)]
    [string]$Name
)

$Entity = $Name.Substring(0,1).ToUpper() + $Name.Substring(1)
$Lower = $Name.ToLower()
$Plural = $Lower + "s"

Write-Host "=================================================" -ForegroundColor Cyan
Write-Host "  Scaffolding New Clean Architecture Resource: $Entity" -ForegroundColor Cyan
Write-Host "=================================================" -ForegroundColor Cyan

# 1. Domain Model
$DomainFile = "internal/domain/$Lower.go"
$DomainContent = @"
package domain

import (
	"strings"
	"time"
)

// $Entity represents the database entity for $Plural.
type $Entity struct {
	ID        int64     `json:"id"`
	Title     string    `json:"title"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Create${Entity}Request payload.
type Create${Entity}Request struct {
	Title string `json:"title"`
}

func (r *Create${Entity}Request) Validate() error {
	r.Title = strings.TrimSpace(r.Title)
	if r.Title == "" {
		return ErrInvalidInput
	}
	return nil
}
"@
Set-Content -Path $DomainFile -Value $DomainContent -Encoding UTF8
Write-Host "[CREATED] $DomainFile" -ForegroundColor Green

# 2. Repository
$RepoFile = "internal/repository/${Lower}_repository.go"
$RepoContent = @"
package repository

import (
	"context"
	"fmt"

	"github.com/amarnathdbg101-coder/GoProjectStructure/internal/domain"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ${Entity}Repository interface {
	Create(ctx context.Context, item *domain.$Entity) error
	GetByID(ctx context.Context, id int64) (*domain.$Entity, error)
	List(ctx context.Context, limit, offset int) ([]*domain.$Entity, int, error)
}

type pgx${Entity}Repository struct {
	pool *pgxpool.Pool
}

func New${Entity}Repository(pool *pgxpool.Pool) ${Entity}Repository {
	return &pgx${Entity}Repository{pool: pool}
}

func (r *pgx${Entity}Repository) Create(ctx context.Context, item *domain.$Entity) error {
	query := `INSERT INTO $Plural (title, created_at, updated_at) VALUES ($1, NOW(), NOW()) RETURNING id, created_at, updated_at;`
	return r.pool.QueryRow(ctx, query, item.Title).Scan(&item.ID, &item.CreatedAt, &item.UpdatedAt)
}

func (r *pgx${Entity}Repository) GetByID(ctx context.Context, id int64) (*domain.$Entity, error) {
	query := `SELECT id, title, created_at, updated_at FROM $Plural WHERE id = $1;`
	var item domain.$Entity
	err := r.pool.QueryRow(ctx, query, id).Scan(&item.ID, &item.Title, &item.CreatedAt, &item.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("repository: get $Lower by id: %w", err)
	}
	return &item, nil
}

func (r *pgx${Entity}Repository) List(ctx context.Context, limit, offset int) ([]*domain.$Entity, int, error) {
	query := `SELECT id, title, created_at, updated_at FROM $Plural ORDER BY id DESC LIMIT $1 OFFSET $2;`
	rows, err := r.pool.Query(ctx, query, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var items []*domain.$Entity
	for rows.Next() {
		var item domain.$Entity
		if err := rows.Scan(&item.ID, &item.Title, &item.CreatedAt, &item.UpdatedAt); err != nil {
			return nil, 0, err
		}
		items = append(items, &item)
	}
	return items, len(items), rows.Err()
}
"@
Set-Content -Path $RepoFile -Value $RepoContent -Encoding UTF8
Write-Host "[CREATED] $RepoFile" -ForegroundColor Green

# 3. Service
$ServiceFile = "internal/service/${Lower}_service.go"
$ServiceContent = @"
package service

import (
	"context"

	"github.com/amarnathdbg101-coder/GoProjectStructure/internal/domain"
	"github.com/amarnathdbg101-coder/GoProjectStructure/internal/repository"
)

type ${Entity}Service interface {
	Create(ctx context.Context, req domain.Create${Entity}Request) (*domain.$Entity, error)
	GetByID(ctx context.Context, id int64) (*domain.$Entity, error)
	List(ctx context.Context, page, pageSize int) ([]*domain.$Entity, int, error)
}

type ${Lower}Service struct {
	repo repository.${Entity}Repository
}

func New${Entity}Service(repo repository.${Entity}Repository) ${Entity}Service {
	return &${Lower}Service{repo: repo}
}

func (s *${Lower}Service) Create(ctx context.Context, req domain.Create${Entity}Request) (*domain.$Entity, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	item := &domain.$Entity{Title: req.Title}
	if err := s.repo.Create(ctx, item); err != nil {
		return nil, err
	}
	return item, nil
}

func (s *${Lower}Service) GetByID(ctx context.Context, id int64) (*domain.$Entity, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *${Lower}Service) List(ctx context.Context, page, pageSize int) ([]*domain.$Entity, int, error) {
	if page < 1 { page = 1 }
	if pageSize < 1 || pageSize > 100 { pageSize = 10 }
	offset := (page - 1) * pageSize
	return s.repo.List(ctx, pageSize, offset)
}
"@
Set-Content -Path $ServiceFile -Value $ServiceContent -Encoding UTF8
Write-Host "[CREATED] $ServiceFile" -ForegroundColor Green

# 4. Handler
$HandlerFile = "internal/handler/${Lower}_handler.go"
$HandlerContent = @"
package handler

import (
	"net/http"
	"strconv"

	"github.com/amarnathdbg101-coder/GoProjectStructure/internal/domain"
	"github.com/amarnathdbg101-coder/GoProjectStructure/internal/service"
	"github.com/amarnathdbg101-coder/GoProjectStructure/pkg/response"
	"github.com/go-chi/chi/v5"
)

type ${Entity}Handler struct {
	svc service.${Entity}Service
}

func New${Entity}Handler(svc service.${Entity}Service) *${Entity}Handler {
	return &${Entity}Handler{svc: svc}
}

func (h *${Entity}Handler) Create(w http.ResponseWriter, r *http.Request) {
	var req domain.Create${Entity}Request
	if err := response.DecodeJSON(w, r, &req, 1048576); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	item, err := h.svc.Create(r.Context(), req)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to create $Lower")
		return
	}
	response.Created(w, "$Entity created successfully", item)
}

func (h *${Entity}Handler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid ID")
		return
	}
	item, err := h.svc.GetByID(r.Context(), id)
	if err != nil {
		response.Error(w, http.StatusNotFound, "$Entity not found")
		return
	}
	response.Success(w, "$Entity retrieved", item)
}

func (h *${Entity}Handler) List(w http.ResponseWriter, r *http.Request) {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	items, total, err := h.svc.List(r.Context(), page, limit)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to list $Plural")
		return
	}
	response.Success(w, "$Plural retrieved", map[string]any{"items": items, "total": total})
}
"@
Set-Content -Path $HandlerFile -Value $HandlerContent -Encoding UTF8
Write-Host "[CREATED] $HandlerFile" -ForegroundColor Green

# 5. Migration Files
$Timestamp = (Get-Date).ToString("yyyyMMddHHmmss")
$UpMig = "migrations/${Timestamp}_create_${Plural}_table.up.sql"
$DownMig = "migrations/${Timestamp}_create_${Plural}_table.down.sql"

$UpContent = @"
CREATE TABLE IF NOT EXISTS $Plural (
    id BIGSERIAL PRIMARY KEY,
    title VARCHAR(255) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);
"@
$DownContent = "DROP TABLE IF EXISTS $Plural;"

Set-Content -Path $UpMig -Value $UpContent -Encoding UTF8
Set-Content -Path $DownMig -Value $DownContent -Encoding UTF8
Write-Host "[CREATED] $UpMig" -ForegroundColor Green
Write-Host "[CREATED] $DownMig" -ForegroundColor Green

Write-Host "`n✅ Scaffolding complete! Next steps:" -ForegroundColor Yellow
Write-Host "1. Mount route in internal/handler/router.go:" -ForegroundColor White
Write-Host "   ${Lower}Repo := repository.New${Entity}Repository(deps.Pool)" -ForegroundColor Cyan
Write-Host "   ${Lower}Svc := service.New${Entity}Service(${Lower}Repo)" -ForegroundColor Cyan
Write-Host "   ${Lower}Handler := New${Entity}Handler(${Lower}Svc)" -ForegroundColor Cyan
Write-Host "   api.Route(`"/$Plural`", func(r chi.Router) {" -ForegroundColor Cyan
Write-Host "       r.Post(`"/`", ${Lower}Handler.Create)" -ForegroundColor Cyan
Write-Host "       r.Get(`"/`", ${Lower}Handler.List)" -ForegroundColor Cyan
Write-Host "       r.Get(`"/{id}`", ${Lower}Handler.GetByID)" -ForegroundColor Cyan
Write-Host "   })" -ForegroundColor Cyan
Write-Host "2. Run: go run ./cmd/migrate up" -ForegroundColor White
