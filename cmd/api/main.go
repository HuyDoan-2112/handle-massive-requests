package main

import (
	"context"
	"fmt"
	"log"

	"github.com/HuyDoan-2112/cdc-cache-invalidation/internal/config"
	"github.com/HuyDoan-2112/cdc-cache-invalidation/internal/db"
	"github.com/HuyDoan-2112/cdc-cache-invalidation/internal/handler"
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

	r := handler.SetupRouter()
	if err := r.Run(fmt.Sprintf(":%d", cfg.Port)); err != nil {
		pool.Close()
		log.Fatalf("run server: %v", err)
	}
}
