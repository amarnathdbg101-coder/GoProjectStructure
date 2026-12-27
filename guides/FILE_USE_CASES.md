# Repository file map

| Path | Responsibility |
|---|---|
| `main.go` | Loads config, connects the database through `gox/dbx`, applies migrations, wires the HTTP server, and shuts down gracefully. |
| `cmd/migrate/main.go` | Runs the latest/all migrations up or rolls back one migration. |
| `internal/domain/` | User entity, request/response DTOs, validation, and domain errors. |
| `internal/handler/` | HTTP request handlers. |
| `internal/routes/` | API route registration and middleware setup. |
| `internal/migration/` | `gox/dbx` up migrations and transactionally locked down migrations. |
| `internal/repository/` | Parameterized SQL persistence through `*sql.DB` with `gox/dbx` error helpers. |
| `pkg/database/` | Configures the `database/sql` pool through `gox/dbx` and registers the PostgreSQL SQL driver. |
| `internal/service/` | Registration, login, password hashing, and user workflows. |
| `pkg/config/` | Validated settings loaded through `gox/envx`. |
| `pkg/middleware/` | JWT authentication, role checks, and request identity context. |
| `pkg/response/` | Standard JSON response envelopes and bounded JSON decoding. |
| `pkg/validator/` | Project wrapper around `gox/validx`. |
| `migrations/` | Versioned PostgreSQL up/down scripts. |
| `scripts/` | Windows resource generator and local quality checks. |
| `.env.example` | Safe local configuration template; copy to an ignored `.env`. |
| `docker-compose.yml` / `Dockerfile` | Local PostgreSQL and application container setup. |
| `.github/workflows/ci.yml` | Go vet, dependency checks, and API/CLI builds. |
