package main

import (
	"context"
	"embed"
	"fmt"
	"log"
	"log/slog"
	"os"
	"os/signal"

	"github.com/goandval/gh-back/internal/api/handlers"
	"github.com/goandval/gh-back/internal/config"
	"github.com/goandval/gh-back/internal/storage"
	"github.com/labstack/echo/v4"
)

//go:embed migrations/*.sql
var embedMigrations embed.FS

func main() {
	ctx, cnc := signal.NotifyContext(context.Background(), os.Interrupt, os.Kill)
	defer cnc()

	cfg, err := config.Read()
	if err != nil {
		log.Fatalf("failed to read config: %w", err)
	}

	logger := slog.New(&slog.JSONHandler{})

	postgresStorage, err := storage.NewPostgres(ctx, cfg.Storage)
	if err != nil {
		log.Fatalf("failed to init postgres storage: %w", err)
	}

	err = storage.MigrationUp(ctx, cfg.Storage, embedMigrations)
	if err != nil {
		log.Fatalf("failed to migrate up storage: %w", err)
	}
	postgresStorage.Reset()

	e := echo.New()
	e.Router().Add(echo.POST, "/form", handlers.NewFormHandler(logger, postgresStorage))
	go func() {
		err := e.Start(fmt.Sprintf("localhost:%d", cfg.Server.Port))
		if err != nil {
			log.Fatalf("failed to start server: %w", err)
		}
	}()

	<-ctx.Done()

	postgresStorage.Stop()
	err = e.Close()
	if err != nil {
		log.Fatal("failed to close echo server: %w", err)
	}
}
