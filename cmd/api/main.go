package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	httpadapter "github.com/alichtenthaler/crudia/internal/adapter/http"
	"github.com/alichtenthaler/crudia/internal/adapter/postgres"
	"github.com/alichtenthaler/crudia/internal/config"
	"github.com/alichtenthaler/crudia/internal/database"
	"github.com/alichtenthaler/crudia/internal/item"
)

func main() {
	cfg := config.Load()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := database.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("database connection failed: %v", err)
	}
	defer pool.Close()

	repo := postgres.NewItemRepository(pool)
	svc := item.NewService(repo)
	router := httpadapter.NewRouter(svc)

	addr := fmt.Sprintf(":%s", cfg.HTTPPort)
	log.Printf("starting server on %s", addr)

	if err := router.Run(addr); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
