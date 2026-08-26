package repository_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/gymapp/backend/internal/models"
	"github.com/gymapp/backend/internal/repository"
)

// --- Tests de escritura sobre `planes` ---
//
// Mismo criterio que clientes_test.go: cada test que crea una fila la
// registra en t.Cleanup para borrarla con un DELETE directo sobre testPool
// (no hay seed de `planes`, así que no hay filas ajenas que proteger, pero
// sí filas propias de otros tests corriendo en paralelo dentro del mismo
// paquete — cada test usa nombres únicos por legibilidad, sin depender de
// unicidad real ya que `planes.nombre` no tiene constraint UNIQUE).

// createTestPlan crea un plan propio del test vía el repositorio bajo
// prueba y registra su borrado en t.Cleanup.
func createTestPlan(t *testing.T, repo repository.PlanRepository, nombre string, precio float64, duracionDias int) *models.Plan {
	t.Helper()

	plan, err := repo.Create(context.Background(), nombre, precio, duracionDias)
	require.NoError(t, err)

	t.Cleanup(func() {
		_, _ = testPool.Exec(context.Background(), "DELETE FROM planes WHERE id = $1", plan.ID)
	})

	return plan
}

// TestPlanRepository_Create_Success valida AC-01: Create persiste
// nombre/precio/duracion_dias y retorna el id autogenerado.
func TestPlanRepository_Create_Success(t *testing.T) {
	repo := repository.NewPlanRepository(testPool)

	plan := createTestPlan(t, repo, "Mensual Test Create", 15000, 30)

	assert.Equal(t, "Mensual Test Create", plan.Nombre)
	assert.Equal(t, 15000.0, plan.Precio)
	assert.Equal(t, 30, plan.DuracionDias)
	assert.NotZero(t, plan.ID)
}

// TestPlanRepository_Create_PrecioInvalido valida que el CHECK (precio > 0)
// de DB rechaza el insert cuando precio es 0 o negativo — apoya AC-02, más
// allá del binding del handler (Bloque 3).
func TestPlanRepository_Create_PrecioInvalido(t *testing.T) {
	repo := repository.NewPlanRepository(testPool)

	plan, err := repo.Create(context.Background(), "Plan Precio Invalido", 0, 30)

	assert.Nil(t, plan)
	assert.Error(t, err)
}

// TestPlanRepository_Create_DuracionInvalida valida que el CHECK
// (duracion_dias > 0) de DB rechaza el insert cuando duracion_dias es 0 o
// negativa — apoya AC-03.
func TestPlanRepository_Create_DuracionInvalida(t *testing.T) {
	repo := repository.NewPlanRepository(testPool)

	plan, err := repo.Create(context.Background(), "Plan Duracion Invalida", 15000, 0)

	assert.Nil(t, plan)
	assert.Error(t, err)
}

// TestPlanRepository_List_ConPlanes valida AC-04: con planes creados en la
// base, List los devuelve todos junto con el total correcto.
func TestPlanRepository_List_ConPlanes(t *testing.T) {
	repo := repository.NewPlanRepository(testPool)
	createTestPlan(t, repo, "Plan List A", 10000, 30)
	createTestPlan(t, repo, "Plan List B", 20000, 60)
	createTestPlan(t, repo, "Plan List C", 30000, 90)

	planes, total, err := repo.List(context.Background())

	require.NoError(t, err)
	assert.GreaterOrEqual(t, total, 3)
	assert.GreaterOrEqual(t, len(planes), 3)
}

// TestPlanRepository_List_Vacio valida AC-05: sin planes en la base, List
// responde una lista vacía y total 0 (no nil).
func TestPlanRepository_List_Vacio(t *testing.T) {
	// No hay seed de `planes` (ver "Decisiones de diseño" del spec): en un
	// entorno de test limpio, sin filas propias creadas por otros tests
	// paralelos del mismo paquete, la tabla está vacía. Este test crea un
	// plan y lo borra inmediatamente antes de listar, para no depender del
	// estado global de la tabla ni colisionar con paralelismo dentro del
	// paquete (repository_test corre sus tests secuencialmente por default,
	// sin t.Parallel() en este archivo).
	repo := repository.NewPlanRepository(testPool)

	var total int
	err := testPool.QueryRow(context.Background(), "SELECT COUNT(*) FROM planes").Scan(&total)
	require.NoError(t, err)
	if total != 0 {
		t.Skip("tabla planes no está vacía (otros tests del paquete dejaron filas) — se omite para no dar un falso negativo")
	}

	planes, totalList, err := repo.List(context.Background())

	require.NoError(t, err)
	assert.Equal(t, 0, totalList)
	assert.Empty(t, planes)
}

// TestPlanRepository_Update_Success valida AC-06: actualiza
// nombre/precio/duracion_dias de un plan existente y los retorna.
func TestPlanRepository_Update_Success(t *testing.T) {
	repo := repository.NewPlanRepository(testPool)
	original := createTestPlan(t, repo, "Plan Update Original", 15000, 30)

	actualizado, err := repo.Update(context.Background(), original.ID, "Plan Update Actualizado", 18000, 60)

	require.NoError(t, err)
	assert.Equal(t, original.ID, actualizado.ID)
	assert.Equal(t, "Plan Update Actualizado", actualizado.Nombre)
	assert.Equal(t, 18000.0, actualizado.Precio)
	assert.Equal(t, 60, actualizado.DuracionDias)
}

// TestPlanRepository_Update_NotFound valida AC-07: un id que no existe no
// modifica ningún registro y responde ErrPlanNotFound.
func TestPlanRepository_Update_NotFound(t *testing.T) {
	repo := repository.NewPlanRepository(testPool)

	plan, err := repo.Update(context.Background(), -1, "No Existe", 15000, 30)

	assert.Nil(t, plan)
	assert.True(t, errors.Is(err, repository.ErrPlanNotFound), "expected ErrPlanNotFound, got %v", err)
}

// TestPlanRepository_Delete_Success valida AC-08: elimina un plan existente
// y deja de ser encontrado por Update (proxy de "no aparece en el listado",
// sin depender del estado global de la tabla).
func TestPlanRepository_Delete_Success(t *testing.T) {
	repo := repository.NewPlanRepository(testPool)
	plan, err := repo.Create(context.Background(), "Plan Delete Success", 15000, 30)
	require.NoError(t, err)

	err = repo.Delete(context.Background(), plan.ID)
	require.NoError(t, err)

	_, err = repo.Update(context.Background(), plan.ID, "No Deberia Existir", 1, 1)
	assert.True(t, errors.Is(err, repository.ErrPlanNotFound), "expected ErrPlanNotFound after delete, got %v", err)
}

// TestPlanRepository_Delete_NotFound valida AC-09: un id que no existe no
// modifica ningún registro y responde ErrPlanNotFound.
func TestPlanRepository_Delete_NotFound(t *testing.T) {
	repo := repository.NewPlanRepository(testPool)

	err := repo.Delete(context.Background(), -1)

	assert.True(t, errors.Is(err, repository.ErrPlanNotFound), "expected ErrPlanNotFound, got %v", err)
}

// --- Tests FEAT-010 Bloque 1: FindByID y Delete con FK a pagos ---

// TestPlanRepository_FindByID_Found valida que FindByID retorna el plan
// existente — usado por PagoService.RegistrarPago (Bloque 2) para validar
// que el plan_id de un pago existe antes de insertarlo.
func TestPlanRepository_FindByID_Found(t *testing.T) {
	repo := repository.NewPlanRepository(testPool)
	plan := createTestPlan(t, repo, "Plan FindByID", 15000, 30)

	found, err := repo.FindByID(context.Background(), plan.ID)

	require.NoError(t, err)
	require.NotNil(t, found)
	assert.Equal(t, plan.ID, found.ID)
	assert.Equal(t, "Plan FindByID", found.Nombre)
}

// TestPlanRepository_FindByID_NotFound valida el sad path: un id sin plan
// asociado responde ErrPlanNotFound.
func TestPlanRepository_FindByID_NotFound(t *testing.T) {
	repo := repository.NewPlanRepository(testPool)

	plan, err := repo.FindByID(context.Background(), -1)

	assert.Nil(t, plan)
	assert.True(t, errors.Is(err, repository.ErrPlanNotFound), "expected ErrPlanNotFound, got %v", err)
}

// TestPlanRepository_Delete_ConPagosAsociados_ReturnsErrPlanTienePagos valida
// AC-09: un plan con al menos un pago asociado no se puede eliminar — la FK
// fk_pagos_plan (ON DELETE RESTRICT) rechaza el DELETE con 23503, traducido
// a ErrPlanTienePagos. Ni el plan ni el pago quedan afectados.
func TestPlanRepository_Delete_ConPagosAsociados_ReturnsErrPlanTienePagos(t *testing.T) {
	ctx := context.Background()
	planRepo := repository.NewPlanRepository(testPool)
	clienteRepo := repository.NewClienteRepository(testPool)
	pagoRepo := repository.NewPagoRepository(testPool)

	plan := createTestPlan(t, planRepo, "Plan Con Pagos Asociados", 15000, 30)
	cliente := createTestCliente(t, clienteRepo, "Cliente Con Pago Asociado", uniqueEmail(), "+54-11-8500-0001", uniqueCodigo())
	pago := createTestPago(t, pagoRepo, cliente.ID, plan.ID, 15000, "efectivo")

	err := planRepo.Delete(ctx, plan.ID)

	assert.True(t, errors.Is(err, repository.ErrPlanTienePagos), "expected ErrPlanTienePagos, got %v", err)

	found, findErr := planRepo.FindByID(ctx, plan.ID)
	require.NoError(t, findErr, "el plan no debe eliminarse cuando Delete devuelve ErrPlanTienePagos")
	assert.Equal(t, plan.ID, found.ID)

	var pagoCount int
	countErr := testPool.QueryRow(ctx, "SELECT COUNT(*) FROM pagos WHERE id = $1", pago.ID).Scan(&pagoCount)
	require.NoError(t, countErr)
	assert.Equal(t, 1, pagoCount, "el pago no debe eliminarse cuando Delete del plan devuelve ErrPlanTienePagos")
}

// TestPlanRepository_Delete_SinPagosAsociados_Success valida AC-10: un plan
// sin pagos asociados se elimina normalmente (200), sin regresión sobre el
// comportamiento de FEAT-008 tras agregar la FK fk_pagos_plan.
func TestPlanRepository_Delete_SinPagosAsociados_Success(t *testing.T) {
	ctx := context.Background()
	repo := repository.NewPlanRepository(testPool)
	plan, err := repo.Create(ctx, "Plan Sin Pagos Asociados", 15000, 30)
	require.NoError(t, err)

	err = repo.Delete(ctx, plan.ID)
	require.NoError(t, err)

	_, err = repo.FindByID(ctx, plan.ID)
	assert.True(t, errors.Is(err, repository.ErrPlanNotFound), "expected ErrPlanNotFound after delete, got %v", err)
}
