# 🚀 Go Clean Architecture Starter Kit (Production-Ready & Minimal)

A lightweight, high-performance **Go Clean Architecture Starter Kit** built on **Go Standard Library**, **Chi Router**, and **native PostgreSQL driver (`github.com/jackc/pgx/v5`)**.

Zero unnecessary bloat. Zero heavy ORMs. Pure idiomatic Go with clean layered boundaries (Handler ➔ Service ➔ Repository ➔ PostgreSQL via native `pgxpool.Pool`).

---

## 🏛️ Clean 3-Tier Layered Architecture

```text
[ Client (Flutter / Mobile / Web) ]
                 │
                 ▼
     [ Middlewares ] ────► RequestID, RealIP, CORS, RateLimiter, JWT Auth, Logger, Recoverer
                 │
                 ▼
       [ Handler Layer ]  ───► JSON Decode (Max 1MB), DTO validation, Uniform JSON responses
                 │
                 ▼
       [ Service Layer ]  ───► Business Rules, Bcrypt Password Hashing, JWT Issuance
                 │
                 ▼
     [ Repository Layer ] ───► Parameterized SQL Queries ($1, $2), Transactions (WithTx)
                 │
                 ▼
    [ PostgreSQL Database ] ── Connection Pool (*pgxpool.Pool)
```

---

## 📁 Directory Structure

```text
GoProjectStructure/
├── cmd/
│   ├── api/main.go              # Application entrypoint & graceful shutdown
│   ├── migrate/main.go          # Database migration CLI runner (version-tracked via schema_migrations)
│   └── seed/main.go             # Database initial admin seeder CLI
├── internal/
│   ├── config/config.go         # Type-safe environment loader with automatic .env file reading
│   ├── database/
│   │   ├── database.go          # Native pgxpool.Pool connection setup
│   │   └── tx.go                # Atomic transaction helper (WithTx) & advisory lock
│   ├── domain/
│   │   ├── user.go              # Pure business entities & DTOs (Register, Login, Response)
│   │   └── errors.go            # Domain business errors (ErrUserNotFound, ErrInvalidCredentials)
│   ├── repository/
│   │   └── user_repository.go   # Pure parameterized SQL queries with pgxpool.Pool
│   ├── service/
│   │   └── user_service.go      # Business logic orchestration, bcrypt hashing & JWT login
│   ├── handler/
│   │   ├── router.go            # Chi router hub & /health probe
│   │   └── user_handler.go      # HTTP controllers (Register, Login, Me, GetByID, List)
│   └── middleware/
│       ├── cors.go              # Zero-dependency CORS for Flutter/Web integration
│       ├── ratelimit.go         # In-memory token-bucket rate limiter per IP
│       └── auth.go              # JWT Bearer token authentication guard
├── pkg/
│   ├── jwt/                     # Zero-dependency HMAC-SHA256 JWT generator & validator
│   ├── response/                # Standard JSON envelopes & safe MaxBytesReader JSON decoder
│   └── server/                  # Context-aware HTTP server lifecycle runner
├── migrations/                  # Versioned SQL migrations
│   ├── 000001_create_users_table.up.sql
│   └── 000001_create_users_table.down.sql
├── scripts/
│   ├── new-resource.bat         # 1-Click resource generator: .\scripts\new-resource.bat Product
│   └── new-resource.ps1         # PowerShell generator engine
├── Dockerfile                   # Multi-stage minimal Alpine production container
├── docker-compose.yml           # PostgreSQL 16 + Backend container composition
└── .env.example                 # Environment variables template
```

---

## ⚡ Quick Start

### 1. Start PostgreSQL (Docker)
```bash
docker compose up -d postgres
```

### 2. Run Database Migrations
```bash
go run ./cmd/migrate up
```

### 3. Seed Default Admin User
```bash
go run ./cmd/seed
```
* Default credentials:
  * **Email:** `admin@example.com`
  * **Password:** `Admin@123456`

### 4. Run the API Server
```bash
go run ./cmd/api
# Or on Windows:
.\run-backend.bat
```

---

## 📡 API Endpoints

| Method | Endpoint | Auth | Description |
|---|---|---|---|
| `GET` | `/health` | Public | Liveness, server uptime & DB ping latency probe |
| `GET` | `/api/v1/welcome` | Public | API greeting |
| `POST` | `/api/v1/users/register` | Public | Register user (`email`, `password`, `full_name`) |
| `POST` | `/api/v1/users/login` | Public | Login with email & password, returns JWT token |
| `GET` | `/api/v1/users/me` | 🔒 **Bearer JWT** | Get current logged-in user profile |
| `GET` | `/api/v1/users` | Public | List users with pagination (`?page=1&limit=10`) |
| `GET` | `/api/v1/users/{id}` | Public | Get user by ID |

---

## ⚡ 1-Click Resource Generator (Scaffolder)

Naya feature (e.g. `Product`, `Order`, `Todo`) 2 second me scaffold karne ke liye:

```powershell
.\scripts\new-resource.bat Product
```
Ye command automatically generate kar degi:
1. `internal/domain/product.go`
2. `internal/repository/product_repository.go`
3. `internal/service/product_service.go`
4. `internal/handler/product_handler.go`
5. `migrations/<timestamp>_create_products_table.up.sql` & `.down.sql`

---

## 🧪 Run Tests

```bash
go test -v ./...
```
