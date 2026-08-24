package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/gymapp/backend/internal/models"
)

// ErrPagoNotFound es el sentinel retornado por Delete cuando no existe
// ningún pago para el id consultado.
var ErrPagoNotFound = errors.New("pago not found")

// PagoRepository define el acceso a la tabla `pagos`: el historial de un
// cliente (ListByClienteID, usado por el endpoint de solo lectura del socio,
// FEAT-001) y el CRUD administrado (Create/List/Delete, FEAT-010). El filtro
// por cliente_id de ListByClienteID es lo que garantiza el aislamiento entre
// socios (AC-02 de FEAT-001) — nunca se lista sin ese WHERE.
type PagoRepository interface {
	ListByClienteID(ctx context.Context, clienteID uuid.UUID, page, size int) ([]models.Pago, int, error)
	Create(ctx context.Context, pago models.Pago) (*models.Pago, error)
	List(ctx context.Context, clienteID *uuid.UUID, page, size int) ([]models.Pago, int, error)
	Delete(ctx context.Context, id uuid.UUID) error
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

// Create inserta un pago nuevo y retorna la fila insertada, incluido el id
// generado por la DB. La FK pagos.plan_id → planes.id (agregada en este
// ticket, ver db/init.sql) y la FK cliente_id → clientes.id (ya existente)
// son la última línea de defensa contra referencias inválidas — el caller
// (PagoService.RegistrarPago, Bloque 2) valida existencia antes de llamar
// acá, pero cualquier violación de FK que igual llegue se envuelve sin
// traducir (no aplica un sentinel específico en este bloque).
func (r *pgPagoRepository) Create(ctx context.Context, pago models.Pago) (*models.Pago, error) {
	const query = `
		INSERT INTO pagos (cliente_id, plan_id, monto, fecha_pago, metodo_pago, fecha_vencimiento)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, cliente_id, plan_id, monto, fecha_pago, metodo_pago, fecha_vencimiento
	`

	var p models.Pago
	err := r.pool.QueryRow(ctx, query,
		pago.ClienteID, pago.PlanID, pago.Monto, pago.FechaPago, pago.MetodoPago, pago.FechaVencimiento,
	).Scan(&p.ID, &p.ClienteID, &p.PlanID, &p.Monto, &p.FechaPago, &p.MetodoPago, &p.FechaVencimiento)
	if err != nil {
		return nil, fmt.Errorf("create pago: %w", err)
	}

	return &p, nil
}

// List retorna la página de pagos ordenada por fecha_pago descendente, junto
// con el total (sin paginar). Si clienteID es nil, lista todos los pagos del
// gimnasio (uso administrado, FEAT-010); si no, filtra por ese cliente —
// mismo patrón de paginación (LIMIT/OFFSET + COUNT(*) separado) que
// ListByClienteID, que no se modifica.
func (r *pgPagoRepository) List(ctx context.Context, clienteID *uuid.UUID, page, size int) ([]models.Pago, int, error) {
	offset := (page - 1) * size

	const listQueryAll = `
		SELECT id, cliente_id, plan_id, monto, fecha_pago, metodo_pago, fecha_vencimiento
		FROM pagos
		ORDER BY fecha_pago DESC
		LIMIT $1 OFFSET $2
	`
	const listQueryByCliente = `
		SELECT id, cliente_id, plan_id, monto, fecha_pago, metodo_pago, fecha_vencimiento
		FROM pagos
		WHERE cliente_id = $1
		ORDER BY fecha_pago DESC
		LIMIT $2 OFFSET $3
	`

	var (
		rows pgx.Rows
		err  error
	)
	if clienteID == nil {
		rows, err = r.pool.Query(ctx, listQueryAll, size, offset)
	} else {
		rows, err = r.pool.Query(ctx, listQueryByCliente, *clienteID, size, offset)
	}
	if err != nil {
		return nil, 0, fmt.Errorf("list pagos: %w", err)
	}
	defer rows.Close()

	pagos := []models.Pago{}
	for rows.Next() {
		var p models.Pago
		if err := rows.Scan(&p.ID, &p.ClienteID, &p.PlanID, &p.Monto, &p.FechaPago, &p.MetodoPago, &p.FechaVencimiento); err != nil {
			return nil, 0, fmt.Errorf("list pagos: %w", err)
		}
		pagos = append(pagos, p)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("list pagos: %w", err)
	}

	const countQueryAll = `SELECT COUNT(*) FROM pagos`
	const countQueryByCliente = `SELECT COUNT(*) FROM pagos WHERE cliente_id = $1`

	var total int
	if clienteID == nil {
		err = r.pool.QueryRow(ctx, countQueryAll).Scan(&total)
	} else {
		err = r.pool.QueryRow(ctx, countQueryByCliente, *clienteID).Scan(&total)
	}
	if err != nil {
		return nil, 0, fmt.Errorf("count pagos: %w", err)
	}

	return pagos, total, nil
}

// Delete elimina un pago existente. Un DELETE sin RETURNING no produce
// pgx.ErrNoRows ante 0 filas afectadas — se verifica CommandTag.RowsAffected()
// para detectar el caso not-found, mismo patrón que PlanRepository.Delete.
func (r *pgPagoRepository) Delete(ctx context.Context, id uuid.UUID) error {
	const query = `DELETE FROM pagos WHERE id = $1`

	tag, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("delete pago: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrPagoNotFound
	}

	return nil
}
