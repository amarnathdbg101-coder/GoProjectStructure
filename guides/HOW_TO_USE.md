# 📘 Master Guide: How to Use This Go Starter Kit

Welcome to the **Universal Go Clean Architecture Starter Kit** powered by `gox` (`github.com/amarnathdbg101-coder/gox`).  
This guide gives you step-by-step instructions for running, extending, deploying, and maintaining your application.

---

## 🚀 1. Quick Start (5-Minute Setup)

### Step 1: Prepare Environment Configuration
Copy `.env.example` to `.env`:
```powershell
Copy-Item .env.example .env
```
*(Optionally edit `DB` DSN connection string in `.env` if using a remote Neon/PostgreSQL DB).*

### Step 2: Start PostgreSQL Database (Docker)
```powershell
docker compose up -d
```

### Step 3: Run the API Server
```powershell
task run
# Or using Go directly:
go run main.go
```
*(On boot, the server automatically connects to PostgreSQL, applies pending SQL migrations under an advisory lock, and starts listening on `http://localhost:8080`).*

---

## 🪄 2. Scaffolding New Resources (1-Click Laravel-Style Generator)

When adding a new feature (e.g., `Product`, `Order`, `Payment`, `Category`), do NOT write files manually!

Run the 1-click resource scaffolder command:
```powershell
task new Product
```

### What It Generates in 2 Seconds:
1. `internal/domain/product.go` ➔ Entity, DTOs & Validation using `gox/validx`
2. `internal/repository/product_repository.go` ➔ Database queries using `gox/dbx`
3. `internal/service/product_service.go` ➔ Business logic service layer
4. `internal/handler/product_handler.go` ➔ HTTP Controllers using `gox/httpx`
5. `migrations/<timestamp>_create_products_table.up.sql` & `.down.sql` ➔ SQL migration

---

## 🐘 3. Database & Migrations Management

### Automatic Startup Migrations
Every time `go run main.go` executes, pending migrations in `migrations/*.sql` are automatically applied using `gox/dbx` PostgreSQL advisory lock.

### Manual CLI Migrations (For Production / CI/CD)
To manage migrations manually:
```powershell
# Run pending migrations
task migrate:up

# Roll back the latest migration
task migrate:down
```

---

## 🔐 4. Authentication & Security

- **Password Hashing**: Uses OWASP-aligned `gox/authx` PBKDF2-HMAC-SHA256 (`authx.HashPassword` / `authx.VerifyPassword`).
- **JWT Tokens**: Signed with `authx.SignToken` and verified with `authx.VerifyToken`.
- **Secret Redaction**: `pkg/config` wraps sensitive fields in `envx.Secret` so printing config or logging never leaks passwords or database DSNs (`[REDACTED]`).

---

## 📄 5. Vector PDF & Document Reports

Generate PDF reports natively without third-party tools or Chromium binaries:
- `GET /api/v1/users/export/pdf` returns a formatted vector PDF report (`gox/docx`).

---

## 🛠️ 6. Useful Task Commands

| Command | Description |
| :--- | :--- |
| `task run` | Starts the backend server (auto-migrates database) |
| `task new Product` | Scaffolds new resource (`domain`, `repository`, `service`, `handler`, `migrations`) |
| `task migrate:up` | Runs pending database migrations |
| `task test` | Runs all unit tests (`go test -v ./...`) |
| `task vet` | Runs Go linter (`go vet ./...`) |
| `task build` | Compiles production binaries (`api.exe` & `migrate.exe`) |
