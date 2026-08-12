// Package database maneja la creación del pool de conexiones a PostgreSQL.
package database

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

// maxConns es el límite explícito de conexiones concurrentes del pool
// (mitigación #7 del threat model FEAT-001: evita agotar las conexiones de
// Postgres bajo carga).
const maxConns = 10

// NewPool crea y valida un pool de conexiones a PostgreSQL a partir de un
// DSN. Nunca hace panic: cualquier fallo (DSN inválido, ping fallido) se
// retorna como un error envuelto para que el caller decida cómo reaccionar
// (ver cmd/api/main.go).
func NewPool(ctx context.Context, dsn string) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("connect to postgres: %w", err)
	}

	cfg.MaxConns = maxConns

	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("connect to postgres: %w", err)
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("connect to postgres: %w", err)
	}

	return pool, nil
}
