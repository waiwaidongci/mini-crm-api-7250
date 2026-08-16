package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"mini-crm-api/internal/config"
	"mini-crm-api/internal/pkg/database"
	"mini-crm-api/internal/pkg/migrate"
	"mini-crm-api/internal/pkg/password"
)

type seedUser struct {
	Username string
	Role     string
}

func main() {
	cfg := config.Load()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	db, err := database.Open(ctx, cfg.DBURL)
	if err != nil {
		log.Fatalf("connect database: %v", err)
	}
	defer db.Close()

	wd, err := os.Getwd()
	if err != nil {
		log.Fatalf("get working directory: %v", err)
	}
	migrationsDir := filepath.Join(wd, "migrations")
	if err := migrate.Run(ctx, db, migrationsDir); err != nil {
		log.Fatalf("run migrations: %v", err)
	}
	if err := seedDefaultUsers(ctx, db); err != nil {
		log.Fatalf("seed default users: %v", err)
	}

	fmt.Println("migrations and default users applied")
}

func seedDefaultUsers(ctx context.Context, db *sql.DB) error {
	hash, err := password.Hash("password123")
	if err != nil {
		return err
	}

	users := []seedUser{
		{Username: "manager", Role: "manager"},
		{Username: "alice", Role: "sales"},
		{Username: "bob", Role: "sales"},
	}

	for _, user := range users {
		var exists bool
		if err := db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM users WHERE username = $1)`, user.Username).Scan(&exists); err != nil {
			return fmt.Errorf("check user %s: %w", user.Username, err)
		}
		if exists {
			continue
		}

		var roleID int64
		if err := db.QueryRowContext(ctx, `SELECT id FROM roles WHERE code = $1`, user.Role).Scan(&roleID); err != nil {
			return fmt.Errorf("find role %s: %w", user.Role, err)
		}
		if _, err := db.ExecContext(ctx, `
			INSERT INTO users (username, password_hash, role_id)
			VALUES ($1, $2, $3)`,
			user.Username, hash, roleID); err != nil {
			return fmt.Errorf("insert user %s: %w", user.Username, err)
		}
	}

	return nil
}
