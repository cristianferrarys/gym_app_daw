package repository

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/gymapp/backend/internal/models"
)

// PagoRepository define el acceso de solo lectura al historial de pagos de
// un cliente. El filtro por cliente_id es lo que garantiza el aislamiento
// entre socios (AC-02) — nunca se lista sin ese WHERE.
type PagoRepository interface {
	ListByClienteID(ctx context.Context, clienteID uuid.UUID, page, size int) ([]models.Pago, int, error)
}

// pgPagoRepository implementa PagoRepository sobre PostgreSQL vía pgxpool.
type pgPagoRepository struct {
	pool *pgxpool.Pool
}

// NewPagoRepository construye un PagoRepository respaldado por Postgres.
func NewPagoRepository(pool *pgxpool.Pool) PagoRepository {
	return &pgPagoRepository{pool: pool}
}

// ListByClienteID retorna la página de pagos de un cliente ordenada por
// fecha_pago descendente, junto con el total de pagos del cliente (sin
// paginar). page/size llegan ya normalizados por el caller (Bloque 3) — acá
// no se valida ni se clampea nada. Un cliente sin pagos no es un error:
// retorna ([]models.Pago{}, 0, nil).
func (r *pgPagoRepository) ListByClienteID(ctx context.Context, clienteID uuid.UUID, page, size int) ([]models.Pago, int, error) {
	offset := (page - 1) * size

	const listQuery = `
		SELECT id, monto, fecha_pago, metodo_pago, fecha_vencimiento, plan_id
		FROM pagos
		WHERE cliente_id = $1
		ORDER BY fecha_pago DESC
		LIMIT $2 OFFSET $3
	`

	rows, err := r.pool.Query(ctx, listQuery, clienteID, size, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("list pagos by cliente_id: %w", err)
	}
	defer rows.Close()

	pagos := []models.Pago{}
	for rows.Next() {
		var p models.Pago
		if err := rows.Scan(&p.ID, &p.Monto, &p.FechaPago, &p.MetodoPago, &p.FechaVencimiento, &p.PlanID); err != nil {
			return nil, 0, fmt.Errorf("list pagos by cliente_id: %w", err)
		}
		pagos = append(pagos, p)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("list pagos by cliente_id: %w", err)
	}

	const countQuery = `SELECT COUNT(*) FROM pagos WHERE cliente_id = $1`

	var total int
	if err := r.pool.QueryRow(ctx, countQuery, clienteID).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count pagos by cliente_id: %w", err)
	}

	return pagos, total, nil
}
