package main

import (
	"context"
	"log"
	"time"

	"controle-facil/backend-go/internal/config"
	"controle-facil/backend-go/internal/database"
	"controle-facil/backend-go/migrations"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("configuration error: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	postgres, err := database.Connect(ctx, cfg)
	if err != nil {
		log.Fatalf("database connection failed: %v", err)
	}
	defer postgres.Close()

	if err := migrations.Run(ctx, postgres.Pool, cfg.MigrationsDir); err != nil {
		log.Fatalf("database migration failed: %v", err)
	}
	log.Println("Prisma SQL migrations are up to date")
}
