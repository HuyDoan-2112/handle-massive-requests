package main

import (
	"context"
	"fmt"
	"log"

	"github.com/HuyDoan-2112/cdc-cache-invalidation/internal/config"
	"github.com/HuyDoan-2112/cdc-cache-invalidation/internal/db"
	"github.com/HuyDoan-2112/cdc-cache-invalidation/internal/handler"
	"github.com/HuyDoan-2112/cdc-cache-invalidation/internal/repository"
	"github.com/HuyDoan-2112/cdc-cache-invalidation/internal/service"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	pool, err := db.NewPool(context.Background(), cfg.PostgresURL)
	if err != nil {
		log.Fatalf("connect database: %v", err)
	}

	tickets := service.NewTicketService(repository.NewTicketRepository(pool))
	r := handler.SetupRouter(tickets)
	if err := r.Run(fmt.Sprintf(":%d", cfg.Port)); err != nil {
		pool.Close()
		log.Fatalf("run server: %v", err)
	}
}
