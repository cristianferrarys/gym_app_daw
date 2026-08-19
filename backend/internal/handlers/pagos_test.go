package handlers_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/time/rate"

	"github.com/gymapp/backend/internal/config"
	"github.com/gymapp/backend/internal/database"
	"github.com/gymapp/backend/internal/handlers"
	"github.com/gymapp/backend/internal/middleware"
	"github.com/gymapp/backend/internal/models"
	"github.com/gymapp/backend/internal/repository"
	"github.com/gymapp/backend/internal/router"
	"github.com/gymapp/backend/internal/services"
)

// testPool es el pool compartido por los tests de integración de este
// paquete, inicializado una sola vez en TestMain contra el Postgres
// dockerizado (docker compose up -d db, Bloque 1) con su seed idempotente.
// Los tests de integración son de solo lectura sobre esos datos (Regla #0 de
// testing.instructions.md). Los tests unitarios (mock de repos) no lo usan.
var testPool *pgxpool.Pool

func TestMain(m *testing.M) {
	gin.SetMode(gin.TestMode)
	loadDotEnvIfMissing()

	cfg, err := config.Load()
	if err != nil {
		panic("handler tests require Postgres env vars (ver .env.example): " + err.Error())
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	pool, err := database.NewPool(ctx, cfg.DSN())
	cancel()
	if err != nil {
		panic("handler tests require a running Postgres (docker compose up -d db): " + err.Error())
	}
	testPool = pool

	code := m.Run()
	testPool.Close()
	os.Exit(code)
}

// loadDotEnvIfMissing replica lo que hace docker compose para el servicio db
// — ver internal/repository/clientes_test.go para la misma lógica.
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

// newIntegrationRouter arma el router completo (handler -> service ->
// repositorios reales) contra el Postgres dockerizado, con un rate limiter
// de producción (30 req/min, burst 30) que no debería activarse con el
// puñado de requests que hace cada test de integración.
func newIntegrationRouter() *gin.Engine {
	clienteRepo := repository.NewClienteRepository(testPool)
	pagoRepo := repository.NewPagoRepository(testPool)
	svc := services.NewPagoService(clienteRepo, pagoRepo)
	h := handlers.NewPagoHandler(svc)
	clienteHandler := handlers.NewClienteHandler(services.NewClienteService(clienteRepo))
	limiter := middleware.RateLimit(rate.Limit(30.0/60.0), 30)
	cors := middleware.CORS([]string{"http://localhost:3000"})
	return router.New(h, clienteHandler, nil, limiter, cors)
}

// newRouterWithCORS arma un router con repos falsos (sin DB) y la allowlist
// de CORS indicada — usado por los tests de CORS de este archivo, que no
// necesitan datos reales sembrados, solo un handler que responda 200 para
// AAA111.
func newRouterWithCORS(allowedOrigins []string) *gin.Engine {
	clienteRepo := &fakeClienteRepo{cliente: &models.Cliente{ID: uuid.New(), CodigoAcceso: "AAA111"}}
	pagoRepo := &fakePagoRepo{pagos: []models.Pago{}}
	svc := services.NewPagoService(clienteRepo, pagoRepo)
	h := handlers.NewPagoHandler(svc)
	clienteHandler := handlers.NewClienteHandler(services.NewClienteService(&fakeClienteRepo{}))
	limiter := middleware.RateLimit(rate.Limit(30.0/60.0), 30)
	cors := middleware.CORS(allowedOrigins)
	return router.New(h, clienteHandler, nil, limiter, cors)
}

func doGet(engine *gin.Engine, path string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, path, nil)
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	return rec
}

type pagoDTO struct {
	ID               string  `json:"id"`
	Monto            float64 `json:"monto"`
	FechaPago        string  `json:"fecha_pago"`
	MetodoPago       string  `json:"metodo_pago"`
	FechaVencimiento string  `json:"fecha_vencimiento"`
	PlanID           int     `json:"plan_id"`
}

type successDTO struct {
	Data  []pagoDTO `json:"data"`
	Total int       `json:"total"`
}

type errorDTO struct {
	Error struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

// TestHandler_ValidSocioWithPagos — 200, campos correctos, total correcto —
// valida AC-01.
func TestHandler_ValidSocioWithPagos(t *testing.T) {
	engine := newIntegrationRouter()

	rec := doGet(engine, "/api/v1/socios/AAA111/pagos")

	require.Equal(t, http.StatusOK, rec.Code)

	var body successDTO
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	assert.Equal(t, 2, body.Total, "socio A tiene exactamente 2 pagos sembrados")
	require.Len(t, body.Data, 2)
	for _, p := range body.Data {
		assert.NotEmpty(t, p.ID)
		assert.Greater(t, p.Monto, 0.0)
		assert.NotEmpty(t, p.FechaPago)
		assert.NotEmpty(t, p.MetodoPago)
		assert.NotEmpty(t, p.FechaVencimiento)
		assert.NotZero(t, p.PlanID)
	}
}

// TestHandler_IsolatesBySocio — end-to-end contra la DB sembrada: la
// respuesta del socio A nunca contiene pagos del socio B — valida AC-02.
func TestHandler_IsolatesBySocio(t *testing.T) {
	engine := newIntegrationRouter()

	recA := doGet(engine, "/api/v1/socios/AAA111/pagos")
	recB := doGet(engine, "/api/v1/socios/BBB222/pagos")

	require.Equal(t, http.StatusOK, recA.Code)
	require.Equal(t, http.StatusOK, recB.Code)

	var bodyA, bodyB successDTO
	require.NoError(t, json.Unmarshal(recA.Body.Bytes(), &bodyA))
	require.NoError(t, json.Unmarshal(recB.Body.Bytes(), &bodyB))

	idsA := make(map[string]bool, len(bodyA.Data))
	for _, p := range bodyA.Data {
		idsA[p.ID] = true
	}
	for _, p := range bodyB.Data {
		assert.False(t, idsA[p.ID], "pago %s de socio B apareció en la respuesta de socio A — fuga de aislamiento", p.ID)
	}

	idsB := make(map[string]bool, len(bodyB.Data))
	for _, p := range bodyB.Data {
		idsB[p.ID] = true
	}
	for _, p := range bodyA.Data {
		assert.False(t, idsB[p.ID], "pago %s de socio A apareció en la respuesta de socio B — fuga de aislamiento", p.ID)
	}
}

// TestHandler_UnknownCodigoAcceso — 404 SOCIO_NOT_FOUND — valida AC-03.
func TestHandler_UnknownCodigoAcceso(t *testing.T) {
	engine := newIntegrationRouter()

	rec := doGet(engine, "/api/v1/socios/ZZZ999/pagos")

	require.Equal(t, http.StatusNotFound, rec.Code)

	var body errorDTO
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	assert.Equal(t, "SOCIO_NOT_FOUND", body.Error.Code)
	assert.NotEmpty(t, body.Error.Message)
}

// TestHandler_EmptyHistory — socio CCC333 (seed) -> 200, data: [], total: 0
// — valida AC-04.
func TestHandler_EmptyHistory(t *testing.T) {
	engine := newIntegrationRouter()

	rec := doGet(engine, "/api/v1/socios/CCC333/pagos")

	require.Equal(t, http.StatusOK, rec.Code)

	var body successDTO
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	assert.Equal(t, 0, body.Total)
	assert.Len(t, body.Data, 0)
}

// TestHandler_OrderAndPagination — socio BBB222 (seed, 5 pagos, fechas
// distintas) con page=2&size=2 -> los 2 registros correctos en orden
// descendente — valida AC-06.
func TestHandler_OrderAndPagination(t *testing.T) {
	engine := newIntegrationRouter()

	full := doGet(engine, "/api/v1/socios/BBB222/pagos?page=1&size=10")
	require.Equal(t, http.StatusOK, full.Code)
	var fullBody successDTO
	require.NoError(t, json.Unmarshal(full.Body.Bytes(), &fullBody))
	require.Equal(t, 5, fullBody.Total)
	require.Len(t, fullBody.Data, 5)

	page2 := doGet(engine, "/api/v1/socios/BBB222/pagos?page=2&size=2")
	require.Equal(t, http.StatusOK, page2.Code)
	var page2Body successDTO
	require.NoError(t, json.Unmarshal(page2.Body.Bytes(), &page2Body))
	assert.Equal(t, 5, page2Body.Total, "el total no cambia con la paginación")
	require.Len(t, page2Body.Data, 2)

	// page=2, size=2 sobre 5 pagos ordenados desc -> posiciones 3ra y 4ta
	// (índices 0-based 2 y 3 de la lista completa), no la 1ra/2da.
	assert.Equal(t, fullBody.Data[2].ID, page2Body.Data[0].ID)
	assert.Equal(t, fullBody.Data[3].ID, page2Body.Data[1].ID)
	assert.NotEqual(t, fullBody.Data[0].ID, page2Body.Data[0].ID)

	assert.GreaterOrEqual(t, page2Body.Data[0].FechaPago, page2Body.Data[1].FechaPago,
		"dentro de la página, los pagos siguen ordenados descendentemente")
}

// fakeClienteRepo/fakePagoRepo son dobles de prueba locales a este paquete
// (mismo criterio que internal/services/pagos_test.go: la interfaz es chica,
// no justifica una librería de mocking). Los 4 stubs agregados en este
// bloque (Create/List/UpdateDatos/UpdateEstado) no tienen tests propios
// todavía en este paquete — ClienteHandler llega en el Bloque 3 — solo
// existen para que handlers_test siga compilando (Go exige satisfacción
// completa de la interfaz). Ver el mismo comentario en
// internal/services/pagos_test.go para el porqué de createFn como
// func-opcional.
type fakeClienteRepo struct {
	cliente *models.Cliente
	err     error

	createFn       func(ctx context.Context, nombre, email, telefono, codigo string) (*models.Cliente, error)
	listClientes   []models.Cliente
	listTotal      int
	listErr        error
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

type fakePagoRepo struct {
	pagos []models.Pago
	total int
	err   error
}

func (f *fakePagoRepo) ListByClienteID(ctx context.Context, clienteID uuid.UUID, page, size int) ([]models.Pago, int, error) {
	return f.pagos, f.total, f.err
}

// TestHandler_RepositoryFailure_Returns500 — un error mockeado del
// repositorio se traduce en 500 INTERNAL_ERROR — valida el error handling
// documentado (F-SPEC-16). Unitario: repos mockeados, sin DB.
func TestHandler_RepositoryFailure_Returns500(t *testing.T) {
	clienteRepo := &fakeClienteRepo{cliente: &models.Cliente{ID: uuid.New(), CodigoAcceso: "AAA111"}}
	pagoRepo := &fakePagoRepo{err: errors.New("connection reset by peer")}
	svc := services.NewPagoService(clienteRepo, pagoRepo)
	h := handlers.NewPagoHandler(svc)
	clienteHandler := handlers.NewClienteHandler(services.NewClienteService(&fakeClienteRepo{}))
	limiter := middleware.RateLimit(rate.Limit(30.0/60.0), 30)
	cors := middleware.CORS([]string{"http://localhost:3000"})
	engine := router.New(h, clienteHandler, nil, limiter, cors)

	rec := doGet(engine, "/api/v1/socios/AAA111/pagos")

	require.Equal(t, http.StatusInternalServerError, rec.Code)

	var body errorDTO
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	assert.Equal(t, "INTERNAL_ERROR", body.Error.Code)
	assert.NotContains(t, body.Error.Message, "connection reset by peer",
		"el mensaje de error no debe filtrar el detalle interno")
}

// TestRateLimit_BlocksAfterThreshold — el request N+1 dentro de la ventana
// desde la misma IP -> 429 RATE_LIMITED — valida el error handling
// documentado (F-SPEC-16). Usa un umbral bajo (burst=3, sin refill dentro de
// la ventana del test) para no tener que emitir 31 requests reales: el
// mecanismo (token bucket) es el mismo que en producción, solo cambia la
// configuración.
func TestRateLimit_BlocksAfterThreshold(t *testing.T) {
	clienteRepo := &fakeClienteRepo{cliente: &models.Cliente{ID: uuid.New(), CodigoAcceso: "AAA111"}}
	pagoRepo := &fakePagoRepo{pagos: []models.Pago{}}
	svc := services.NewPagoService(clienteRepo, pagoRepo)
	h := handlers.NewPagoHandler(svc)
	clienteHandler := handlers.NewClienteHandler(services.NewClienteService(&fakeClienteRepo{}))
	limiter := middleware.RateLimit(rate.Every(time.Minute), 3)
	cors := middleware.CORS([]string{"http://localhost:3000"})
	engine := router.New(h, clienteHandler, nil, limiter, cors)

	for i := 0; i < 3; i++ {
		rec := doGet(engine, "/api/v1/socios/AAA111/pagos")
		require.Equal(t, http.StatusOK, rec.Code, "request %d dentro del umbral debería pasar", i+1)
	}

	blocked := doGet(engine, "/api/v1/socios/AAA111/pagos")

	require.Equal(t, http.StatusTooManyRequests, blocked.Code)

	var body errorDTO
	require.NoError(t, json.Unmarshal(blocked.Body.Bytes(), &body))
	assert.Equal(t, "RATE_LIMITED", body.Error.Code)
}

// TestCORS_AllowsConfiguredOrigin — un Origin presente en la allowlist recibe
// Access-Control-Allow-Origin con ese mismo valor — valida FR-07/AC-07 (spec
// Block 1).
func TestCORS_AllowsConfiguredOrigin(t *testing.T) {
	engine := newRouterWithCORS([]string{"http://localhost:3000"})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/socios/AAA111/pagos", nil)
	req.Header.Set("Origin", "http://localhost:3000")
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)

	require.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, "http://localhost:3000", rec.Header().Get("Access-Control-Allow-Origin"))
}

// TestCORS_RejectsUnlistedOrigin — un Origin ausente de la allowlist no
// recibe ningún header Access-Control-Allow-Origin — valida AC-07 y la
// mitigación R1 del threat model FEAT-003.
func TestCORS_RejectsUnlistedOrigin(t *testing.T) {
	engine := newRouterWithCORS([]string{"http://localhost:3000"})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/socios/AAA111/pagos", nil)
	req.Header.Set("Origin", "http://evil.example")
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)

	assert.Empty(t, rec.Header().Get("Access-Control-Allow-Origin"),
		"un Origin no permitido nunca debe recibir el header Access-Control-Allow-Origin")
}

// TestCORS_PreflightOptionsReturns204 — una request OPTIONS con Origin
// permitido responde 204 sin llegar al handler de pagos.
func TestCORS_PreflightOptionsReturns204(t *testing.T) {
	engine := newRouterWithCORS([]string{"http://localhost:3000"})

	req := httptest.NewRequest(http.MethodOptions, "/api/v1/socios/AAA111/pagos", nil)
	req.Header.Set("Origin", "http://localhost:3000")
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusNoContent, rec.Code)
	assert.Equal(t, "http://localhost:3000", rec.Header().Get("Access-Control-Allow-Origin"))
	assert.Empty(t, rec.Body.Bytes(), "un preflight 204 no debe traer body")
}

// TestCORS_NeverSetsAllowOriginWildcard — assertion explícita de que ningún
// header de respuesta es Access-Control-Allow-Origin: *, ni con la allowlist
// default ni con una allowlist custom — valida la prohibición de AGENTS.md
// (RNF-04) y R1 del threat model FEAT-003.
func TestCORS_NeverSetsAllowOriginWildcard(t *testing.T) {
	engineDefault := newRouterWithCORS([]string{"http://localhost:3000"})
	reqDefault := httptest.NewRequest(http.MethodGet, "/api/v1/socios/AAA111/pagos", nil)
	reqDefault.Header.Set("Origin", "http://localhost:3000")
	recDefault := httptest.NewRecorder()
	engineDefault.ServeHTTP(recDefault, reqDefault)

	assert.NotEqual(t, "*", recDefault.Header().Get("Access-Control-Allow-Origin"))
	assert.Empty(t, recDefault.Header().Get("Access-Control-Allow-Credentials"),
		"nunca debe setearse Access-Control-Allow-Credentials")

	engineCustom := newRouterWithCORS([]string{"http://a.example", "http://b.example"})
	reqCustom := httptest.NewRequest(http.MethodGet, "/api/v1/socios/AAA111/pagos", nil)
	reqCustom.Header.Set("Origin", "http://a.example")
	recCustom := httptest.NewRecorder()
	engineCustom.ServeHTTP(recCustom, reqCustom)

	assert.NotEqual(t, "*", recCustom.Header().Get("Access-Control-Allow-Origin"))
	assert.Empty(t, recCustom.Header().Get("Access-Control-Allow-Credentials"))
}
