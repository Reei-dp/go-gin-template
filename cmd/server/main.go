// @title        Api microservice
// @version      1.0.0
// @description  Api microservice
// @BasePath     /api
// @schemes      http
package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"time"

	"go-gin-template/internal/app"
	"go-gin-template/internal/config"
	"go-gin-template/internal/database"
	"go-gin-template/internal/redisclient"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pool, err := database.NewPool(ctx, &cfg.DB)
	if err != nil {
		return fmt.Errorf("db pool: %w", err)
	}
	defer pool.Close()

	redisclient.Connect(&cfg.Redis)

	engine := app.New(cfg, pool)
	srv := &http.Server{
		Addr:              fmt.Sprintf("%s:%d", cfg.HTTP.Host, cfg.HTTP.Port),
		Handler:           engine,
		ReadHeaderTimeout: 10 * time.Second,
	}
	log.Printf("listening on %s (mode=%s)", srv.Addr, cfg.HTTP.Mode)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return err
	}
	return nil
}
