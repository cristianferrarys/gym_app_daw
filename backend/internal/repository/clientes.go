// Package repository implementa el acceso a datos sobre PostgreSQL para las
// entidades clientes/pagos, aislado detrás de interfaces para que las capas
// superiores (services, en el Bloque 3) no dependan de pgx directamente.
package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/gymapp/backend/internal/models"
)

// ErrClienteNotFound es el sentinel retornado cuando no existe ningún
// cliente para el codigo_acceso o id consultado.
var ErrClienteNotFound = errors.New("cliente not found")

// ErrCodigoAccesoTaken es el sentinel retornado cuando el codigo_acceso
// pasado a Create ya está en uso (violación de la constraint única
// clientes_codigo_acceso_key). El caller (ClienteService, Bloque 2) es quien
// decide reintentar con un código nuevo.
var ErrCodigoAccesoTaken = errors.New("codigo_acceso already taken")

// ErrEmailTaken es el sentinel retornado cuando el email pasado a Create o
// UpdateDatos ya está en uso por otro cliente (violación de la constraint
// única clientes_email_key).
var ErrEmailTaken = errors.New("email already taken")

// uniqueViolation es el código SQLSTATE de Postgres para "unique_violation".
const uniqueViolation = "23505"

// ClienteRepository define el acceso a la tabla `clientes`: lectura por
// codigo_acceso (ya usada por el flujo de pagos) y las operaciones de alta,
// listado y actualización que necesita el CRUD de administración de este
// ticket.
type ClienteRepository interface {
	FindByCodigoAcceso(ctx context.Context, codigo string) (*models.Cliente, error)
	FindByID(ctx context.Context, id uuid.UUID) (*models.Cliente, error)
	Create(ctx context.Context, nombre, email, telefono, codigoAcceso string) (*models.Cliente, error)
	List(ctx context.Context, page, size int) ([]models.Cliente, int, error)
	UpdateDatos(ctx context.Context, id uuid.UUID, nombre, email, telefono string) (*models.Cliente, error)
	UpdateEstado(ctx context.Context, id uuid.UUID, estado string) (*models.Cliente, error)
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

// FindByID busca un cliente por su id (UUID). Retorna ErrClienteNotFound
// cuando no hay filas (mapeo de pgx.ErrNoRows) — usado por
// PagoService.RegistrarPago (FEAT-010, Bloque 2) para validar que el
// cliente_id de un pago existe antes de insertarlo.
func (r *pgClienteRepository) FindByID(ctx context.Context, id uuid.UUID) (*models.Cliente, error) {
	const query = `
		SELECT id, nombre, email, telefono, codigo_acceso, estado
		FROM clientes
		WHERE id = $1
	`

	var c models.Cliente
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&c.ID, &c.Nombre, &c.Email, &c.Telefono, &c.CodigoAcceso, &c.Estado,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrClienteNotFound
		}
		return nil, fmt.Errorf("find cliente by id: %w", err)
	}

	return &c, nil
}

// Create inserta un cliente nuevo con estado "activo" (literal en la query,
// nunca provisto por el caller — es una regla de negocio, no un dato de
// entrada). Sin reintento ante colisión de codigo_acceso: es responsabilidad
// del service (Bloque 2).
func (r *pgClienteRepository) Create(ctx context.Context, nombre, email, telefono, codigoAcceso string) (*models.Cliente, error) {
	const query = `
		INSERT INTO clientes (nombre, email, telefono, codigo_acceso, estado)
		VALUES ($1, $2, $3, $4, 'activo')
		RETURNING id, nombre, email, telefono, codigo_acceso, estado
	`

	var c models.Cliente
	err := r.pool.QueryRow(ctx, query, nombre, email, telefono, codigoAcceso).Scan(
		&c.ID, &c.Nombre, &c.Email, &c.Telefono, &c.CodigoAcceso, &c.Estado,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == uniqueViolation {
			switch pgErr.ConstraintName {
			case "clientes_codigo_acceso_key":
				return nil, ErrCodigoAccesoTaken
			case "clientes_email_key":
				return nil, ErrEmailTaken
			}
		}
		return nil, fmt.Errorf("create cliente: %w", err)
	}

	return &c, nil
}

// List retorna la página de clientes ordenada por nombre ascendente, junto
// con el total de clientes (sin paginar) — mismo patrón de dos queries que
// PagoRepository.ListByClienteID. page/size llegan ya normalizados por el
// caller (Bloque 2) — acá no se valida ni se clampea nada.
func (r *pgClienteRepository) List(ctx context.Context, page, size int) ([]models.Cliente, int, error) {
	offset := (page - 1) * size

	const listQuery = `
		SELECT id, nombre, email, telefono, codigo_acceso, estado
		FROM clientes
		ORDER BY nombre ASC
		LIMIT $1 OFFSET $2
	`

	rows, err := r.pool.Query(ctx, listQuery, size, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("list clientes: %w", err)
	}
	defer rows.Close()

	clientes := []models.Cliente{}
	for rows.Next() {
		var c models.Cliente
		if err := rows.Scan(&c.ID, &c.Nombre, &c.Email, &c.Telefono, &c.CodigoAcceso, &c.Estado); err != nil {
			return nil, 0, fmt.Errorf("list clientes: %w", err)
		}
		clientes = append(clientes, c)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("list clientes: %w", err)
	}

	const countQuery = `SELECT COUNT(*) FROM clientes`

	var total int
	if err := r.pool.QueryRow(ctx, countQuery).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count clientes: %w", err)
	}

	return clientes, total, nil
}

// UpdateDatos actualiza nombre/email/telefono de un cliente existente.
// pgx.ErrNoRows -> ErrClienteNotFound; 23505 en clientes_email_key ->
// ErrEmailTaken.
func (r *pgClienteRepository) UpdateDatos(ctx context.Context, id uuid.UUID, nombre, email, telefono string) (*models.Cliente, error) {
	const query = `
		UPDATE clientes
		SET nombre = $1, email = $2, telefono = $3
		WHERE id = $4
		RETURNING id, nombre, email, telefono, codigo_acceso, estado
	`

	var c models.Cliente
	err := r.pool.QueryRow(ctx, query, nombre, email, telefono, id).Scan(
		&c.ID, &c.Nombre, &c.Email, &c.Telefono, &c.CodigoAcceso, &c.Estado,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrClienteNotFound
		}
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == uniqueViolation && pgErr.ConstraintName == "clientes_email_key" {
			return nil, ErrEmailTaken
		}
		return nil, fmt.Errorf("update datos cliente: %w", err)
	}

	return &c, nil
}

// UpdateEstado actualiza el estado de un cliente existente. pgx.ErrNoRows ->
// ErrClienteNotFound. Sin manejo de unicidad: estado no es una columna
// única.
func (r *pgClienteRepository) UpdateEstado(ctx context.Context, id uuid.UUID, estado string) (*models.Cliente, error) {
	const query = `
		UPDATE clientes
		SET estado = $1
		WHERE id = $2
		RETURNING id, nombre, email, telefono, codigo_acceso, estado
	`

	var c models.Cliente
	err := r.pool.QueryRow(ctx, query, estado, id).Scan(
		&c.ID, &c.Nombre, &c.Email, &c.Telefono, &c.CodigoAcceso, &c.Estado,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrClienteNotFound
		}
		return nil, fmt.Errorf("update estado cliente: %w", err)
	}

	return &c, nil
}
