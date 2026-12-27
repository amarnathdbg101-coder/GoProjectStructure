# GoStarter — Simple & Clean Go API Starter Kit

Lightweight, zero-confusion **Go Clean Architecture starter kit** built with **Go stdlib (`net/http`, `database/sql`, `context`)**, **PostgreSQL (`pgx`)**, and **`gox`**.

---

## Folder Structure

```text
GoProjectStructure/
├── main.go               # Simple step-by-step boot (1..8)
├── cmd/migrate/          # Migration CLI (up / down / status)
├── internal/
│   ├── domain/           # Models, DTOs & errors
│   ├── repository/       # PostgreSQL SQL queries
│   ├── service/          # Business logic & auth
│   ├── handler/          # HTTP handlers
│   ├── routes/           # Plain http.NewServeMux() routes
│   └── migration/        # Up / Down / Status (advisory locks)
├── migrations/           # Embedded SQL files (.up.sql / .down.sql)
├── pkg/
│   ├── config/           # .env loader (envx)
│   ├── database/         # PostgreSQL Connect() helper
│   ├── middleware/       # JWT auth & role guards
│   ├── response/         # Standard JSON envelopes
│   └── validator/        # Struct validation (gox/validx)
├── scripts/              # Resource scaffolder (new-resource.ps1)
├── .env.example
├── docker-compose.yml
├── taskfile.yaml
└── README.md
```

---

## Quick Start

```powershell
# 1. Copy .env and set JWT_SECRET + DATABASE_URL
Copy-Item .env.example .env

# 2. Start PostgreSQL
docker compose up -d postgres

# 3. Run API server (auto-migrates on boot!)
go run .
```

---

## Everyday Commands

| Command | Kaam |
|---|---|
| `go run .` (or `task run`) | Server start (auto-migrates) |
| `task new -- Product` | Naya resource scaffold (domain + repo + service + handler + migration + routes) |
| `go run ./cmd/migrate up` | Pending migrations run |
| `go run ./cmd/migrate down` | Latest migration rollback |
| `go run ./cmd/migrate status` | Applied / Pending table |
| `go test -v ./...` | Unit tests run |
| `go vet ./...` | Code check |

---

## Default Endpoints

| Method | Path | Access |
|---|---|---|
| `GET` | `/health` | Public |
| `POST` | `/api/v1/users/register` | Public |
| `POST` | `/api/v1/users/login` | Public |
| `GET` | `/api/v1/users/me` | Bearer JWT |
| `GET` | `/api/v1/users` | Admin JWT |
| `GET` | `/api/v1/users/{id}` | Admin JWT |

---

## PostgreSQL DSN Format

```env
DATABASE_URL=postgres://postgres:password@localhost:5432/appdb?sslmode=disable
```
