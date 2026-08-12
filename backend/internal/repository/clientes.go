// Package repository implementa el acceso a datos sobre PostgreSQL para las
// entidades clientes/pagos, aislado detrás de interfaces para que las capas
// superiores (services, en el Bloque 3) no dependan de pgx directamente.
package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/gymapp/backend/internal/models"
)

// ErrClienteNotFound es el sentinel retornado cuando no existe ningún
// cliente para el codigo_acceso consultado.
var ErrClienteNotFound = errors.New("cliente not found")

// ClienteRepository define el acceso de solo lectura a la tabla `clientes`
// que necesita este ticket.
type ClienteRepository interface {
	FindByCodigoAcceso(ctx context.Context, codigo string) (*models.Cliente, error)
}

// pgClienteRepository implementa ClienteRepository sobre PostgreSQL vía
// pgxpool.
type pgClienteRepository struct {
	pool *pgxpool.Pool
}

// NewClienteRepository construye un ClienteRepository respaldado por
// Postgres.
func NewClienteRepository(pool *pgxpool.Pool) ClienteRepository {
	return &pgClienteRepository{pool: pool}
}

// FindByCodigoAcceso busca un cliente por su código de acceso. Retorna
// ErrClienteNotFound cuando no hay filas (mapeo de pgx.ErrNoRows); cualquier
// otro error de DB se envuelve.
func (r *pgClienteRepository) FindByCodigoAcceso(ctx context.Context, codigo string) (*models.Cliente, error) {
	const query = `
		SELECT id, nombre, email, telefono, codigo_acceso, estado
		FROM clientes
		WHERE codigo_acceso = $1
	`

	var c models.Cliente
	err := r.pool.QueryRow(ctx, query, codigo).Scan(
		&c.ID, &c.Nombre, &c.Email, &c.Telefono, &c.CodigoAcceso, &c.Estado,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrClienteNotFound
		}
		return nil, fmt.Errorf("find cliente by codigo_acceso: %w", err)
	}

	return &c, nil
}
