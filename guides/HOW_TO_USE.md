# Local setup

1. Confirm the helper checkout exists at `C:\Go\Library` (the module replacement is `../Library`).
2. Copy `.env.example` to `.env` if you do not already have a local environment file. Do not commit `.env`.
3. Start the database and API with `docker compose up --build -d`, or use `docker compose up -d postgres` followed by `go run .`.
4. The API applies pending migrations on startup. To manage them manually, use `go run ./cmd/migrate up` or `go run ./cmd/migrate down`.
5. Use the requests in `api.http` to try the endpoints. User listing and lookup require an admin JWT.

For production, set a unique `JWT_SECRET` (at least 32 characters), a specific `ALLOWED_ORIGINS` value, and secure database credentials. The default JWT value and PostgreSQL password are for local development only.

Run `go vet ./...` and `.\scripts\check.bat` before sharing changes.
