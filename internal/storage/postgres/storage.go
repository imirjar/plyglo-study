package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Storage struct {
	uri  string
	psql *pgxpool.Pool
}

func New(dbconn string) *Storage {
	return &Storage{uri: dbconn}
}

func (s *Storage) Conn(ctx context.Context) error {
	pool, err := pgxpool.New(ctx, s.uri)
	if err != nil {
		return fmt.Errorf("connect postgres: %w", err)
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return fmt.Errorf("ping postgres: %w", err)
	}

	s.psql = pool

	if err := s.migrate(ctx); err != nil {
		pool.Close()
		s.psql = nil
		return fmt.Errorf("migrate postgres: %w", err)
	}

	return nil
}

func (s *Storage) Ping(ctx context.Context) error {
	if s.psql == nil {
		return fmt.Errorf("postgres: not connected")
	}
	return s.psql.Ping(ctx)
}

func (s *Storage) Close(ctx context.Context) error {
	if s.psql != nil {
		s.psql.Close()
		s.psql = nil
	}
	return nil
}
