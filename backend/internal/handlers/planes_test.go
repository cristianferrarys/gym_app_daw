package handlers_test

import (
	"context"
	"encoding/json"
	"errors"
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

// fakePlanRepo es un doble de prueba local a este paquete para
// repository.PlanRepository — independiente del fakePlanRepo de
// internal/services/planes_test.go (paquetes distintos, cada uno con su
// propio doble, mismo criterio que fakeClienteRepo/fakePagoRepo ya
// existentes en este paquete).
type fakePlanRepo struct {
	createFn func(ctx context.Context, nombre string, precio float64, duracionDias int) (*models.Plan, error)

	findByIDFn func(ctx context.Context, id int) (*models.Plan, error)

	listPlanes []models.Plan
	listTotal  int
	listErr    error

	updateFn func(ctx context.Context, id int, nombre string, precio float64, duracionDias int) (*models.Plan, error)
	deleteFn func(ctx context.Context, id int) error
}

func (f *fakePlanRepo) Create(ctx context.Context, nombre string, precio float64, duracionDias int) (*models.Plan, error) {
	if f.createFn != nil {
		return f.createFn(ctx, nombre, precio, duracionDias)
	}
	return nil, nil
}

// FindByID satisface repository.PlanRepository (agregado en FEAT-010, Block
// 1) — no tiene tests propios en este paquete (los cubre
// internal/repository/planes_test.go), solo existe para que fakePlanRepo
// siga compilando.
func (f *fakePlanRepo) FindByID(ctx context.Context, id int) (*models.Plan, error) {
	if f.findByIDFn != nil {
		return f.findByIDFn(ctx, id)
	}
	return nil, nil
}

func (f *fakePlanRepo) List(ctx context.Context) ([]models.Plan, int, error) {
	return f.listPlanes, f.listTotal, f.listErr
}

func (f *fakePlanRepo) Update(ctx context.Context, id int, nombre string, precio float64, duracionDias int) (*models.Plan, error) {
	if f.updateFn != nil {
		return f.updateFn(ctx, id, nombre, precio, duracionDias)
	}
	return nil, nil
}

func (f *fakePlanRepo) Delete(ctx context.Context, id int) error {
	if f.deleteFn != nil {
		return f.deleteFn(ctx, id)
	}
	return nil
}

// newPlanRouterWithFake arma un router completo (PlanHandler -> PlanService
// -> fakePlanRepo) junto con un ClienteHandler/PagoHandler mínimos (sobre
// dobles ya existentes en este paquete) — router.New sigue exigiendo los 3
// handlers. Ninguno de los tests de este archivo ejercita rutas de
// clientes/pagos.
func newPlanRouterWithFake(planRepo *fakePlanRepo) *gin.Engine {
	planSvc := services.NewPlanService(planRepo)
	planHandler := handlers.NewPlanHandler(planSvc)

	clienteRepo := &fakeClienteRepo{cliente: &models.Cliente{ID: uuid.New(), CodigoAcceso: "AAA111"}}
	clienteHandler := handlers.NewClienteHandler(services.NewClienteService(clienteRepo))
	pagoRepo := &fakePagoRepo{pagos: []models.Pago{}}
	pagoHandler := handlers.NewPagoHandler(services.NewPagoService(clienteRepo, pagoRepo, planRepo))

	limiter := middleware.RateLimit(rate.Limit(30.0/60.0), 30)
	cors := middleware.CORS([]string{"http://localhost:3000"})
	return router.New(pagoHandler, clienteHandler, planHandler, limiter, cors)
}

func doDelete(engine *gin.Engine, path string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodDelete, path, nil)
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	return rec
}

type planDTO struct {
	ID           int     `json:"id"`
	Nombre       string  `json:"nombre"`
	Precio       float64 `json:"precio"`
	DuracionDias int     `json:"duracion_dias"`
}

type planSuccessDTO struct {
	Data  planDTO `json:"data"`
	Total int     `json:"total"`
}

type planesListDTO struct {
	Data  []planDTO `json:"data"`
	Total int       `json:"total"`
}

// TestPlanHandler_CrearPlan_Success — 201, valida AC-01.
func TestPlanHandler_CrearPlan_Success(t *testing.T) {
	repo := &fakePlanRepo{
		createFn: func(ctx context.Context, nombre string, precio float64, duracionDias int) (*models.Plan, error) {
			assert.Equal(t, "Mensual", nombre)
			assert.Equal(t, 5000.0, precio)
			assert.Equal(t, 30, duracionDias)
			return &models.Plan{ID: 1, Nombre: nombre, Precio: precio, DuracionDias: duracionDias}, nil
		},
	}
	engine := newPlanRouterWithFake(repo)

	rec := doPost(engine, "/api/v1/planes", map[string]interface{}{
		"nombre":        "Mensual",
		"precio":        5000,
		"duracion_dias": 30,
	})

	require.Equal(t, http.StatusCreated, rec.Code)

	var body planSuccessDTO
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	assert.Equal(t, 1, body.Data.ID)
	assert.Equal(t, "Mensual", body.Data.Nombre)
	assert.Equal(t, 5000.0, body.Data.Precio)
	assert.Equal(t, 30, body.Data.DuracionDias)
}

// TestPlanHandler_CrearPlan_PrecioInvalido — 400, valida AC-02: precio <= 0
// falla el binding (gt=0) antes de llegar al service.
func TestPlanHandler_CrearPlan_PrecioInvalido(t *testing.T) {
	engine := newPlanRouterWithFake(&fakePlanRepo{})

	rec := doPost(engine, "/api/v1/planes", map[string]interface{}{
		"nombre":        "Mensual",
		"precio":        -100,
		"duracion_dias": 30,
	})

	require.Equal(t, http.StatusBadRequest, rec.Code)

	var body errorDTO
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	assert.Equal(t, "VALIDATION_ERROR", body.Error.Code)
}

// TestPlanHandler_CrearPlan_DuracionInvalida — 400, valida AC-03:
// duracion_dias <= 0 falla el binding (gt=0) antes de llegar al service.
func TestPlanHandler_CrearPlan_DuracionInvalida(t *testing.T) {
	engine := newPlanRouterWithFake(&fakePlanRepo{})

	rec := doPost(engine, "/api/v1/planes", map[string]interface{}{
		"nombre":        "Mensual",
		"precio":        5000,
		"duracion_dias": -5,
	})

	require.Equal(t, http.StatusBadRequest, rec.Code)

	var body errorDTO
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	assert.Equal(t, "VALIDATION_ERROR", body.Error.Code)
}

// TestPlanHandler_ListarPlanes_ConPlanes — 200, valida AC-04.
func TestPlanHandler_ListarPlanes_ConPlanes(t *testing.T) {
	planes := []models.Plan{
		{ID: 1, Nombre: "Anual", Precio: 50000, DuracionDias: 365},
		{ID: 2, Nombre: "Mensual", Precio: 5000, DuracionDias: 30},
	}
	engine := newPlanRouterWithFake(&fakePlanRepo{listPlanes: planes, listTotal: 2})

	rec := doGet(engine, "/api/v1/planes")

	require.Equal(t, http.StatusOK, rec.Code)

	var body planesListDTO
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	assert.Equal(t, 2, body.Total)
	require.Len(t, body.Data, 2)
	assert.Equal(t, "Anual", body.Data[0].Nombre)
}

// TestPlanHandler_ListarPlanes_Vacio — 200 con lista vacía, valida AC-05.
func TestPlanHandler_ListarPlanes_Vacio(t *testing.T) {
	engine := newPlanRouterWithFake(&fakePlanRepo{listPlanes: []models.Plan{}, listTotal: 0})

	rec := doGet(engine, "/api/v1/planes")

	require.Equal(t, http.StatusOK, rec.Code)

	var body planesListDTO
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	assert.Equal(t, 0, body.Total)
	assert.Len(t, body.Data, 0)
}

// TestPlanHandler_ActualizarPlan_Success — 200, valida AC-06.
func TestPlanHandler_ActualizarPlan_Success(t *testing.T) {
	repo := &fakePlanRepo{
		updateFn: func(ctx context.Context, id int, nombre string, precio float64, duracionDias int) (*models.Plan, error) {
			assert.Equal(t, 1, id)
			return &models.Plan{ID: id, Nombre: nombre, Precio: precio, DuracionDias: duracionDias}, nil
		},
	}
	engine := newPlanRouterWithFake(repo)

	rec := doPut(engine, "/api/v1/planes/1", map[string]interface{}{
		"nombre":        "Mensual Plus",
		"precio":        6000,
		"duracion_dias": 30,
	})

	require.Equal(t, http.StatusOK, rec.Code)

	var body planSuccessDTO
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	assert.Equal(t, "Mensual Plus", body.Data.Nombre)
	assert.Equal(t, 6000.0, body.Data.Precio)
}

// TestPlanHandler_ActualizarPlan_NotFound — 404, valida AC-07.
func TestPlanHandler_ActualizarPlan_NotFound(t *testing.T) {
	repo := &fakePlanRepo{
		updateFn: func(ctx context.Context, id int, nombre string, precio float64, duracionDias int) (*models.Plan, error) {
			return nil, repository.ErrPlanNotFound
		},
	}
	engine := newPlanRouterWithFake(repo)

	rec := doPut(engine, "/api/v1/planes/999", map[string]interface{}{
		"nombre":        "No Existe",
		"precio":        5000,
		"duracion_dias": 30,
	})

	require.Equal(t, http.StatusNotFound, rec.Code)

	var body errorDTO
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	assert.Equal(t, "PLAN_NOT_FOUND", body.Error.Code)
}

// TestPlanHandler_ActualizarPlan_IDInvalido — 400, id no numérico, threat
// R-04 (mismo criterio que uuid.Parse en clientes).
func TestPlanHandler_ActualizarPlan_IDInvalido(t *testing.T) {
	engine := newPlanRouterWithFake(&fakePlanRepo{})

	rec := doPut(engine, "/api/v1/planes/abc", map[string]interface{}{
		"nombre":        "No Importa",
		"precio":        5000,
		"duracion_dias": 30,
	})

	require.Equal(t, http.StatusBadRequest, rec.Code)

	var body errorDTO
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	assert.Equal(t, "VALIDATION_ERROR", body.Error.Code)
}

// TestPlanHandler_EliminarPlan_Success — 200, valida AC-08.
func TestPlanHandler_EliminarPlan_Success(t *testing.T) {
	callCount := 0
	repo := &fakePlanRepo{
		deleteFn: func(ctx context.Context, id int) error {
			callCount++
			assert.Equal(t, 1, id)
			return nil
		},
	}
	engine := newPlanRouterWithFake(repo)

	rec := doDelete(engine, "/api/v1/planes/1")

	require.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, 1, callCount)
}

// TestPlanHandler_EliminarPlan_NotFound — 404, valida AC-09.
func TestPlanHandler_EliminarPlan_NotFound(t *testing.T) {
	repo := &fakePlanRepo{
		deleteFn: func(ctx context.Context, id int) error {
			return repository.ErrPlanNotFound
		},
	}
	engine := newPlanRouterWithFake(repo)

	rec := doDelete(engine, "/api/v1/planes/999")

	require.Equal(t, http.StatusNotFound, rec.Code)

	var body errorDTO
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	assert.Equal(t, "PLAN_NOT_FOUND", body.Error.Code)
}

// TestPlanHandler_EliminarPlan_ConPagosAsociados_Returns409 — 409
// PLAN_TIENE_PAGOS, sin eliminar el plan — valida AC-09 (FEAT-010): la FK
// fk_pagos_plan (ON DELETE RESTRICT) rechaza el DELETE cuando el plan tiene
// al menos un pago asociado.
func TestPlanHandler_EliminarPlan_ConPagosAsociados_Returns409(t *testing.T) {
	repo := &fakePlanRepo{
		deleteFn: func(ctx context.Context, id int) error {
			return repository.ErrPlanTienePagos
		},
	}
	engine := newPlanRouterWithFake(repo)

	rec := doDelete(engine, "/api/v1/planes/1")

	require.Equal(t, http.StatusConflict, rec.Code)

	var body errorDTO
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	assert.Equal(t, "PLAN_TIENE_PAGOS", body.Error.Code)
}

// TestPlanHandler_EliminarPlan_IDInvalido — 400, id no numérico.
func TestPlanHandler_EliminarPlan_IDInvalido(t *testing.T) {
	engine := newPlanRouterWithFake(&fakePlanRepo{})

	rec := doDelete(engine, "/api/v1/planes/abc")

	require.Equal(t, http.StatusBadRequest, rec.Code)

	var body errorDTO
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	assert.Equal(t, "VALIDATION_ERROR", body.Error.Code)
}

// TestPlanHandler_RepositoryFailure_Returns500 — un error genérico
// (no-sentinel) del repositorio se traduce en 500 INTERNAL_ERROR sin filtrar
// el detalle interno en el body — mismo patrón que
// TestClienteHandler_RepositoryFailure_Returns500.
func TestPlanHandler_RepositoryFailure_Returns500(t *testing.T) {
	repo := &fakePlanRepo{
		createFn: func(ctx context.Context, nombre string, precio float64, duracionDias int) (*models.Plan, error) {
			return nil, errors.New("connection reset by peer")
		},
	}
	engine := newPlanRouterWithFake(repo)

	rec := doPost(engine, "/api/v1/planes", map[string]interface{}{
		"nombre":        "Mensual",
		"precio":        5000,
		"duracion_dias": 30,
	})

	require.Equal(t, http.StatusInternalServerError, rec.Code)

	var body errorDTO
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	assert.Equal(t, "INTERNAL_ERROR", body.Error.Code)
	assert.NotContains(t, body.Error.Message, "connection reset by peer",
		"el mensaje de error no debe filtrar el detalle interno")
}
