package main

import (
	"context"
	"log"
	"time"

	"mini-crm-api/internal/config"
	"mini-crm-api/internal/handler"
	"mini-crm-api/internal/pkg/database"
	"mini-crm-api/internal/repository"
	"mini-crm-api/internal/router"
	"mini-crm-api/internal/service"
)

func main() {
	cfg := config.Load()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	db, err := database.Open(ctx, cfg.DBURL)
	if err != nil {
		log.Fatalf("connect database: %v", err)
	}
	defer db.Close()

	repo := repository.New(db)
	authService := service.NewAuthService(repo, cfg.JWTSecret, cfg.TokenTTL)
	userService := service.NewUserService(repo)
	customerService := service.NewCustomerService(repo)
	h := handler.New(authService, userService, customerService)

	r := router.New(cfg, h)
	log.Printf("mini-crm-api listening on %s", cfg.HTTPAddr)
	if err := r.Run(cfg.HTTPAddr); err != nil {
		log.Fatalf("server stopped: %v", err)
	}
}
