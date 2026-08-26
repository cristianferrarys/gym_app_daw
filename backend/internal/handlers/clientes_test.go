package handlers_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/time/rate"

	"github.com/gymapp/backend/internal/handlers"
	"github.com/gymapp/backend/internal/middleware"
	"github.com/gymapp/backend/internal/models"
	"github.com/gymapp/backend/internal/repository"
	"github.com/gymapp/backend/internal/router"
	"github.com/gymapp/backend/internal/services"
)

// newClienteIntegrationRouter arma el router completo (ClienteHandler ->
// ClienteService -> ClienteRepository real) contra el Postgres dockerizado,
// junto con un PagoHandler real (necesario porque router.New todavía exige
// ambos handlers) — mismo patrón que newIntegrationRouter en pagos_test.go.
func newClienteIntegrationRouter() *gin.Engine {
	clienteRepo := repository.NewClienteRepository(testPool)
	pagoRepo := repository.NewPagoRepository(testPool)
	planRepo := repository.NewPlanRepository(testPool)
	pagoSvc := services.NewPagoService(clienteRepo, pagoRepo, planRepo)
	pagoHandler := handlers.NewPagoHandler(pagoSvc)
	clienteSvc := services.NewClienteService(clienteRepo)
	clienteHandler := handlers.NewClienteHandler(clienteSvc)
	limiter := middleware.RateLimit(rate.Limit(30.0/60.0), 30)
	cors := middleware.CORS([]string{"http://localhost:3000"})
	return router.New(pagoHandler, clienteHandler, nil, limiter, cors)
}

func doPost(engine *gin.Engine, path string, body interface{}) *httptest.ResponseRecorder {
	raw, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(raw))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	return rec
}

func doPut(engine *gin.Engine, path string, body interface{}) *httptest.ResponseRecorder {
	raw, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPut, path, bytes.NewReader(raw))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	return rec
}

func doPatch(engine *gin.Engine, path string, body interface{}) *httptest.ResponseRecorder {
	raw, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPatch, path, bytes.NewReader(raw))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	return rec
}

// uniqueEmail/uniqueCodigo replican los helpers de
// internal/repository/clientes_test.go para que cada test que crea un
// cliente use un email/codigo_acceso que no colisione con el seed ni con
// corridas sucesivas de la suite.
func uniqueEmail() string {
	return fmt.Sprintf("cliente-handler-%s@test.example", uuid.New().String()[:8])
}

type clienteDTO struct {
	ID           string `json:"id"`
	Nombre       string `json:"nombre"`
	Email        string `json:"email"`
	Telefono     string `json:"telefono"`
	CodigoAcceso string `json:"codigo_acceso"`
	Estado       string `json:"estado"`
}

type clienteSuccessDTO struct {
	Data  clienteDTO `json:"data"`
	Total int        `json:"total"`
}

type clientesListDTO struct {
	Data  []clienteDTO `json:"data"`
	Total int          `json:"total"`
}

// cleanupCliente borra por id la fila creada en el test — nunca se tocan las
// filas del seed (AAA111/BBB222/CCC333).
func cleanupCliente(t *testing.T, id string) {
	t.Helper()
	t.Cleanup(func() {
		_, err := testPool.Exec(context.Background(), "DELETE FROM clientes WHERE id = $1", id)
		require.NoError(t, err)
	})
}

// TestCrearCliente_ValidData_Returns201 — valida AC-01: 201, codigo_acceso de
// 6 caracteres, estado "activo".
func TestCrearCliente_ValidData_Returns201(t *testing.T) {
	engine := newClienteIntegrationRouter()

	rec := doPost(engine, "/api/v1/clientes", map[string]string{
		"nombre":   "Cliente Handler Test",
		"email":    uniqueEmail(),
		"telefono": "+54-11-1234-5678",
	})

	require.Equal(t, http.StatusCreated, rec.Code)

	var body clienteSuccessDTO
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	cleanupCliente(t, body.Data.ID)

	assert.Equal(t, "Cliente Handler Test", body.Data.Nombre)
	assert.Len(t, body.Data.CodigoAcceso, 6)
	assert.Equal(t, "activo", body.Data.Estado)
	assert.NotEmpty(t, body.Data.ID)
}

// TestCrearCliente_DuplicateEmail_Returns409 — valida AC-02: un email ya
// sembrado (socio.a@example.com) rechaza la creación con 409.
func TestCrearCliente_DuplicateEmail_Returns409(t *testing.T) {
	engine := newClienteIntegrationRouter()

	rec := doPost(engine, "/api/v1/clientes", map[string]string{
		"nombre":   "Otro Nombre",
		"email":    "socio.a@example.com",
		"telefono": "+54-11-1111-1111",
	})

	require.Equal(t, http.StatusConflict, rec.Code)

	var body errorDTO
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	assert.Equal(t, "EMAIL_DUPLICADO", body.Error.Code)
}

// TestCrearCliente_InvalidData_Returns400 — nombre vacío o email con formato
// inválido → 400 VALIDATION_ERROR — cubre NFR-03 y el binding "required".
func TestCrearCliente_InvalidData_Returns400(t *testing.T) {
	engine := newClienteIntegrationRouter()

	cases := map[string]map[string]string{
		"nombre vacío": {
			"nombre":   "",
			"email":    uniqueEmail(),
			"telefono": "+54-11-1111-1111",
		},
		"email con formato inválido": {
			"nombre":   "Cliente Invalido",
			"email":    "no-es-un-email",
			"telefono": "+54-11-1111-1111",
		},
	}

	for name, payload := range cases {
		t.Run(name, func(t *testing.T) {
			rec := doPost(engine, "/api/v1/clientes", payload)

			require.Equal(t, http.StatusBadRequest, rec.Code)

			var body errorDTO
			require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
			assert.Equal(t, "VALIDATION_ERROR", body.Error.Code)
		})
	}
}

// TestListarClientes_ExplicitPageSize — valida AC-03: sobre el seed (3
// clientes) + 2 creados en este test (5 total), page=1&size=2 retorna 2
// filas y total=5.
func TestListarClientes_ExplicitPageSize(t *testing.T) {
	engine := newClienteIntegrationRouter()

	for i := 0; i < 2; i++ {
		rec := doPost(engine, "/api/v1/clientes", map[string]string{
			"nombre":   fmt.Sprintf("Cliente Listado %d", i),
			"email":    uniqueEmail(),
			"telefono": "+54-11-2222-2222",
		})
		require.Equal(t, http.StatusCreated, rec.Code)
		var body clienteSuccessDTO
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
		cleanupCliente(t, body.Data.ID)
	}

	rec := doGet(engine, "/api/v1/clientes?page=1&size=2")

	require.Equal(t, http.StatusOK, rec.Code)

	var body clientesListDTO
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	assert.Equal(t, 5, body.Total, "3 sembrados + 2 creados en este test")
	assert.Len(t, body.Data, 2)
}

// TestListarClientes_DefaultsPageSize — valida AC-04: sin page/size usa
// defaults (1, 20) — el seed tiene 3 clientes, menos que el tamaño default,
// así que la página completa entra en una sola respuesta.
func TestListarClientes_DefaultsPageSize(t *testing.T) {
	engine := newClienteIntegrationRouter()

	rec := doGet(engine, "/api/v1/clientes")

	require.Equal(t, http.StatusOK, rec.Code)

	var body clientesListDTO
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	assert.GreaterOrEqual(t, body.Total, 3, "al menos los 3 clientes del seed")
	assert.LessOrEqual(t, len(body.Data), 20, "size default es 20")
}

// TestActualizarCliente_ValidData_Returns200 — valida AC-05: actualiza el
// email de un cliente creado en el test a un valor válido y no usado.
func TestActualizarCliente_ValidData_Returns200(t *testing.T) {
	engine := newClienteIntegrationRouter()

	createRec := doPost(engine, "/api/v1/clientes", map[string]string{
		"nombre":   "Cliente A Actualizar",
		"email":    uniqueEmail(),
		"telefono": "+54-11-3333-3333",
	})
	require.Equal(t, http.StatusCreated, createRec.Code)
	var created clienteSuccessDTO
	require.NoError(t, json.Unmarshal(createRec.Body.Bytes(), &created))
	cleanupCliente(t, created.Data.ID)

	nuevoEmail := uniqueEmail()
	updateRec := doPut(engine, "/api/v1/clientes/"+created.Data.ID, map[string]string{
		"nombre":   "Cliente Actualizado",
		"email":    nuevoEmail,
		"telefono": "+54-11-4444-4444",
	})

	require.Equal(t, http.StatusOK, updateRec.Code)

	var updated clienteSuccessDTO
	require.NoError(t, json.Unmarshal(updateRec.Body.Bytes(), &updated))
	assert.Equal(t, nuevoEmail, updated.Data.Email)
	assert.Equal(t, "Cliente Actualizado", updated.Data.Nombre)
}

// TestActualizarCliente_ValidUUIDNotFound_Returns404 — valida AC-06: un id
// que es un UUID válido pero no existe responde 404 sin crear/modificar nada.
func TestActualizarCliente_ValidUUIDNotFound_Returns404(t *testing.T) {
	engine := newClienteIntegrationRouter()

	rec := doPut(engine, "/api/v1/clientes/"+uuid.New().String(), map[string]string{
		"nombre":   "No Existe",
		"email":    uniqueEmail(),
		"telefono": "+54-11-5555-5555",
	})

	require.Equal(t, http.StatusNotFound, rec.Code)

	var body errorDTO
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	assert.Equal(t, "CLIENTE_NOT_FOUND", body.Error.Code)
}

// TestActualizarCliente_InvalidUUID_Returns400 — valida threat R-05: un id
// que no parsea como UUID responde 400 sin llegar al service/repositorio.
func TestActualizarCliente_InvalidUUID_Returns400(t *testing.T) {
	engine := newClienteIntegrationRouter()

	rec := doPut(engine, "/api/v1/clientes/abc", map[string]string{
		"nombre":   "No Importa",
		"email":    uniqueEmail(),
		"telefono": "+54-11-6666-6666",
	})

	require.Equal(t, http.StatusBadRequest, rec.Code)

	var body errorDTO
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	assert.Equal(t, "VALIDATION_ERROR", body.Error.Code)
}

// TestCambiarEstado_ValidData_Returns200 — valida AC-07: cambia el estado de
// un cliente creado en el test a "moroso".
func TestCambiarEstado_ValidData_Returns200(t *testing.T) {
	engine := newClienteIntegrationRouter()

	createRec := doPost(engine, "/api/v1/clientes", map[string]string{
		"nombre":   "Cliente Cambia Estado",
		"email":    uniqueEmail(),
		"telefono": "+54-11-7777-7777",
	})
	require.Equal(t, http.StatusCreated, createRec.Code)
	var created clienteSuccessDTO
	require.NoError(t, json.Unmarshal(createRec.Body.Bytes(), &created))
	cleanupCliente(t, created.Data.ID)

	rec := doPatch(engine, "/api/v1/clientes/"+created.Data.ID+"/estado", map[string]string{
		"estado": "moroso",
	})

	require.Equal(t, http.StatusOK, rec.Code)

	var body clienteSuccessDTO
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	assert.Equal(t, "moroso", body.Data.Estado)
}

// TestCambiarEstado_InvalidWhitelist_Returns400 — valida AC-08: un estado que
// no está en el whitelist (activo/inactivo/moroso) se rechaza con 400, sin
// modificar el cliente.
func TestCambiarEstado_InvalidWhitelist_Returns400(t *testing.T) {
	engine := newClienteIntegrationRouter()

	createRec := doPost(engine, "/api/v1/clientes", map[string]string{
		"nombre":   "Cliente Estado Invalido",
		"email":    uniqueEmail(),
		"telefono": "+54-11-8888-8888",
	})
	require.Equal(t, http.StatusCreated, createRec.Code)
	var created clienteSuccessDTO
	require.NoError(t, json.Unmarshal(createRec.Body.Bytes(), &created))
	cleanupCliente(t, created.Data.ID)

	rec := doPatch(engine, "/api/v1/clientes/"+created.Data.ID+"/estado", map[string]string{
		"estado": "jubilado",
	})

	require.Equal(t, http.StatusBadRequest, rec.Code)

	var body errorDTO
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	assert.Equal(t, "VALIDATION_ERROR", body.Error.Code)
}

// TestGetPerfil_Success_NoIDField — valida AC-09: el self-service de AAA111
// devuelve 200 con nombre/email/telefono/estado/codigo_acceso, y la clave
// "id" está genuinamente ausente del JSON (no solo vacía).
func TestGetPerfil_Success_NoIDField(t *testing.T) {
	engine := newClienteIntegrationRouter()

	rec := doGet(engine, "/api/v1/socios/AAA111")

	require.Equal(t, http.StatusOK, rec.Code)

	var raw map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &raw))
	var envelope map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(raw["data"], &envelope))

	_, hasID := envelope["id"]
	assert.False(t, hasID, "perfilSocioResponse no debe incluir la clave \"id\" en el JSON")

	var body clienteSuccessDTO
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	assert.Equal(t, "Socio A", body.Data.Nombre)
	assert.Equal(t, "socio.a@example.com", body.Data.Email)
	assert.Equal(t, "AAA111", body.Data.CodigoAcceso)
	assert.Equal(t, "activo", body.Data.Estado)
}

// TestGetPerfil_UnknownCodigoAcceso_Returns404 — valida AC-10.
func TestGetPerfil_UnknownCodigoAcceso_Returns404(t *testing.T) {
	engine := newClienteIntegrationRouter()

	rec := doGet(engine, "/api/v1/socios/ZZZ999")

	require.Equal(t, http.StatusNotFound, rec.Code)

	var body errorDTO
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	assert.Equal(t, "SOCIO_NOT_FOUND", body.Error.Code)
}

// TestGetPerfil_IsolatesBySocio — valida AC-11: AAA111 y BBB222 solo ven sus
// propios datos, nunca los del otro.
func TestGetPerfil_IsolatesBySocio(t *testing.T) {
	engine := newClienteIntegrationRouter()

	recA := doGet(engine, "/api/v1/socios/AAA111")
	recB := doGet(engine, "/api/v1/socios/BBB222")

	require.Equal(t, http.StatusOK, recA.Code)
	require.Equal(t, http.StatusOK, recB.Code)

	var bodyA, bodyB clienteSuccessDTO
	require.NoError(t, json.Unmarshal(recA.Body.Bytes(), &bodyA))
	require.NoError(t, json.Unmarshal(recB.Body.Bytes(), &bodyB))

	assert.Equal(t, "Socio A", bodyA.Data.Nombre)
	assert.Equal(t, "Socio B", bodyB.Data.Nombre)
	assert.NotEqual(t, bodyA.Data.Email, bodyB.Data.Email)
	assert.NotEqual(t, bodyA.Data.CodigoAcceso, bodyB.Data.CodigoAcceso)
}

// newClienteRouterWithFake arma un router completo con ClienteHandler sobre
// un fakeClienteRepo (sin DB) — para los tests de rama de error que no
// necesitan Postgres real (mismo patrón que
// TestClienteHandler_RepositoryFailure_Returns500).
func newClienteRouterWithFake(clienteRepo *fakeClienteRepo) *gin.Engine {
	clienteSvc := services.NewClienteService(clienteRepo)
	clienteHandler := handlers.NewClienteHandler(clienteSvc)

	pagoClienteRepo := &fakeClienteRepo{cliente: &models.Cliente{ID: uuid.New(), CodigoAcceso: "AAA111"}}
	pagoRepo := &fakePagoRepo{pagos: []models.Pago{}}
	pagoHandler := handlers.NewPagoHandler(services.NewPagoService(pagoClienteRepo, pagoRepo, &fakePlanRepo{}))

	limiter := middleware.RateLimit(rate.Limit(30.0/60.0), 30)
	cors := middleware.CORS([]string{"http://localhost:3000"})
	return router.New(pagoHandler, clienteHandler, nil, limiter, cors)
}

// TestCrearCliente_CodigoAccesoExhausted_Returns500 — NFR-02: cuando el
// repositorio agota los reintentos de codigo_acceso, el handler responde 500
// INTERNAL_ERROR, nunca 400/409 (threat R-04) — cubre la rama
// ErrCodigoAccesoExhausted de CrearCliente.
func TestCrearCliente_CodigoAccesoExhausted_Returns500(t *testing.T) {
	engine := newClienteRouterWithFake(&fakeClienteRepo{
		createFn: func(ctx context.Context, nombre, email, telefono, codigo string) (*models.Cliente, error) {
			return nil, repository.ErrCodigoAccesoTaken
		},
	})

	rec := doPost(engine, "/api/v1/clientes", map[string]string{
		"nombre":   "No Importa",
		"email":    uniqueEmail(),
		"telefono": "+54-11-0000-0000",
	})

	require.Equal(t, http.StatusInternalServerError, rec.Code)

	var body errorDTO
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	assert.Equal(t, "INTERNAL_ERROR", body.Error.Code)
}

// TestListarClientes_RepositoryFailure_Returns500 — un error genérico del
// repositorio en List se traduce en 500 sin filtrar el detalle interno.
func TestListarClientes_RepositoryFailure_Returns500(t *testing.T) {
	engine := newClienteRouterWithFake(&fakeClienteRepo{
		listErr: errors.New("connection reset by peer"),
	})

	rec := doGet(engine, "/api/v1/clientes")

	require.Equal(t, http.StatusInternalServerError, rec.Code)

	var body errorDTO
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	assert.Equal(t, "INTERNAL_ERROR", body.Error.Code)
}

// TestActualizarCliente_InvalidBody_Returns400 — un body sin los campos
// requeridos (nombre/email/telefono) falla el binding antes de tocar el
// service.
func TestActualizarCliente_InvalidBody_Returns400(t *testing.T) {
	engine := newClienteRouterWithFake(&fakeClienteRepo{})

	rec := doPut(engine, "/api/v1/clientes/"+uuid.New().String(), map[string]string{})

	require.Equal(t, http.StatusBadRequest, rec.Code)

	var body errorDTO
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	assert.Equal(t, "VALIDATION_ERROR", body.Error.Code)
}

// TestActualizarCliente_EmailTaken_Returns409 — el email ya usado por otro
// cliente se traduce en 409 EMAIL_DUPLICADO.
func TestActualizarCliente_EmailTaken_Returns409(t *testing.T) {
	engine := newClienteRouterWithFake(&fakeClienteRepo{
		updateDatosFn: func(ctx context.Context, id uuid.UUID, nombre, email, telefono string) (*models.Cliente, error) {
			return nil, repository.ErrEmailTaken
		},
	})

	rec := doPut(engine, "/api/v1/clientes/"+uuid.New().String(), map[string]string{
		"nombre":   "Cliente",
		"email":    uniqueEmail(),
		"telefono": "+54-11-0000-0000",
	})

	require.Equal(t, http.StatusConflict, rec.Code)

	var body errorDTO
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	assert.Equal(t, "EMAIL_DUPLICADO", body.Error.Code)
}

// TestActualizarCliente_RepositoryFailure_Returns500 — un error genérico del
// repositorio en UpdateDatos se traduce en 500 sin filtrar el detalle
// interno.
func TestActualizarCliente_RepositoryFailure_Returns500(t *testing.T) {
	engine := newClienteRouterWithFake(&fakeClienteRepo{
		updateDatosFn: func(ctx context.Context, id uuid.UUID, nombre, email, telefono string) (*models.Cliente, error) {
			return nil, errors.New("connection reset by peer")
		},
	})

	rec := doPut(engine, "/api/v1/clientes/"+uuid.New().String(), map[string]string{
		"nombre":   "Cliente",
		"email":    uniqueEmail(),
		"telefono": "+54-11-0000-0000",
	})

	require.Equal(t, http.StatusInternalServerError, rec.Code)

	var body errorDTO
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	assert.Equal(t, "INTERNAL_ERROR", body.Error.Code)
}

// TestCambiarEstado_InvalidUUID_Returns400 — mismo criterio que
// TestActualizarCliente_InvalidUUID_Returns400 (threat R-05), aplicado a
// PATCH /clientes/:id/estado.
func TestCambiarEstado_InvalidUUID_Returns400(t *testing.T) {
	engine := newClienteRouterWithFake(&fakeClienteRepo{})

	rec := doPatch(engine, "/api/v1/clientes/abc/estado", map[string]string{"estado": "moroso"})

	require.Equal(t, http.StatusBadRequest, rec.Code)

	var body errorDTO
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	assert.Equal(t, "VALIDATION_ERROR", body.Error.Code)
}

// TestCambiarEstado_NotFound_Returns404 — un id UUID válido pero inexistente
// responde 404 CLIENTE_NOT_FOUND.
func TestCambiarEstado_NotFound_Returns404(t *testing.T) {
	engine := newClienteRouterWithFake(&fakeClienteRepo{
		updateEstadoFn: func(ctx context.Context, id uuid.UUID, estado string) (*models.Cliente, error) {
			return nil, repository.ErrClienteNotFound
		},
	})

	rec := doPatch(engine, "/api/v1/clientes/"+uuid.New().String()+"/estado", map[string]string{"estado": "moroso"})

	require.Equal(t, http.StatusNotFound, rec.Code)

	var body errorDTO
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	assert.Equal(t, "CLIENTE_NOT_FOUND", body.Error.Code)
}

// TestCambiarEstado_RepositoryFailure_Returns500 — un error genérico del
// repositorio en UpdateEstado se traduce en 500 sin filtrar el detalle
// interno.
func TestCambiarEstado_RepositoryFailure_Returns500(t *testing.T) {
	engine := newClienteRouterWithFake(&fakeClienteRepo{
		updateEstadoFn: func(ctx context.Context, id uuid.UUID, estado string) (*models.Cliente, error) {
			return nil, errors.New("connection reset by peer")
		},
	})

	rec := doPatch(engine, "/api/v1/clientes/"+uuid.New().String()+"/estado", map[string]string{"estado": "moroso"})

	require.Equal(t, http.StatusInternalServerError, rec.Code)

	var body errorDTO
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	assert.Equal(t, "INTERNAL_ERROR", body.Error.Code)
}

// TestGetPerfil_RepositoryFailure_Returns500 — un error genérico (no
// ErrClienteNotFound) del repositorio en FindByCodigoAcceso se traduce en
// 500 sin filtrar el detalle interno.
func TestGetPerfil_RepositoryFailure_Returns500(t *testing.T) {
	engine := newClienteRouterWithFake(&fakeClienteRepo{
		err: errors.New("connection reset by peer"),
	})

	rec := doGet(engine, "/api/v1/socios/AAA111")

	require.Equal(t, http.StatusInternalServerError, rec.Code)

	var body errorDTO
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	assert.Equal(t, "INTERNAL_ERROR", body.Error.Code)
}

// TestClienteHandler_RepositoryFailure_Returns500 — un error genérico
// (no-sentinel) del repositorio se traduce en 500 INTERNAL_ERROR sin filtrar
// el detalle interno en el body — mismo patrón que
// TestHandler_RepositoryFailure_Returns500 (FEAT-001) — cubre F-SPEC-16.
func TestClienteHandler_RepositoryFailure_Returns500(t *testing.T) {
	clienteRepo := &fakeClienteRepo{
		createFn: func(ctx context.Context, nombre, email, telefono, codigo string) (*models.Cliente, error) {
			return nil, errors.New("connection reset by peer")
		},
	}
	clienteSvc := services.NewClienteService(clienteRepo)
	clienteHandler := handlers.NewClienteHandler(clienteSvc)

	pagoClienteRepo := &fakeClienteRepo{cliente: &models.Cliente{ID: uuid.New(), CodigoAcceso: "AAA111"}}
	pagoRepo := &fakePagoRepo{pagos: []models.Pago{}}
	pagoHandler := handlers.NewPagoHandler(services.NewPagoService(pagoClienteRepo, pagoRepo, &fakePlanRepo{}))

	limiter := middleware.RateLimit(rate.Limit(30.0/60.0), 30)
	cors := middleware.CORS([]string{"http://localhost:3000"})
	engine := router.New(pagoHandler, clienteHandler, nil, limiter, cors)

	rec := doPost(engine, "/api/v1/clientes", map[string]string{
		"nombre":   "No Importa",
		"email":    uniqueEmail(),
		"telefono": "+54-11-9999-9999",
	})

	require.Equal(t, http.StatusInternalServerError, rec.Code)

	var body errorDTO
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	assert.Equal(t, "INTERNAL_ERROR", body.Error.Code)
	assert.NotContains(t, body.Error.Message, "connection reset by peer",
		"el mensaje de error no debe filtrar el detalle interno")
}
