package services_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/gymapp/backend/internal/models"
	"github.com/gymapp/backend/internal/repository"
	"github.com/gymapp/backend/internal/services"
)

// TestCrearCliente_Success_FirstAttempt valida que un Create exitoso al
// primer intento retorna el cliente sin reintentar — valida AC-01.
func TestCrearCliente_Success_FirstAttempt(t *testing.T) {
	expected := &models.Cliente{ID: uuid.New(), Nombre: "Juan", Email: "juan@example.com", Telefono: "111", Estado: "activo", CodigoAcceso: "AAA111"}

	callCount := 0
	repo := &fakeClienteRepo{
		createFn: func(ctx context.Context, nombre, email, telefono, codigo string) (*models.Cliente, error) {
			callCount++
			return expected, nil
		},
	}
	svc := services.NewClienteService(repo)

	cliente, err := svc.CrearCliente(context.Background(), "Juan", "juan@example.com", "111")

	require.NoError(t, err)
	assert.Equal(t, expected, cliente)
	assert.Equal(t, 1, callCount)
}

// TestCrearCliente_RetriesOnCodigoAccesoTaken valida que ante
// ErrCodigoAccesoTaken en los primeros 2 intentos y éxito en el 3ro,
// CrearCliente retorna el cliente y Create fue invocado exactamente 3 veces
// con 3 códigos distintos — valida AC-12/NFR-02.
func TestCrearCliente_RetriesOnCodigoAccesoTaken(t *testing.T) {
	expected := &models.Cliente{ID: uuid.New(), Nombre: "Juan", Email: "juan@example.com", Telefono: "111", Estado: "activo", CodigoAcceso: "ZZZ999"}

	callCount := 0
	var codigosUsados []string
	repo := &fakeClienteRepo{
		createFn: func(ctx context.Context, nombre, email, telefono, codigo string) (*models.Cliente, error) {
			callCount++
			codigosUsados = append(codigosUsados, codigo)
			if callCount <= 2 {
				return nil, repository.ErrCodigoAccesoTaken
			}
			return expected, nil
		},
	}
	svc := services.NewClienteService(repo)

	cliente, err := svc.CrearCliente(context.Background(), "Juan", "juan@example.com", "111")

	require.NoError(t, err)
	assert.Equal(t, expected, cliente)
	assert.Equal(t, 3, callCount, "Create debe haber sido invocado exactamente 3 veces")
	require.Len(t, codigosUsados, 3)
	assert.NotEqual(t, codigosUsados[0], codigosUsados[1], "cada reintento debe usar un código distinto")
	assert.NotEqual(t, codigosUsados[1], codigosUsados[2], "cada reintento debe usar un código distinto")
	assert.NotEqual(t, codigosUsados[0], codigosUsados[2], "cada reintento debe usar un código distinto")
}

// TestCrearCliente_ExhaustsRetries_ReturnsErrCodigoAccesoExhausted valida que
// si los 5 intentos colisionan, CrearCliente retorna ErrCodigoAccesoExhausted
// y Create fue invocado exactamente 5 veces (nunca una 6ta) — valida NFR-02.
func TestCrearCliente_ExhaustsRetries_ReturnsErrCodigoAccesoExhausted(t *testing.T) {
	callCount := 0
	repo := &fakeClienteRepo{
		createFn: func(ctx context.Context, nombre, email, telefono, codigo string) (*models.Cliente, error) {
			callCount++
			return nil, repository.ErrCodigoAccesoTaken
		},
	}
	svc := services.NewClienteService(repo)

	cliente, err := svc.CrearCliente(context.Background(), "Juan", "juan@example.com", "111")

	assert.Nil(t, cliente)
	assert.ErrorIs(t, err, services.ErrCodigoAccesoExhausted)
	assert.Equal(t, 5, callCount, "Create debe haber sido invocado exactamente 5 veces, nunca una 6ta")
}

// TestCrearCliente_EmailTaken_NoRetries valida que ErrEmailTaken en el
// primer intento retorna ErrEmailTaken de inmediato, sin reintentar — valida
// AC-02.
func TestCrearCliente_EmailTaken_NoRetries(t *testing.T) {
	callCount := 0
	repo := &fakeClienteRepo{
		createFn: func(ctx context.Context, nombre, email, telefono, codigo string) (*models.Cliente, error) {
			callCount++
			return nil, repository.ErrEmailTaken
		},
	}
	svc := services.NewClienteService(repo)

	cliente, err := svc.CrearCliente(context.Background(), "Juan", "juan@example.com", "111")

	assert.Nil(t, cliente)
	assert.ErrorIs(t, err, services.ErrEmailTaken)
	assert.Equal(t, 1, callCount, "Create no debe reintentar ante email duplicado")
}

// TestCrearCliente_GenericError_PropagatesWrapped valida F-SPEC-16: un error
// genérico (no sentinel) del repositorio se propaga envuelto, sin traducirse
// a ninguno de los sentinels del paquete.
func TestCrearCliente_GenericError_PropagatesWrapped(t *testing.T) {
	dbErr := errors.New("some db failure")
	repo := &fakeClienteRepo{
		createFn: func(ctx context.Context, nombre, email, telefono, codigo string) (*models.Cliente, error) {
			return nil, dbErr
		},
	}
	svc := services.NewClienteService(repo)

	cliente, err := svc.CrearCliente(context.Background(), "Juan", "juan@example.com", "111")

	assert.Nil(t, cliente)
	require.Error(t, err)
	assert.NotErrorIs(t, err, services.ErrClienteNotFound)
	assert.NotErrorIs(t, err, services.ErrEmailTaken)
	assert.NotErrorIs(t, err, services.ErrCodigoAccesoExhausted)
	assert.NotErrorIs(t, err, services.ErrSocioNotFound)
}

// TestListarClientes_DefaultsPageSize valida que ListarClientes reusa la
// misma normalización de page/size que PagoService — mismo patrón
// tabla-driven que TestGetHistorial_DefaultsPageSize — valida AC-04.
func TestListarClientes_DefaultsPageSize(t *testing.T) {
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
			repo := &fakeClienteRepo{listClientes: []models.Cliente{}}
			svc := services.NewClienteService(repo)

			_, err := svc.ListarClientes(context.Background(), tc.page, tc.size)

			require.NoError(t, err)
			assert.Equal(t, tc.expectedPage, repo.calledListPage, "page enviado al repositorio")
			assert.Equal(t, tc.expectedSize, repo.calledListSize, "size enviado al repositorio")
		})
	}
}

// TestListarClientes_GenericError_PropagatesWrapped valida F-SPEC-16 para
// ListarClientes.
func TestListarClientes_GenericError_PropagatesWrapped(t *testing.T) {
	dbErr := errors.New("some db failure")
	repo := &fakeClienteRepo{listErr: dbErr}
	svc := services.NewClienteService(repo)

	result, err := svc.ListarClientes(context.Background(), nil, nil)

	assert.Nil(t, result)
	require.Error(t, err)
	assert.NotErrorIs(t, err, services.ErrClienteNotFound)
	assert.NotErrorIs(t, err, services.ErrEmailTaken)
}

// TestActualizarCliente_ClienteNotFound_MapsToServiceSentinel valida que
// repository.ErrClienteNotFound se traduce a services.ErrClienteNotFound —
// valida AC-06.
func TestActualizarCliente_ClienteNotFound_MapsToServiceSentinel(t *testing.T) {
	repo := &fakeClienteRepo{
		updateDatosFn: func(ctx context.Context, id uuid.UUID, nombre, email, telefono string) (*models.Cliente, error) {
			return nil, repository.ErrClienteNotFound
		},
	}
	svc := services.NewClienteService(repo)

	cliente, err := svc.ActualizarCliente(context.Background(), uuid.New(), "Juan", "juan@example.com", "111")

	assert.Nil(t, cliente)
	assert.ErrorIs(t, err, services.ErrClienteNotFound)
}

// TestActualizarCliente_EmailTaken_MapsToServiceSentinel valida que
// repository.ErrEmailTaken se traduce a services.ErrEmailTaken.
func TestActualizarCliente_EmailTaken_MapsToServiceSentinel(t *testing.T) {
	repo := &fakeClienteRepo{
		updateDatosFn: func(ctx context.Context, id uuid.UUID, nombre, email, telefono string) (*models.Cliente, error) {
			return nil, repository.ErrEmailTaken
		},
	}
	svc := services.NewClienteService(repo)

	cliente, err := svc.ActualizarCliente(context.Background(), uuid.New(), "Juan", "juan@example.com", "111")

	assert.Nil(t, cliente)
	assert.ErrorIs(t, err, services.ErrEmailTaken)
}

// TestActualizarCliente_GenericError_PropagatesWrapped valida F-SPEC-16 para
// ActualizarCliente.
func TestActualizarCliente_GenericError_PropagatesWrapped(t *testing.T) {
	dbErr := errors.New("some db failure")
	repo := &fakeClienteRepo{
		updateDatosFn: func(ctx context.Context, id uuid.UUID, nombre, email, telefono string) (*models.Cliente, error) {
			return nil, dbErr
		},
	}
	svc := services.NewClienteService(repo)

	cliente, err := svc.ActualizarCliente(context.Background(), uuid.New(), "Juan", "juan@example.com", "111")

	assert.Nil(t, cliente)
	require.Error(t, err)
	assert.NotErrorIs(t, err, services.ErrClienteNotFound)
	assert.NotErrorIs(t, err, services.ErrEmailTaken)
}

// TestCambiarEstado_ClienteNotFound_MapsToServiceSentinel valida que
// repository.ErrClienteNotFound se traduce a services.ErrClienteNotFound.
func TestCambiarEstado_ClienteNotFound_MapsToServiceSentinel(t *testing.T) {
	repo := &fakeClienteRepo{
		updateEstadoFn: func(ctx context.Context, id uuid.UUID, estado string) (*models.Cliente, error) {
			return nil, repository.ErrClienteNotFound
		},
	}
	svc := services.NewClienteService(repo)

	cliente, err := svc.CambiarEstado(context.Background(), uuid.New(), "moroso")

	assert.Nil(t, cliente)
	assert.ErrorIs(t, err, services.ErrClienteNotFound)
}

// TestCambiarEstado_GenericError_PropagatesWrapped valida F-SPEC-16 para
// CambiarEstado.
func TestCambiarEstado_GenericError_PropagatesWrapped(t *testing.T) {
	dbErr := errors.New("some db failure")
	repo := &fakeClienteRepo{
		updateEstadoFn: func(ctx context.Context, id uuid.UUID, estado string) (*models.Cliente, error) {
			return nil, dbErr
		},
	}
	svc := services.NewClienteService(repo)

	cliente, err := svc.CambiarEstado(context.Background(), uuid.New(), "moroso")

	assert.Nil(t, cliente)
	require.Error(t, err)
	assert.NotErrorIs(t, err, services.ErrClienteNotFound)
}

// TestObtenerPerfilSocio_NotFound_MapsToErrSocioNotFound valida que
// repository.ErrClienteNotFound se traduce al sentinel ya existente
// services.ErrSocioNotFound (reusado de pagos.go) — valida AC-10.
func TestObtenerPerfilSocio_NotFound_MapsToErrSocioNotFound(t *testing.T) {
	repo := &fakeClienteRepo{err: repository.ErrClienteNotFound}
	svc := services.NewClienteService(repo)

	cliente, err := svc.ObtenerPerfilSocio(context.Background(), "ZZZ999")

	assert.Nil(t, cliente)
	assert.ErrorIs(t, err, services.ErrSocioNotFound)
}

// TestObtenerPerfilSocio_Success_ReturnsOwnClienteOnly valida AC-09 y AC-11
// (aislamiento): dos fakeClienteRepo distintos, configurados cada uno con su
// propio codigo_acceso/cliente, deben retornar únicamente su propio cliente,
// nunca el del otro.
func TestObtenerPerfilSocio_Success_ReturnsOwnClienteOnly(t *testing.T) {
	clienteA := &models.Cliente{ID: uuid.New(), Nombre: "Juan", Email: "juan@example.com", Telefono: "111", Estado: "activo", CodigoAcceso: "AAA111"}
	clienteB := &models.Cliente{ID: uuid.New(), Nombre: "Pedro", Email: "pedro@example.com", Telefono: "222", Estado: "activo", CodigoAcceso: "BBB222"}

	repoA := &fakeClienteRepo{cliente: clienteA}
	repoB := &fakeClienteRepo{cliente: clienteB}
	svcA := services.NewClienteService(repoA)
	svcB := services.NewClienteService(repoB)

	resultA, errA := svcA.ObtenerPerfilSocio(context.Background(), "AAA111")
	resultB, errB := svcB.ObtenerPerfilSocio(context.Background(), "BBB222")

	require.NoError(t, errA)
	require.NoError(t, errB)
	assert.Equal(t, clienteA, resultA)
	assert.Equal(t, clienteB, resultB)
	assert.NotEqual(t, resultA.Nombre, resultB.Nombre)
}

// TestObtenerPerfilSocio_GenericError_PropagatesWrapped valida F-SPEC-16 para
// ObtenerPerfilSocio.
func TestObtenerPerfilSocio_GenericError_PropagatesWrapped(t *testing.T) {
	dbErr := errors.New("some db failure")
	repo := &fakeClienteRepo{err: dbErr}
	svc := services.NewClienteService(repo)

	cliente, err := svc.ObtenerPerfilSocio(context.Background(), "AAA111")

	assert.Nil(t, cliente)
	require.Error(t, err)
	assert.NotErrorIs(t, err, services.ErrSocioNotFound)
}
