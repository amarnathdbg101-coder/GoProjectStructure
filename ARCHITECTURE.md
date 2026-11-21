# 🏛️ Architecture & Coding Standards (Lean 3-Tier Clean Architecture)

This project follows a **Lean, Production 3-Tier Layered Architecture** using **Go Standard Library**, **Chi Router**, and **native PostgreSQL (`github.com/jackc/pgx/v5`)**.

---

## 🔄 Request Lifecycle & Data Flow

```text
[ Client (Flutter / Mobile / Web) ]
               │
               ▼
       [ Middlewares ] ────► RequestID, RealIP, Logger, Recoverer, CORS
               │
               ▼
      [ Handler Layer ] ───► Chi Router + Handlers (Safe JSON Decode <= 1MB, Uniform Envelopes)
               │
               ▼
      [ Service Layer ] ───► Core Business Rules & Bcrypt Password Hashing (Cost 12)
               │
               ▼
   [ Repository Layer ]  ───► Parameterized Raw SQL ($1, $2) via native *pgxpool.Pool
               │
               ▼
    [ PostgreSQL 16 ]    ───► Relational Database
```

---

## 📁 Directory Layout

```text
GoProjectStructure/
├── cmd/
│   ├── api/main.go              # Server bootstrap: config, db, router, graceful shutdown
│   ├── migrate/main.go          # Standalone migration CLI runner (version-tracked via schema_migrations)
│   └── seed/main.go             # Database seeder (default admin user)
│
├── internal/
│   ├── config/config.go         # Type-safe .env & OS environment loader (zero-dependency)
│   ├── database/
│   │   ├── database.go          # High-performance native pgxpool.Pool connection
│   │   └── tx.go                # Atomic transaction helper (WithTx) & advisory lock
│   ├── domain/
│   │   ├── user.go              # Database entity struct & Request/Response DTOs
│   │   └── errors.go            # Standard business error definitions
│   ├── repository/
│   │   └── user_repository.go   # Pure parameterized SQL queries using *pgxpool.Pool
│   ├── service/
│   │   └── user_service.go      # Core business rules & bcrypt password hashing
│   ├── handler/
│   │   ├── router.go            # Chi router setup & /health liveness probe
│   │   └── user_handler.go      # HTTP handlers for user endpoints
│   └── middleware/
│       └── cors.go              # Zero-dependency CORS middleware
│
├── pkg/
│   ├── response/
│   │   └── response.go          # Standard JSON envelopes (Success, Created, Error, DecodeJSON)
│   └── server/
│       └── server.go            # Production HTTP server runner with graceful shutdown (signal.NotifyContext)
│
├── migrations/                  # Raw SQL migration files (*.up.sql, *.down.sql)
│   ├── 000001_create_users_table.up.sql
│   └── 000001_create_users_table.down.sql
│
├── Dockerfile                   # Multi-stage production container
├── docker-compose.yml           # PostgreSQL 16 + Backend container setup
└── .env.example                 # Environment variables template
```

---

## 🛠️ General Utility Helpers

### 1. Database Transactions (`internal/database/tx.go`)
Wrap multiple operations in an atomic transaction:
```go
err := database.WithTx(ctx, pool, func(tx pgx.Tx) error {
    if err := repo.CreateTx(ctx, tx, user); err != nil {
        return err
    }
    return nil
})
```

### 2. Standardized JSON Responses (`pkg/response/response.go`)
```go
response.Success(w, "Profile fetched successfully", user)
response.Created(w, "User registered successfully", user)
response.Error(w, http.StatusBadRequest, "Invalid payload")
```

### 3. Safe Request Body Decoding
```go
var req domain.CreateUserRequest
if err := response.DecodeJSON(w, r, &req, 1048576); err != nil {
    response.Error(w, http.StatusBadRequest, err.Error())
    return
}
```
