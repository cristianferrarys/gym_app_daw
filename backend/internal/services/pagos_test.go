package services_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/gymapp/backend/internal/models"
	"github.com/gymapp/backend/internal/repository"
	"github.com/gymapp/backend/internal/services"
)

// fakeClienteRepo es un doble de prueba escrito a mano para
// repository.ClienteRepository — la interfaz es lo bastante chica como para
// no justificar una librería de mocking (convención del bloque). Los 4
// stubs agregados en este bloque (Create/List/UpdateDatos/UpdateEstado) no
// tienen tests propios todavía en este paquete — ClienteService llega en el
// Bloque 2 — solo existen para que services_test siga compilando (Go exige
// satisfacción completa de la interfaz). createFn es un func-opcional (en
// vez de un valor fijo) porque el Bloque 2 necesita simular un resultado
// distinto en llamadas sucesivas para testear el retry de
// ClienteService.CrearCliente — un campo fijo no alcanza para eso.
type fakeClienteRepo struct {
	cliente *models.Cliente
	err     error

	createFn func(ctx context.Context, nombre, email, telefono, codigo string) (*models.Cliente, error)

	listClientes []models.Cliente
	listTotal    int
	listErr      error
	// calledListPage/calledListSize registran con qué page/size fue invocado
	// List, para que los tests del Bloque 2 (services.ClienteService) puedan
	// verificar que la normalización ya ocurrió antes de llegar al
	// repositorio — mismo propósito que calledPage/calledSize en
	// fakePagoRepo.
	calledListPage int
	calledListSize int

	updateDatosFn  func(ctx context.Context, id uuid.UUID, nombre, email, telefono string) (*models.Cliente, error)
	updateEstadoFn func(ctx context.Context, id uuid.UUID, estado string) (*models.Cliente, error)
}

func (f *fakeClienteRepo) FindByCodigoAcceso(ctx context.Context, codigo string) (*models.Cliente, error) {
	return f.cliente, f.err
}

func (f *fakeClienteRepo) Create(ctx context.Context, nombre, email, telefono, codigo string) (*models.Cliente, error) {
	if f.createFn != nil {
		return f.createFn(ctx, nombre, email, telefono, codigo)
	}
	return nil, nil
}

func (f *fakeClienteRepo) List(ctx context.Context, page, size int) ([]models.Cliente, int, error) {
	f.calledListPage = page
	f.calledListSize = size
	return f.listClientes, f.listTotal, f.listErr
}

func (f *fakeClienteRepo) UpdateDatos(ctx context.Context, id uuid.UUID, nombre, email, telefono string) (*models.Cliente, error) {
	if f.updateDatosFn != nil {
		return f.updateDatosFn(ctx, id, nombre, email, telefono)
	}
	return nil, nil
}

func (f *fakeClienteRepo) UpdateEstado(ctx context.Context, id uuid.UUID, estado string) (*models.Cliente, error) {
	if f.updateEstadoFn != nil {
		return f.updateEstadoFn(ctx, id, estado)
	}
	return nil, nil
}

// fakePagoRepo es un doble de prueba para repository.PagoRepository. Registra
// con qué page/size fue invocado para que los tests puedan verificar que la
// normalización ya ocurrió antes de llegar al repositorio.
type fakePagoRepo struct {
	pagos      []models.Pago
	total      int
	err        error
	calledPage int
	calledSize int
}

func (f *fakePagoRepo) ListByClienteID(ctx context.Context, clienteID uuid.UUID, page, size int) ([]models.Pago, int, error) {
	f.calledPage = page
	f.calledSize = size
	return f.pagos, f.total, f.err
}

func intPtr(v int) *int { return &v }

// TestGetHistorial_DefaultsPageSize — unitario puro, repos mockeados, sin DB
// — valida AC-05: page/size nulos normalizan a (1, 20); size=500 clampea a
// 100; page=-5 clampea a 1; page=999999 clampea al tope de 10 000 (mitigación
// #3 del threat model, no está en el PRD).
func TestGetHistorial_DefaultsPageSize(t *testing.T) {
	cliente := &models.Cliente{ID: uuid.New(), CodigoAcceso: "AAA111"}

	cases := []struct {
		name         string
		page         *int
		size         *int
		expectedPage int
		expectedSize int
	}{
		{"page y size nulos -> (1, 20)", nil, nil, 1, 20},
		{"size=500 clampea a 100", nil, intPtr(500), 1, 100},
		{"page=-5 clampea a 1", intPtr(-5), nil, 1, 20},
		{"page=999999 clampea a 10000", intPtr(999999), nil, 10000, 20},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			clienteRepo := &fakeClienteRepo{cliente: cliente}
			pagoRepo := &fakePagoRepo{pagos: []models.Pago{}, total: 0}
			svc := services.NewPagoService(clienteRepo, pagoRepo)

			_, err := svc.GetHistorial(context.Background(), "AAA111", tc.page, tc.size)

			require.NoError(t, err)
			assert.Equal(t, tc.expectedPage, pagoRepo.calledPage, "page enviado al repositorio")
			assert.Equal(t, tc.expectedSize, pagoRepo.calledSize, "size enviado al repositorio")
		})
	}
}

// TestGetHistorial_ClienteNotFound_MapsToErrSocioNotFound valida que el
// service traduce el sentinel del repositorio (repository.ErrClienteNotFound)
// a su propio error tipado (services.ErrSocioNotFound) — es lo que el
// handler necesita para mapear a 404 sin depender del paquete repository.
func TestGetHistorial_ClienteNotFound_MapsToErrSocioNotFound(t *testing.T) {
	clienteRepo := &fakeClienteRepo{err: repository.ErrClienteNotFound}
	pagoRepo := &fakePagoRepo{}
	svc := services.NewPagoService(clienteRepo, pagoRepo)

	_, err := svc.GetHistorial(context.Background(), "ZZZ999", nil, nil)

	assert.ErrorIs(t, err, services.ErrSocioNotFound)
}
