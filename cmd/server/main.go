package main

import (
	"context"
	"fmt"
	"net/http"

	"log"

	"github.com/Brief.io/backend/cmd/bootstrap"
	"github.com/Brief.io/backend/internal/config"
	"github.com/Brief.io/backend/internal/middleware"
)

func main() {
	cfg, err := config.LoadConfig("config.yaml")
	if err != nil {
		log.Fatal("failed to load config")
	}

	ctx := context.Background()
	dbConn := bootstrap.InitDB(ctx, cfg)
	defer dbConn.Close()

	addr := fmt.Sprintf("%s:%d", cfg.Api.Host, cfg.Api.Port)
	log.Printf("Starting ogen-based API on %s", addr)

	server := bootstrap.InitOgenServer(dbConn)

	if err := http.ListenAndServe(addr, middleware.LoggingMiddleware(server, cfg.App.Mode)); err != nil {
		log.Fatal("failed to start ogen server")
	}

}
