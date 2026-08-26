package repository_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/gymapp/backend/internal/config"
	"github.com/gymapp/backend/internal/database"
	"github.com/gymapp/backend/internal/models"
	"github.com/gymapp/backend/internal/repository"
)

// testPool es el pool compartido por todos los tests de este paquete,
// inicializado una sola vez en TestMain contra el Postgres dockerizado
// (docker compose up -d db, Bloque 1) con su seed idempotente. Los tests son
// de solo lectura sobre esos datos: no insertan ni mutan filas del seed
// (Regla #0 de testing.instructions.md).
var testPool *pgxpool.Pool

func TestMain(m *testing.M) {
	loadDotEnvIfMissing()

	cfg, err := config.Load()
	if err != nil {
		panic("repository tests require Postgres env vars (ver .env.example): " + err.Error())
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	pool, err := database.NewPool(ctx, cfg.DSN())
	cancel()
	if err != nil {
		panic("repository tests require a running Postgres (docker compose up -d db): " + err.Error())
	}
	testPool = pool

	code := m.Run()
	testPool.Close()
	os.Exit(code)
}

// loadDotEnvIfMissing puebla las variables POSTGRES_* desde el .env de la
// raíz del repo cuando no están ya exportadas en el proceso — replica lo que
// hace docker compose para el servicio db, para que `go test
// ./internal/repository/...` funcione apenas después de
// `docker compose up -d db`, sin requerir un `source .env` manual.
func loadDotEnvIfMissing() {
	if os.Getenv("POSTGRES_USER") != "" {
		return
	}

	path := filepath.Join("..", "..", ".env")
	data, err := os.ReadFile(path)
	if err != nil {
		return
	}

	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}
		key := strings.TrimSpace(parts[0])
		value := strings.TrimSpace(parts[1])
		if os.Getenv(key) == "" {
			_ = os.Setenv(key, value)
		}
	}
}

// TestFindByCodigoAcceso_Found retorna el cliente correcto para un código
// sembrado — apoya AC-01.
func TestFindByCodigoAcceso_Found(t *testing.T) {
	repo := repository.NewClienteRepository(testPool)
	ctx := context.Background()

	cliente, err := repo.FindByCodigoAcceso(ctx, "AAA111")

	require.NoError(t, err)
	require.NotNil(t, cliente)
	assert.Equal(t, "Socio A", cliente.Nombre)
	assert.Equal(t, "socio.a@example.com", cliente.Email)
	assert.Equal(t, "+54-11-0000-0001", cliente.Telefono)
	assert.Equal(t, "AAA111", cliente.CodigoAcceso)
	assert.Equal(t, "activo", cliente.Estado)
}

// TestFindByCodigoAcceso_NotFound retorna ErrClienteNotFound para un código
// desconocido — apoya AC-03.
func TestFindByCodigoAcceso_NotFound(t *testing.T) {
	repo := repository.NewClienteRepository(testPool)
	ctx := context.Background()

	cliente, err := repo.FindByCodigoAcceso(ctx, "ZZZ999")

	assert.Nil(t, cliente)
	assert.True(t, errors.Is(err, repository.ErrClienteNotFound), "expected ErrClienteNotFound, got %v", err)
}

// --- Tests de escritura (Create/List/UpdateDatos/UpdateEstado) ---
//
// Primer precedente en este repo de tests que escriben en la DB (ver
// "Decisiones de diseño" del spec de FEAT-006). Cada test que crea una fila
// la registra en t.Cleanup para borrarla con un DELETE directo sobre
// testPool (no hay método Delete en el repositorio, y no está en el
// alcance de este bloque) — nunca se toca ni se deja sin borrar una fila
// propia, y nunca se tocan las filas del seed (AAA111/BBB222/CCC333,
// socio.*@example.com). Regla #0 de .daw/rules/testing.instructions.md.

// uniqueEmail/uniqueCodigo generan valores derivados de un UUID random para
// que corridas sucesivas del mismo test (o de toda la suite, dos veces
// seguidas) nunca colisionen entre sí ni con el seed.
func uniqueEmail() string {
	return fmt.Sprintf("cliente-%s@test.example", strings.ToLower(uuid.New().String()[:8]))
}

func uniqueCodigo() string {
	// CHAR(6): toma los primeros 6 caracteres hex de un UUID nuevo.
	raw := strings.ToUpper(strings.ReplaceAll(uuid.New().String(), "-", ""))
	return raw[:6]
}

// createTestCliente crea una fila propia del test vía el repositorio bajo
// prueba y registra su borrado en t.Cleanup — ver nota de "Tests de
// escritura" arriba.
func createTestCliente(t *testing.T, repo repository.ClienteRepository, nombre, email, telefono, codigo string) *models.Cliente {
	t.Helper()

	cliente, err := repo.Create(context.Background(), nombre, email, telefono, codigo)
	require.NoError(t, err)

	t.Cleanup(func() {
		_, delErr := testPool.Exec(context.Background(), "DELETE FROM clientes WHERE id = $1", cliente.ID)
		require.NoError(t, delErr)
	})

	return cliente
}

// TestCreate_ValidData_ReturnsActivoCliente valida que Create persiste el
// codigo_acceso pasado por el caller y fija estado "activo" — apoya AC-01
// (parcial: la generación/reintento del código lo valida el service en el
// Bloque 2).
func TestCreate_ValidData_ReturnsActivoCliente(t *testing.T) {
	repo := repository.NewClienteRepository(testPool)
	email := uniqueEmail()
	codigo := uniqueCodigo()

	cliente := createTestCliente(t, repo, "Cliente De Prueba", email, "+54-11-9999-0000", codigo)

	assert.Equal(t, "Cliente De Prueba", cliente.Nombre)
	assert.Equal(t, email, cliente.Email)
	assert.Equal(t, "+54-11-9999-0000", cliente.Telefono)
	assert.Equal(t, codigo, cliente.CodigoAcceso)
	assert.Equal(t, "activo", cliente.Estado)
	assert.NotEqual(t, uuid.Nil, cliente.ID)
}

// TestCreate_DuplicateEmail_ReturnsErrEmailTaken valida AC-02: un email ya
// sembrado (socio.a@example.com) no crea un cliente nuevo.
func TestCreate_DuplicateEmail_ReturnsErrEmailTaken(t *testing.T) {
	repo := repository.NewClienteRepository(testPool)

	cliente, err := repo.Create(context.Background(), "Otro Nombre", "socio.a@example.com", "+54-11-1111-1111", uniqueCodigo())

	assert.Nil(t, cliente)
	assert.True(t, errors.Is(err, repository.ErrEmailTaken), "expected ErrEmailTaken, got %v", err)
}

// TestCreate_DuplicateCodigoAcceso_ReturnsErrCodigoAccesoTaken valida que un
// codigo_acceso ya sembrado ("AAA111") no crea un cliente nuevo.
func TestCreate_DuplicateCodigoAcceso_ReturnsErrCodigoAccesoTaken(t *testing.T) {
	repo := repository.NewClienteRepository(testPool)

	cliente, err := repo.Create(context.Background(), "Otro Nombre", uniqueEmail(), "+54-11-2222-2222", "AAA111")

	assert.Nil(t, cliente)
	assert.True(t, errors.Is(err, repository.ErrCodigoAccesoTaken), "expected ErrCodigoAccesoTaken, got %v", err)
}

// TestList_PageSizeAndTotal_MirrorsPagoRepositoryPattern valida AC-03/AC-04
// (parcial): sobre los 3 clientes sembrados + 1 creado en este test (total
// 4), page=1/size=2 retorna exactamente 2 filas y total=4.
func TestList_PageSizeAndTotal_MirrorsPagoRepositoryPattern(t *testing.T) {
	repo := repository.NewClienteRepository(testPool)
	createTestCliente(t, repo, "Cliente Listado", uniqueEmail(), "+54-11-3333-3333", uniqueCodigo())

	clientes, total, err := repo.List(context.Background(), 1, 2)

	require.NoError(t, err)
	assert.Equal(t, 4, total, "3 sembrados + 1 creado en este test")
	assert.Len(t, clientes, 2)
}

// TestUpdateDatos_ValidData_UpdatesAndReturns valida AC-05: actualiza
// nombre/email/telefono de un cliente creado en este test y los retorna.
func TestUpdateDatos_ValidData_UpdatesAndReturns(t *testing.T) {
	repo := repository.NewClienteRepository(testPool)
	original := createTestCliente(t, repo, "Nombre Original", uniqueEmail(), "+54-11-4444-4444", uniqueCodigo())

	nuevoEmail := uniqueEmail()
	actualizado, err := repo.UpdateDatos(context.Background(), original.ID, "Nombre Actualizado", nuevoEmail, "+54-11-5555-5555")

	require.NoError(t, err)
	assert.Equal(t, original.ID, actualizado.ID)
	assert.Equal(t, "Nombre Actualizado", actualizado.Nombre)
	assert.Equal(t, nuevoEmail, actualizado.Email)
	assert.Equal(t, "+54-11-5555-5555", actualizado.Telefono)
	assert.Equal(t, original.CodigoAcceso, actualizado.CodigoAcceso, "UpdateDatos no toca codigo_acceso")
}

// TestUpdateDatos_NotFound_ReturnsErrClienteNotFound valida AC-06: un id que
// no existe no modifica ningún registro y responde ErrClienteNotFound.
func TestUpdateDatos_NotFound_ReturnsErrClienteNotFound(t *testing.T) {
	repo := repository.NewClienteRepository(testPool)

	cliente, err := repo.UpdateDatos(context.Background(), uuid.New(), "Nombre", uniqueEmail(), "+54-11-0000-0000")

	assert.Nil(t, cliente)
	assert.True(t, errors.Is(err, repository.ErrClienteNotFound), "expected ErrClienteNotFound, got %v", err)
}

// TestUpdateDatos_EmailTakenByAnother_ReturnsErrEmailTaken valida que
// intentar reusar el email de otro cliente (el seed, en este caso) falla con
// ErrEmailTaken sin modificar el registro propio del test.
func TestUpdateDatos_EmailTakenByAnother_ReturnsErrEmailTaken(t *testing.T) {
	repo := repository.NewClienteRepository(testPool)
	propio := createTestCliente(t, repo, "Cliente Propio", uniqueEmail(), "+54-11-6666-6666", uniqueCodigo())

	cliente, err := repo.UpdateDatos(context.Background(), propio.ID, "Cliente Propio", "socio.a@example.com", "+54-11-6666-6666")

	assert.Nil(t, cliente)
	assert.True(t, errors.Is(err, repository.ErrEmailTaken), "expected ErrEmailTaken, got %v", err)
}

// TestUpdateEstado_EachValue_UpdatesAndReturns valida AC-07 para los 3
// valores permitidos de estado, sobre un cliente creado en este test.
func TestUpdateEstado_EachValue_UpdatesAndReturns(t *testing.T) {
	repo := repository.NewClienteRepository(testPool)
	cliente := createTestCliente(t, repo, "Cliente Estado", uniqueEmail(), "+54-11-7777-7777", uniqueCodigo())

	for _, estado := range []string{"activo", "inactivo", "moroso"} {
		t.Run(estado, func(t *testing.T) {
			actualizado, err := repo.UpdateEstado(context.Background(), cliente.ID, estado)

			require.NoError(t, err)
			assert.Equal(t, cliente.ID, actualizado.ID)
			assert.Equal(t, estado, actualizado.Estado)
		})
	}
}

// TestUpdateEstado_NotFound_ReturnsErrClienteNotFound valida que un id
// inexistente responde ErrClienteNotFound sin modificar ningún registro.
func TestUpdateEstado_NotFound_ReturnsErrClienteNotFound(t *testing.T) {
	repo := repository.NewClienteRepository(testPool)

	cliente, err := repo.UpdateEstado(context.Background(), uuid.New(), "inactivo")

	assert.Nil(t, cliente)
	assert.True(t, errors.Is(err, repository.ErrClienteNotFound), "expected ErrClienteNotFound, got %v", err)
}

// TestFindByID_Found valida que FindByID (FEAT-010 Bloque 1) retorna el
// cliente correcto por id — usado por PagoService.RegistrarPago (Bloque 2)
// para validar que el cliente_id de un pago existe antes de insertarlo.
func TestFindByID_Found(t *testing.T) {
	repo := repository.NewClienteRepository(testPool)
	ctx := context.Background()

	cliente, err := repo.FindByCodigoAcceso(ctx, "AAA111")
	require.NoError(t, err)

	found, err := repo.FindByID(ctx, cliente.ID)

	require.NoError(t, err)
	require.NotNil(t, found)
	assert.Equal(t, cliente.ID, found.ID)
	assert.Equal(t, "Socio A", found.Nombre)
	assert.Equal(t, "socio.a@example.com", found.Email)
}

// TestFindByID_NotFound valida el sad path: un id sin cliente asociado
// responde ErrClienteNotFound.
func TestFindByID_NotFound(t *testing.T) {
	repo := repository.NewClienteRepository(testPool)
	ctx := context.Background()

	cliente, err := repo.FindByID(ctx, uuid.New())

	assert.Nil(t, cliente)
	assert.True(t, errors.Is(err, repository.ErrClienteNotFound), "expected ErrClienteNotFound, got %v", err)
}
