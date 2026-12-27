# Architecture and conventions

The request path follows three layers:

```text
HTTP handler -> service -> repository -> PostgreSQL (*sql.DB via gox/dbx)
```

- **Handlers** decode bounded JSON through `pkg/response`, map domain errors to HTTP statuses, and format responses with the response helpers.
- **Routes** connect handlers to HTTP paths and middleware.
- **Services** own validation, business rules, password hashing, and token issuance.
- **Repositories** use parameterized PostgreSQL queries and `*sql.DB`; connection setup and database error helpers come from `gox/dbx`.
- **Domain** holds entities, request DTOs, validation tags, and business errors.
- **Migrations** are versioned `*.up.sql` / `*.down.sql` files. `gox/dbx` applies each pending up batch in one transaction under a PostgreSQL advisory lock; down migrations use the same transaction-scoped lock and SQL handle.

The project uses selected packages from the sibling `gox` checkout (`dbx`, `envx`, `authx`, `validx`, `httpx`, and `mwx`). `go.mod` points to `../Library`, which resolves to `C:\Go\Library` when this repository is at `C:\Go\GoProjectStructure`. The pgx stdlib package is registered as the `database/sql` PostgreSQL driver; application database access and pooling go through `gox/dbx`.

## Authentication

Registration always assigns the `user` role; callers cannot choose roles. User listing and lookup require an admin JWT. There is deliberately no seeded admin account; an operator grants that role directly in PostgreSQL. JWT secrets must be at least 32 characters, and production rejects the development key and wildcard CORS.

## HTTP and database behavior

- Request bodies are limited to 1 MiB, reject unknown fields, and must contain one JSON value.
- `/health` is a readiness check and returns `503` if PostgreSQL is unavailable.
- The API applies pending migrations at startup. The migration CLI can apply all pending migrations or roll back the latest one.
- SQL values are always passed as parameters. SQL identifiers are fixed in source or generated from a validated resource name.
- Request IDs, logging, security headers, recovery, and CORS use the local `gox` middleware package.
