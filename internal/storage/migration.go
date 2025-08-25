package storage

import (
	"context"
	"fmt"
	"io/fs"

	"github.com/goandval/gh-back/internal/config"
	"github.com/jackc/pgx/stdlib"
	"github.com/jackc/pgx/v5"
	"github.com/pressly/goose/v3"
	"github.com/riverqueue/river/riverdriver/riverdatabasesql"
	"github.com/riverqueue/river/rivermigrate"
)

func MigrationUp(ctx context.Context, cfg config.Storage, fs fs.FS) error {
	dbAdminCfg, err := pgx.ParseConfig(cfg.ConnStr)
	if err != nil {
		return fmt.Errorf("failed to parse db admin config: %w", err)
	}
	conn := stdlib.OpenDB(*dbAdminCfg)
	defer conn.Close()

	err = conn.PingContext(ctx)
	if err != nil {
		return fmt.Errorf("failed to ping db for migrations: %w", err)
	}

	migrator, err := rivermigrate.New(riverdatabasesql.New(conn), nil)
	if err != nil {
		return fmt.Errorf("failed to create migrator: %w", err)
	}

	_, err = migrator.Migrate(ctx, rivermigrate.DirectionUp, nil)
	if err != nil {
		return fmt.Errorf("failed to do river migration: %w", err)
	}

	goose.SetBaseFS(fs)
	if err := goose.SetDialect("postgres"); err != nil {
		return err
	}
	return goose.Up(conn, "migrations")
}
