# Go API Starter Kit

A small Go REST API starter using Go's `net/http`, PostgreSQL through `database/sql` with the local [gox/dbx](https://github.com/amarnathdbg101-coder/gox) package for connections, pooling, health checks, and migrations.

## Requirements

- Go 1.26.5 or newer
- PostgreSQL 16+ (or Docker Compose)
- The `gox` checkout at `C:\Go\Library` for this workspace layout. `go.mod` resolves it as `..\Library`.

The helper library is intentionally kept outside this starter repository. For another checkout location, update the local `replace` path in `go.mod`.

Application database access, pooling, and migrations use `gox/dbx`. `pgx/v5/stdlib` remains registered only as the PostgreSQL driver required by Go's `database/sql`.

## Quick start (Windows)

```powershell
if (-not (Test-Path .env)) { Copy-Item .env.example .env }
docker compose up --build -d
```

The API listens on <http://localhost:8080>. It checks PostgreSQL and applies pending migrations on startup. To run the API directly instead of in Docker:

```powershell
docker compose up -d postgres
go run ./cmd/migrate up
go run .
```

Set a unique `JWT_SECRET` before production use. The checked-in value is development-only; production startup rejects it and wildcard CORS. Keep `.env` private.

## API

| Method | Path | Access |
|---|---|---|
| `GET` | `/health` | Public readiness check; returns `503` if PostgreSQL is unavailable |
| `GET` | `/metrics` | Public Prometheus metrics |
| `GET` | `/api/v1/welcome` | Public |
| `POST` | `/api/v1/users/register` | Public; new users always receive the `user` role |
| `POST` | `/api/v1/users/login` | Public |
| `GET` | `/api/v1/users/me` | Bearer token |
| `GET` | `/api/v1/users` | Admin Bearer token |
| `GET` | `/api/v1/users/{id}` | Admin Bearer token |
| `GET` | `/api/v1/users/export/pdf` | Admin Bearer token |

There is no default admin account. After registering a trusted account, an operator can grant admin access directly in PostgreSQL:

```sql
UPDATE users SET role = 'admin' WHERE email = 'operator@example.com';
```

Log in again after changing the role so the new JWT contains the updated claim.

## Migrations

```powershell
go run ./cmd/migrate up
go run ./cmd/migrate down
```

`down` rolls back the latest applied migration. Stop the API before rolling back because the server applies pending migrations on startup. Up migrations are tracked in `schema_migrations` and run under the `gox/dbx` advisory lock; each up batch is transactional.

## Resource generator

```powershell
.\scripts\new-resource.bat Product
```

It validates the resource name, generates domain/repository/service/handler code and paired up/down SQL migrations, then registers authenticated routes. Review generated code and migration SQL before applying them.

## Checks and builds

```powershell
go test ./...
go vet ./...
go build .
go build ./cmd/migrate
.\scripts\check.bat
```

## Project layout

```text
.
├── cmd/migrate/          # Migration CLI
├── internal/
│   ├── domain/           # Entities, DTOs, and domain errors
│   ├── handler/          # HTTP routes and handlers
│   ├── migration/        # dbx-backed up/down migrations
│   ├── repository/       # Parameterized SQL using database/sql
│   └── service/          # Business logic
├── pkg/
│   ├── config/           # envx-backed configuration
│   ├── database/         # dbx connection setup and PostgreSQL driver registration
│   ├── middleware/       # JWT authentication and role checks
│   ├── response/         # JSON response envelope and bounded decoder
│   └── validator/        # validx wrapper
├── migrations/           # Paired versioned SQL migrations
└── scripts/              # Windows resource scaffolder and checks
```
