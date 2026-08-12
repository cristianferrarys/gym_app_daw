package repository_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/gymapp/backend/internal/config"
	"github.com/gymapp/backend/internal/database"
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
