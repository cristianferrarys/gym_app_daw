// Package repository implementa el acceso a datos sobre PostgreSQL para las
// entidades clientes/pagos/planes, aislado detrás de interfaces para que las
// capas superiores (services) no dependan de pgx directamente.
package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/gymapp/backend/internal/models"
)

// ErrPlanNotFound es el sentinel retornado cuando no existe ningún plan para
// el id consultado en Update/Delete.
var ErrPlanNotFound = errors.New("plan not found")

// PlanRepository define el acceso a la tabla `planes`: alta, listado
// completo (sin paginar, NFR-04), actualización y baja.
type PlanRepository interface {
	Create(ctx context.Context, nombre string, precio float64, duracionDias int) (*models.Plan, error)
	List(ctx context.Context) ([]models.Plan, int, error)
	Update(ctx context.Context, id int, nombre string, precio float64, duracionDias int) (*models.Plan, error)
	Delete(ctx context.Context, id int) error
}

// pgPlanRepository implementa PlanRepository sobre PostgreSQL vía pgxpool.
type pgPlanRepository struct {
	pool *pgxpool.Pool
}

// NewPlanRepository construye un PlanRepository respaldado por Postgres.
func NewPlanRepository(pool *pgxpool.Pool) PlanRepository {
	return &pgPlanRepository{pool: pool}
}

// Create inserta un plan nuevo. Sin manejo de unique_violation: `planes` no
// tiene ninguna constraint UNIQUE en este ticket (ver "Decisiones de diseño"
// del spec de FEAT-008). Los CHECK de precio/duracion_dias en DB rechazan el
// insert con un error de Postgres que se envuelve sin traducir — el
// binding del handler (Bloque 3) es la primera línea de defensa.
func (r *pgPlanRepository) Create(ctx context.Context, nombre string, precio float64, duracionDias int) (*models.Plan, error) {
	const query = `
		INSERT INTO planes (nombre, precio, duracion_dias)
		VALUES ($1, $2, $3)
		RETURNING id, nombre, precio, duracion_dias
	`

	var p models.Plan
	err := r.pool.QueryRow(ctx, query, nombre, precio, duracionDias).Scan(
		&p.ID, &p.Nombre, &p.Precio, &p.DuracionDias,
	)
	if err != nil {
		return nil, fmt.Errorf("create plan: %w", err)
	}

	return &p, nil
}

// List retorna todos los planes ordenados por nombre ascendente, junto con
// el total — sin LIMIT/OFFSET (NFR-04: volumen bajo esperado), a diferencia
// de ClienteRepository.List.
func (r *pgPlanRepository) List(ctx context.Context) ([]models.Plan, int, error) {
	const listQuery = `
		SELECT id, nombre, precio, duracion_dias
		FROM planes
		ORDER BY nombre ASC
	`

	rows, err := r.pool.Query(ctx, listQuery)
	if err != nil {
		return nil, 0, fmt.Errorf("list planes: %w", err)
	}
	defer rows.Close()

	planes := []models.Plan{}
	for rows.Next() {
		var p models.Plan
		if err := rows.Scan(&p.ID, &p.Nombre, &p.Precio, &p.DuracionDias); err != nil {
			return nil, 0, fmt.Errorf("list planes: %w", err)
		}
		planes = append(planes, p)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("list planes: %w", err)
	}

	const countQuery = `SELECT COUNT(*) FROM planes`

	var total int
	if err := r.pool.QueryRow(ctx, countQuery).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count planes: %w", err)
	}

	return planes, total, nil
}

// Update actualiza nombre/precio/duracion_dias de un plan existente.
// pgx.ErrNoRows -> ErrPlanNotFound.
func (r *pgPlanRepository) Update(ctx context.Context, id int, nombre string, precio float64, duracionDias int) (*models.Plan, error) {
	const query = `
		UPDATE planes
		SET nombre = $1, precio = $2, duracion_dias = $3
		WHERE id = $4
		RETURNING id, nombre, precio, duracion_dias
	`

	var p models.Plan
	err := r.pool.QueryRow(ctx, query, nombre, precio, duracionDias, id).Scan(
		&p.ID, &p.Nombre, &p.Precio, &p.DuracionDias,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrPlanNotFound
		}
		return nil, fmt.Errorf("update plan: %w", err)
	}

	return &p, nil
}

// Delete elimina un plan existente. Un DELETE sin RETURNING no produce
// pgx.ErrNoRows ante 0 filas afectadas (a diferencia de Update) — se
// verifica CommandTag.RowsAffected() para detectar el caso not-found.
func (r *pgPlanRepository) Delete(ctx context.Context, id int) error {
	const query = `DELETE FROM planes WHERE id = $1`

	tag, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("delete plan: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrPlanNotFound
	}

	return nil
}
