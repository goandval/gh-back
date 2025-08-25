package storage

import (
	"context"
	"fmt"

	"github.com/goandval/gh-back/internal/config"
	"github.com/goandval/gh-back/internal/domain"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Storage struct {
	pool *pgxpool.Pool
}

func NewPostgres(ctx context.Context, cfg config.Storage) (*Storage, error) {
	poolCfg, err := pgxpool.ParseConfig(cfg.ConnStr)
	if err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}

	pool, err := pgxpool.NewWithConfig(ctx, poolCfg)
	if err != nil {
		return nil, fmt.Errorf("failed to create new pool: %w", err)
	}
	err = pool.Ping(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to ping pool: %w", err)
	}

	return &Storage{
		pool: pool,
	}, nil
}

func (s *Storage) Stop() {
	s.pool.Close()
}

func (s *Storage) Reset() {
	s.pool.Reset()
}

func (s *Storage) Save(ctx context.Context, person domain.Person) error {
	const query = `
		INSERT INTO person (
				name,
				email,
				phone,
				about
			)
		VALUES $1, $2, $3, $4
	`

	_, err := s.pool.Exec(
		ctx,
		query,
		person.Name,
		person.Email,
		person.Phone,
		person.About,
	)
	if err != nil {
		return fmt.Errorf("failed to insert person: %w", err)
	}

	return nil
}
