// Package main provides a standalone database seeder CLI using native pgx/v5.
package main

import (
	"context"
	"errors"
	"log"

	"github.com/amarnathdbg101-coder/GoProjectStructure/internal/config"
	"github.com/amarnathdbg101-coder/GoProjectStructure/internal/database"
	"github.com/amarnathdbg101-coder/GoProjectStructure/internal/domain"
	"github.com/amarnathdbg101-coder/GoProjectStructure/internal/repository"
	"github.com/amarnathdbg101-coder/GoProjectStructure/internal/service"
)

func main() {
	log.Println("[SEED] Seeding database with initial default data via pgx/v5...")

	// 1. Load configuration (auto-loads .env)
	cfg := config.Load()

	// 2. Connect to PostgreSQL using native pgxpool
	pool, err := database.Connect(cfg)
	if err != nil {
		log.Fatalf("[SEED ERROR] Failed to connect to PostgreSQL: %v\nHint: Ensure PostgreSQL is running and migrations have been executed.", err)
	}
	defer pool.Close()

	ctx := context.Background()
	userRepo := repository.NewUserRepository(pool)
	userSvc := service.NewUserService(userRepo)

	// 3. Define default admin credentials
	adminEmail := "admin@example.com"
	adminPassword := "Admin@123456"
	adminName := "System Administrator"

	// 4. Check if admin user already exists
	existingUser, err := userRepo.GetByEmail(ctx, adminEmail)
	if err != nil && !errors.Is(err, domain.ErrUserNotFound) {
		log.Fatalf("[SEED ERROR] Database query error: %v", err)
	}

	if existingUser != nil {
		log.Printf("[SEED INFO] Admin user '%s' already exists (ID: %d). Skipping seed.", existingUser.Email, existingUser.ID)
		return
	}

	// 5. Create admin user
	newUser, err := userSvc.Register(ctx, domain.CreateUserRequest{
		Email:    adminEmail,
		Password: adminPassword,
		FullName: adminName,
		Role:     "admin",
	})
	if err != nil {
		log.Fatalf("[SEED ERROR] Failed to register admin user: %v", err)
	}

	log.Printf("[SEED SUCCESS] Admin user created successfully!")
	log.Printf("--------------------------------------------------")
	log.Printf(" Email    : %s", newUser.Email)
	log.Printf(" Password : %s", adminPassword)
	log.Printf(" Role     : %s", newUser.Role)
	log.Printf(" ID       : %d", newUser.ID)
	log.Printf(" Driver   : native pgx/v5")
	log.Printf("--------------------------------------------------")
}
