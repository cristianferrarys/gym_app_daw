package services_test

import (
	"context"
	"errors"
	"testing"
	"time"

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

	// findByIDFn es un func-opcional para FindByID (usado por
	// PagoService.RegistrarPago, Bloque 2). Si es nil, cae al mismo
	// cliente/err que usa FindByCodigoAcceso — alcanza para los tests que no
	// necesitan distinguir ambos métodos.
	findByIDFn func(ctx context.Context, id uuid.UUID) (*models.Cliente, error)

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

func (f *fakeClienteRepo) FindByID(ctx context.Context, id uuid.UUID) (*models.Cliente, error) {
	if f.findByIDFn != nil {
		return f.findByIDFn(ctx, id)
	}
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

	// calledClienteID registra con qué filtro fue invocado List — nil si se
	// listó sin filtro, no-nil si se filtró por cliente. Permite a los tests
	// de ListarPagos (Bloque 2) verificar que el filtro llega intacto al
	// repositorio.
	calledClienteID *uuid.UUID

	createFn func(ctx context.Context, pago models.Pago) (*models.Pago, error)
	listFn   func(ctx context.Context, clienteID *uuid.UUID, page, size int) ([]models.Pago, int, error)
	deleteFn func(ctx context.Context, id uuid.UUID) error
}

func (f *fakePagoRepo) ListByClienteID(ctx context.Context, clienteID uuid.UUID, page, size int) ([]models.Pago, int, error) {
	f.calledPage = page
	f.calledSize = size
	return f.pagos, f.total, f.err
}

func (f *fakePagoRepo) Create(ctx context.Context, pago models.Pago) (*models.Pago, error) {
	if f.createFn != nil {
		return f.createFn(ctx, pago)
	}
	return nil, nil
}

func (f *fakePagoRepo) List(ctx context.Context, clienteID *uuid.UUID, page, size int) ([]models.Pago, int, error) {
	f.calledPage = page
	f.calledSize = size
	f.calledClienteID = clienteID
	if f.listFn != nil {
		return f.listFn(ctx, clienteID, page, size)
	}
	return f.pagos, f.total, f.err
}

func (f *fakePagoRepo) Delete(ctx context.Context, id uuid.UUID) error {
	if f.deleteFn != nil {
		return f.deleteFn(ctx, id)
	}
	return nil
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
			svc := services.NewPagoService(clienteRepo, pagoRepo, &fakePlanRepo{})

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
	svc := services.NewPagoService(clienteRepo, pagoRepo, &fakePlanRepo{})

	_, err := svc.GetHistorial(context.Background(), "ZZZ999", nil, nil)

	assert.ErrorIs(t, err, services.ErrSocioNotFound)
}

// TestRegistrarPago_ClienteYPlanExistentes_CreaElPago valida AC-01: si el
// cliente y el plan existen, RegistrarPago arma el models.Pago con los datos
// recibidos y delega la creación a pagoRepo.Create.
func TestRegistrarPago_ClienteYPlanExistentes_CreaElPago(t *testing.T) {
	clienteID := uuid.New()
	cliente := &models.Cliente{ID: clienteID}
	plan := &models.Plan{ID: 1, Nombre: "Mensual", Precio: 5000, DuracionDias: 30}
	fechaPago := time.Date(2026, 8, 23, 0, 0, 0, 0, time.UTC)
	fechaVencimiento := time.Date(2026, 9, 23, 0, 0, 0, 0, time.UTC)
	creado := &models.Pago{ID: uuid.New(), ClienteID: clienteID, PlanID: 1, Monto: 5000, FechaPago: fechaPago, MetodoPago: "efectivo", FechaVencimiento: fechaVencimiento}

	clienteRepo := &fakeClienteRepo{cliente: cliente}
	planRepo := &fakePlanRepo{findByIDFn: func(ctx context.Context, id int) (*models.Plan, error) {
		assert.Equal(t, 1, id)
		return plan, nil
	}}
	callCount := 0
	pagoRepo := &fakePagoRepo{createFn: func(ctx context.Context, pago models.Pago) (*models.Pago, error) {
		callCount++
		assert.Equal(t, clienteID, pago.ClienteID)
		assert.Equal(t, 1, pago.PlanID)
		assert.Equal(t, 5000.0, pago.Monto)
		assert.Equal(t, "efectivo", pago.MetodoPago)
		return creado, nil
	}}
	svc := services.NewPagoService(clienteRepo, pagoRepo, planRepo)

	pago, err := svc.RegistrarPago(context.Background(), clienteID, 1, 5000, fechaPago, fechaVencimiento, "efectivo")

	require.NoError(t, err)
	assert.Equal(t, creado, pago)
	assert.Equal(t, 1, callCount)
}

// TestRegistrarPago_ClienteInexistente_DevuelveErrClienteNotFound_SinCrearPago
// valida AC-05: si el clienteID no existe, RegistrarPago traduce el sentinel
// del repositorio a services.ErrClienteNotFound (mismo que ya usan
// CrearCliente/ActualizarCliente) y nunca llama a pagoRepo.Create.
func TestRegistrarPago_ClienteInexistente_DevuelveErrClienteNotFound_SinCrearPago(t *testing.T) {
	clienteRepo := &fakeClienteRepo{err: repository.ErrClienteNotFound}
	planRepo := &fakePlanRepo{}
	createCalled := false
	pagoRepo := &fakePagoRepo{createFn: func(ctx context.Context, pago models.Pago) (*models.Pago, error) {
		createCalled = true
		return nil, nil
	}}
	svc := services.NewPagoService(clienteRepo, pagoRepo, planRepo)

	pago, err := svc.RegistrarPago(context.Background(), uuid.New(), 1, 5000, time.Now(), time.Now(), "efectivo")

	assert.Nil(t, pago)
	assert.ErrorIs(t, err, services.ErrClienteNotFound)
	assert.False(t, createCalled, "pagoRepo.Create no debe llamarse si el cliente no existe")
}

// TestRegistrarPago_PlanInexistente_DevuelveErrPlanNotFound_SinCrearPago
// valida AC-06: si el planID no existe, RegistrarPago traduce el sentinel
// del repositorio a services.ErrPlanNotFound (mismo que ya usan
// CrearPlan/ActualizarPlan) y nunca llama a pagoRepo.Create.
func TestRegistrarPago_PlanInexistente_DevuelveErrPlanNotFound_SinCrearPago(t *testing.T) {
	cliente := &models.Cliente{ID: uuid.New()}
	clienteRepo := &fakeClienteRepo{cliente: cliente}
	planRepo := &fakePlanRepo{findByIDFn: func(ctx context.Context, id int) (*models.Plan, error) {
		return nil, repository.ErrPlanNotFound
	}}
	createCalled := false
	pagoRepo := &fakePagoRepo{createFn: func(ctx context.Context, pago models.Pago) (*models.Pago, error) {
		createCalled = true
		return nil, nil
	}}
	svc := services.NewPagoService(clienteRepo, pagoRepo, planRepo)

	pago, err := svc.RegistrarPago(context.Background(), cliente.ID, 999, 5000, time.Now(), time.Now(), "efectivo")

	assert.Nil(t, pago)
	assert.ErrorIs(t, err, services.ErrPlanNotFound)
	assert.False(t, createCalled, "pagoRepo.Create no debe llamarse si el plan no existe")
}

// TestRegistrarPago_ClienteRepoGenericError_PropagatesWrapped valida que un
// error genérico (no-sentinel) de clienteRepo.FindByID se propaga envuelto,
// sin traducirse a services.ErrClienteNotFound — mismo patrón que
// TestPlanService_CrearPlan_GenericError_PropagatesWrapped (planes_test.go).
func TestRegistrarPago_ClienteRepoGenericError_PropagatesWrapped(t *testing.T) {
	dbErr := errors.New("some db failure")
	clienteRepo := &fakeClienteRepo{err: dbErr}
	planRepo := &fakePlanRepo{}
	pagoRepo := &fakePagoRepo{}
	svc := services.NewPagoService(clienteRepo, pagoRepo, planRepo)

	pago, err := svc.RegistrarPago(context.Background(), uuid.New(), 1, 5000, time.Now(), time.Now(), "efectivo")

	assert.Nil(t, pago)
	require.Error(t, err)
	assert.NotErrorIs(t, err, services.ErrClienteNotFound)
}

// TestRegistrarPago_PlanRepoGenericError_PropagatesWrapped valida que un
// error genérico (no-sentinel) de planRepo.FindByID se propaga envuelto, sin
// traducirse a services.ErrPlanNotFound.
func TestRegistrarPago_PlanRepoGenericError_PropagatesWrapped(t *testing.T) {
	cliente := &models.Cliente{ID: uuid.New()}
	dbErr := errors.New("some db failure")
	clienteRepo := &fakeClienteRepo{cliente: cliente}
	planRepo := &fakePlanRepo{findByIDFn: func(ctx context.Context, id int) (*models.Plan, error) {
		return nil, dbErr
	}}
	pagoRepo := &fakePagoRepo{}
	svc := services.NewPagoService(clienteRepo, pagoRepo, planRepo)

	pago, err := svc.RegistrarPago(context.Background(), cliente.ID, 1, 5000, time.Now(), time.Now(), "efectivo")

	assert.Nil(t, pago)
	require.Error(t, err)
	assert.NotErrorIs(t, err, services.ErrPlanNotFound)
}

// TestRegistrarPago_PagoRepoGenericError_PropagatesWrapped valida que un
// error genérico de pagoRepo.Create (ya validados cliente y plan) se propaga
// envuelto.
func TestRegistrarPago_PagoRepoGenericError_PropagatesWrapped(t *testing.T) {
	cliente := &models.Cliente{ID: uuid.New()}
	plan := &models.Plan{ID: 1}
	dbErr := errors.New("some db failure")
	clienteRepo := &fakeClienteRepo{cliente: cliente}
	planRepo := &fakePlanRepo{findByIDFn: func(ctx context.Context, id int) (*models.Plan, error) {
		return plan, nil
	}}
	pagoRepo := &fakePagoRepo{createFn: func(ctx context.Context, pago models.Pago) (*models.Pago, error) {
		return nil, dbErr
	}}
	svc := services.NewPagoService(clienteRepo, pagoRepo, planRepo)

	pago, err := svc.RegistrarPago(context.Background(), cliente.ID, 1, 5000, time.Now(), time.Now(), "efectivo")

	assert.Nil(t, pago)
	require.Error(t, err)
}

// TestListarPagos_SinFiltro_DevuelveTodos valida AC-02: sin clienteID,
// ListarPagos delega a pagoRepo.List con clienteID nil y retorna todos los
// pagos junto con el total.
func TestListarPagos_SinFiltro_DevuelveTodos(t *testing.T) {
	pagos := []models.Pago{
		{ID: uuid.New(), ClienteID: uuid.New(), PlanID: 1, Monto: 5000},
		{ID: uuid.New(), ClienteID: uuid.New(), PlanID: 2, Monto: 12000},
	}
	pagoRepo := &fakePagoRepo{pagos: pagos, total: 2}
	svc := services.NewPagoService(&fakeClienteRepo{}, pagoRepo, &fakePlanRepo{})

	result, err := svc.ListarPagos(context.Background(), nil, nil, nil)

	require.NoError(t, err)
	assert.Equal(t, pagos, result.Pagos)
	assert.Equal(t, 2, result.Total)
	assert.Nil(t, pagoRepo.calledClienteID, "sin filtro, calledClienteID debe ser nil")
}

// TestListarPagos_ConClienteID_Filtra valida AC-03: con clienteID,
// ListarPagos delega a pagoRepo.List con ese filtro intacto.
func TestListarPagos_ConClienteID_Filtra(t *testing.T) {
	clienteID := uuid.New()
	pagosDelCliente := []models.Pago{
		{ID: uuid.New(), ClienteID: clienteID, PlanID: 1, Monto: 5000},
	}
	pagoRepo := &fakePagoRepo{pagos: pagosDelCliente, total: 1}
	svc := services.NewPagoService(&fakeClienteRepo{}, pagoRepo, &fakePlanRepo{})

	result, err := svc.ListarPagos(context.Background(), &clienteID, nil, nil)

	require.NoError(t, err)
	assert.Equal(t, pagosDelCliente, result.Pagos)
	assert.Equal(t, 1, result.Total)
	require.NotNil(t, pagoRepo.calledClienteID)
	assert.Equal(t, clienteID, *pagoRepo.calledClienteID)
}

// TestEliminarPago_Existente_LoElimina valida AC-04: EliminarPago delega
// directo a pagoRepo.Delete sin error.
func TestEliminarPago_Existente_LoElimina(t *testing.T) {
	id := uuid.New()
	callCount := 0
	pagoRepo := &fakePagoRepo{deleteFn: func(ctx context.Context, deletedID uuid.UUID) error {
		callCount++
		assert.Equal(t, id, deletedID)
		return nil
	}}
	svc := services.NewPagoService(&fakeClienteRepo{}, pagoRepo, &fakePlanRepo{})

	err := svc.EliminarPago(context.Background(), id)

	require.NoError(t, err)
	assert.Equal(t, 1, callCount)
}

// TestEliminarPago_Inexistente_DevuelveErrPagoNotFound valida AC-07: si el
// repositorio devuelve repository.ErrPagoNotFound, el service lo traduce a
// services.ErrPagoNotFound — mismo patrón que PlanService.EliminarPlan.
func TestEliminarPago_Inexistente_DevuelveErrPagoNotFound(t *testing.T) {
	pagoRepo := &fakePagoRepo{deleteFn: func(ctx context.Context, id uuid.UUID) error {
		return repository.ErrPagoNotFound
	}}
	svc := services.NewPagoService(&fakeClienteRepo{}, pagoRepo, &fakePlanRepo{})

	err := svc.EliminarPago(context.Background(), uuid.New())

	assert.ErrorIs(t, err, services.ErrPagoNotFound)
}
