# 🚀 User Guide: Kaise Use Karein (How to Use This Template)

Is guide me step-by-step bataya gaya hai ki kisi bhi naye project ya backend API ke liye is template ko kaise use karna hai.

---

## 📑 Table of Contents
1. [Naye Project Ke Liye Setup](#1-naye-project-ke-liye-setup)
2. [Database Start Karna (Docker ya Local)](#2-database-start-karna-docker-ya-local)
3. [Migrations Run Karna (Auto Version-Tracked)](#3-migrations-run-karna-auto-version-tracked)
4. [Default Admin Seed Karna](#4-default-admin-seed-karna)
5. [Server Run Karna](#5-server-run-karna)
6. [API Endpoints Test Karna](#6-api-endpoints-test-karna)
7. [Unit Tests Run Karna](#7-unit-tests-run-karna)

---

## 1. Naye Project Ke Liye Setup

1. `.env.example` file ko copy karke `.env` banayein:
   ```powershell
   Copy-Item .env.example .env
   ```
2. `.env` me apni settings check kar lijiye (Default settings local development ke liye already configured hain).
   * Note: Hamara built-in config loader `.env` ko automatically load karta hai.

---

## 2. Database Start Karna (Docker ya Local)

### Option A: Docker (Recommended)
```powershell
docker compose up -d postgres
```

### Option B: Local PostgreSQL ya Cloud (Supabase / Neon)
`.env` me `DATABASE_URL` update karein:
```ini
DATABASE_URL=postgres://username:password@localhost:5432/appdb?sslmode=disable
```

---

## 3. Migrations Run Karna (Auto Version-Tracked)

Database me required tables create karne ke liye:

```powershell
go run ./cmd/migrate up
```
* Ye tool `schema_migrations` table maintain karta hai aur pehle se applied migrations ko dubara run nahi karta.
* Rollback karne ke liye:
```powershell
go run ./cmd/migrate down
```

---

## 4. Default Admin Seed Karna

Initial database state aur default admin user create karne ke liye:

```powershell
go run ./cmd/seed
```

Default credentials:
* **Email:** `admin@example.com`
* **Password:** `Admin@123456`

---

## 5. Server Run Karna

```powershell
go run ./cmd/api
# Ya Windows batch runner:
.\run-backend.bat
```

Server start ho jayega: `http://localhost:8080`

---

## 6. API Endpoints Test Karna

* **Health & Latency Check:**
  `curl http://localhost:8080/health`
* **Welcome Endpoint:**
  `curl http://localhost:8080/api/v1/welcome`
* **List Users:**
  `curl http://localhost:8080/api/v1/users`
* **Register User:**
  ```bash
  curl -X POST http://localhost:8080/api/v1/users \
    -H "Content-Type: application/json" \
    -d "{\"email\":\"developer@example.com\",\"password\":\"devpass123\",\"full_name\":\"John Doe\"}"
  ```

---

## 7. Unit Tests Run Karna

```powershell
go test -v ./...
```
