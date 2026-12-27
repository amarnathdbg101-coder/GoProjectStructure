# 📁 Complete Directory & File Architecture Reference

This reference explains the **exact responsibility, use-case, and contents of every file and folder** in this starter kit.

---

## 🏛️ Project Directory Map

```text
GoProjectStructure/
├── cmd/
│   └── migrate/main.go          # Standalone Database Migration CLI runner
├── internal/
│   ├── domain/                  # Entities, DTOs & Validation rules
│   │   ├── user.go              # User entity & validation DTOs (gox/validx)
│   │   └── errors.go            # Domain business errors
│   ├── handler/                 # HTTP controllers
│   │   └── user_handler.go      # User controllers & PDF export (gox/docx)
│   ├── repository/              # Persistence layer
│   │   └── user_repository.go   # SQL queries using dbx.Querier
│   ├── routes/                  # Modular route registration
│   │   └── router.go            # Route hub (ShopSilo style)
│   └── service/                 # Business logic orchestration
│       └── user_service.go      # Business rules & authx password hashing
├── pkg/
│   ├── config/                  # Environment loader (gox/envx)
│   │   └── config.go            # Config struct & envx loader
│   ├── middleware/              # Security guards
│   │   └── auth.go              # JWT authentication & context injection
│   └── response/                # Standard API JSON Envelopes
│       └── response.go          # Success, Created, Error envelopes (gox/httpx)
├── migrations/                  # Versioned SQL migrations (.up.sql & .down.sql)
├── scripts/                     # Scaffolder engine
│   └── new-resource.ps1         # 1-Click resource generator script
├── .env.example                 # Environment variables template
├── main.go                      # Primary application entrypoint
├── taskfile.yaml                # Task runner configuration
└── README.md                    # Project overview & GitHub template guide
```

---

## 🔍 Detailed File Responsibilities

| File Path | Responsibility & What Code Goes Here |
| :--- | :--- |
| **`main.go`** | Application bootstrap entrypoint. Loads config, connects database via `gox/dbx`, runs embedded migrations, wires HTTP server, and manages graceful shutdown. |
| **`cmd/migrate/main.go`** | CLI migration runner. Used in production CI/CD pipelines to run `migrate up` or `migrate down`. |
| **`internal/domain/user.go`** | Core business entity struct (`User`) and request/response DTOs (`CreateUserRequest`, `LoginRequest`). Put struct validation tags (`validate:"required,email"`) here. |
| **`internal/domain/errors.go`** | Standard domain business errors (`ErrUserNotFound`, `ErrEmailAlreadyExists`, `ErrInvalidCredentials`). |
| **`internal/repository/user_repository.go`** | SQL query execution layer. Uses `dbx.Querier` so queries work on both `*sql.DB` pool and `*sql.Tx` transactions. |
| **`internal/service/user_service.go`** | Business logic layer. Orchestrates repositories, performs password hashing (`gox/authx`), and generates JWT tokens. |
| **`internal/handler/user_handler.go`** | HTTP Controller layer. Decodes JSON requests (`gox/httpx`), calls service methods, and writes standard envelopes (`pkg/response`) or PDF reports (`gox/docx`). |
| **`internal/routes/router.go`** | Central route hub. Registers `/health`, `/metrics`, `/welcome`, and modular domain routes (`registerUserRoutes`). |
| **`pkg/config/config.go`** | Environment configuration loader. Uses `gox/envx` to parse `.env` file and environment variables into `Config` struct. |
| **`pkg/middleware/auth.go`** | JWT Authentication guard middleware. Verifies Bearer tokens via `gox/authx` and injects `user_id`, `email`, `role` into request context. |
| **`pkg/response/response.go`** | Standardized API JSON response envelopes (`Success`, `Created`, `Error`) backed by `gox/httpx.WriteJSON`. |
| **`scripts/new-resource.ps1`** | PowerShell engine for 1-click resource scaffolding (`task new Product`). |
