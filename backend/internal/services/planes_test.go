package services_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/gymapp/backend/internal/models"
	"github.com/gymapp/backend/internal/repository"
	"github.com/gymapp/backend/internal/services"
)

// fakePlanRepo es un doble de prueba escrito a mano para
// repository.PlanRepository — la interfaz es lo bastante chica como para no
// justificar una librería de mocking (mismo criterio que fakeClienteRepo en
// este mismo paquete). Los *Fn son func-opcionales para poder simular
// distintos resultados de error/valor por sub-test sin necesitar un doble
// distinto por caso.
type fakePlanRepo struct {
	createFn func(ctx context.Context, nombre string, precio float64, duracionDias int) (*models.Plan, error)

	// findByIDFn es un func-opcional para FindByID (usado por
	// PagoService.RegistrarPago, Bloque 2, para validar que el plan_id de un
	// pago existe antes de insertarlo).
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

// TestPlanService_CrearPlan_Success valida que CrearPlan delega directo al
// repositorio y retorna el plan creado, sin lógica adicional (a diferencia de
// ClienteService.CrearCliente, no hay retry que probar acá).
func TestPlanService_CrearPlan_Success(t *testing.T) {
	expected := &models.Plan{ID: 1, Nombre: "Mensual", Precio: 5000, DuracionDias: 30}

	callCount := 0
	repo := &fakePlanRepo{
		createFn: func(ctx context.Context, nombre string, precio float64, duracionDias int) (*models.Plan, error) {
			callCount++
			assert.Equal(t, "Mensual", nombre)
			assert.Equal(t, 5000.0, precio)
			assert.Equal(t, 30, duracionDias)
			return expected, nil
		},
	}
	svc := services.NewPlanService(repo)

	plan, err := svc.CrearPlan(context.Background(), "Mensual", 5000, 30)

	require.NoError(t, err)
	assert.Equal(t, expected, plan)
	assert.Equal(t, 1, callCount)
}

// TestPlanService_CrearPlan_GenericError_PropagatesWrapped valida que un
// error genérico del repositorio se propaga envuelto, sin traducirse a
// ErrPlanNotFound.
func TestPlanService_CrearPlan_GenericError_PropagatesWrapped(t *testing.T) {
	dbErr := errors.New("some db failure")
	repo := &fakePlanRepo{
		createFn: func(ctx context.Context, nombre string, precio float64, duracionDias int) (*models.Plan, error) {
			return nil, dbErr
		},
	}
	svc := services.NewPlanService(repo)

	plan, err := svc.CrearPlan(context.Background(), "Mensual", 5000, 30)

	assert.Nil(t, plan)
	require.Error(t, err)
	assert.NotErrorIs(t, err, services.ErrPlanNotFound)
}

// TestPlanService_ListarPlanes_Success valida que ListarPlanes delega directo
// al repositorio y retorna la lista completa junto con el total, sin paginar
// (NFR-04).
func TestPlanService_ListarPlanes_Success(t *testing.T) {
	planes := []models.Plan{
		{ID: 1, Nombre: "Mensual", Precio: 5000, DuracionDias: 30},
		{ID: 2, Nombre: "Anual", Precio: 50000, DuracionDias: 365},
	}
	repo := &fakePlanRepo{listPlanes: planes, listTotal: 2}
	svc := services.NewPlanService(repo)

	result, total, err := svc.ListarPlanes(context.Background())

	require.NoError(t, err)
	assert.Equal(t, planes, result)
	assert.Equal(t, 2, total)
}

// TestPlanService_ListarPlanes_GenericError_PropagatesWrapped valida que un
// error genérico del repositorio se propaga envuelto.
func TestPlanService_ListarPlanes_GenericError_PropagatesWrapped(t *testing.T) {
	dbErr := errors.New("some db failure")
	repo := &fakePlanRepo{listErr: dbErr}
	svc := services.NewPlanService(repo)

	result, total, err := svc.ListarPlanes(context.Background())

	assert.Nil(t, result)
	assert.Equal(t, 0, total)
	require.Error(t, err)
}

// TestPlanService_ActualizarPlan_Success valida que ActualizarPlan delega
// directo al repositorio y retorna el plan actualizado.
func TestPlanService_ActualizarPlan_Success(t *testing.T) {
	expected := &models.Plan{ID: 1, Nombre: "Mensual Plus", Precio: 6000, DuracionDias: 30}

	repo := &fakePlanRepo{
		updateFn: func(ctx context.Context, id int, nombre string, precio float64, duracionDias int) (*models.Plan, error) {
			assert.Equal(t, 1, id)
			assert.Equal(t, "Mensual Plus", nombre)
			assert.Equal(t, 6000.0, precio)
			assert.Equal(t, 30, duracionDias)
			return expected, nil
		},
	}
	svc := services.NewPlanService(repo)

	plan, err := svc.ActualizarPlan(context.Background(), 1, "Mensual Plus", 6000, 30)

	require.NoError(t, err)
	assert.Equal(t, expected, plan)
}

// TestPlanService_ActualizarPlan_NotFound_MapsToServiceSentinel valida que
// repository.ErrPlanNotFound se traduce a services.ErrPlanNotFound.
func TestPlanService_ActualizarPlan_NotFound_MapsToServiceSentinel(t *testing.T) {
	repo := &fakePlanRepo{
		updateFn: func(ctx context.Context, id int, nombre string, precio float64, duracionDias int) (*models.Plan, error) {
			return nil, repository.ErrPlanNotFound
		},
	}
	svc := services.NewPlanService(repo)

	plan, err := svc.ActualizarPlan(context.Background(), 999, "Mensual", 5000, 30)

	assert.Nil(t, plan)
	assert.ErrorIs(t, err, services.ErrPlanNotFound)
}

// TestPlanService_ActualizarPlan_GenericError_PropagatesWrapped valida que un
// error genérico del repositorio se propaga envuelto, sin traducirse a
// ErrPlanNotFound.
func TestPlanService_ActualizarPlan_GenericError_PropagatesWrapped(t *testing.T) {
	dbErr := errors.New("some db failure")
	repo := &fakePlanRepo{
		updateFn: func(ctx context.Context, id int, nombre string, precio float64, duracionDias int) (*models.Plan, error) {
			return nil, dbErr
		},
	}
	svc := services.NewPlanService(repo)

	plan, err := svc.ActualizarPlan(context.Background(), 1, "Mensual", 5000, 30)

	assert.Nil(t, plan)
	require.Error(t, err)
	assert.NotErrorIs(t, err, services.ErrPlanNotFound)
}

// TestPlanService_EliminarPlan_Success valida que EliminarPlan delega directo
// al repositorio sin error.
func TestPlanService_EliminarPlan_Success(t *testing.T) {
	callCount := 0
	repo := &fakePlanRepo{
		deleteFn: func(ctx context.Context, id int) error {
			callCount++
			assert.Equal(t, 1, id)
			return nil
		},
	}
	svc := services.NewPlanService(repo)

	err := svc.EliminarPlan(context.Background(), 1)

	require.NoError(t, err)
	assert.Equal(t, 1, callCount)
}

// TestPlanService_EliminarPlan_NotFound_MapsToServiceSentinel valida que
// repository.ErrPlanNotFound se traduce a services.ErrPlanNotFound.
func TestPlanService_EliminarPlan_NotFound_MapsToServiceSentinel(t *testing.T) {
	repo := &fakePlanRepo{
		deleteFn: func(ctx context.Context, id int) error {
			return repository.ErrPlanNotFound
		},
	}
	svc := services.NewPlanService(repo)

	err := svc.EliminarPlan(context.Background(), 999)

	assert.ErrorIs(t, err, services.ErrPlanNotFound)
}

// TestPlanService_EliminarPlan_GenericError_PropagatesWrapped valida que un
// error genérico del repositorio se propaga envuelto, sin traducirse a
// ErrPlanNotFound.
func TestPlanService_EliminarPlan_GenericError_PropagatesWrapped(t *testing.T) {
	dbErr := errors.New("some db failure")
	repo := &fakePlanRepo{
		deleteFn: func(ctx context.Context, id int) error {
			return dbErr
		},
	}
	svc := services.NewPlanService(repo)

	err := svc.EliminarPlan(context.Background(), 1)

	require.Error(t, err)
	assert.NotErrorIs(t, err, services.ErrPlanNotFound)
}

// TestPlanService_EliminarPlan_TienePagos_PropagaErrPlanTienePagos valida
// AC-09: cuando planRepo.Delete devuelve repository.ErrPlanTienePagos (FK
// fk_pagos_plan violada), EliminarPlan lo propaga sin traducirlo — a
// diferencia de repository.ErrPlanNotFound, que sí se traduce a
// services.ErrPlanNotFound. El handler (Bloque 3) depende de recibir el
// sentinel del paquete repository intacto para mapear a 409.
func TestPlanService_EliminarPlan_TienePagos_PropagaErrPlanTienePagos(t *testing.T) {
	repo := &fakePlanRepo{
		deleteFn: func(ctx context.Context, id int) error {
			return repository.ErrPlanTienePagos
		},
	}
	svc := services.NewPlanService(repo)

	err := svc.EliminarPlan(context.Background(), 1)

	assert.ErrorIs(t, err, repository.ErrPlanTienePagos)
}
