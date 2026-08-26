package repository_test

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
)

// TestListByClienteID_IsolatesBySocio es el criterio de aceptación insignia
// del ticket (AC-02): los pagos del socio A nunca deben aparecer en el
// historial del socio B, y viceversa.
func TestListByClienteID_IsolatesBySocio(t *testing.T) {
	ctx := context.Background()
	clienteRepo := repository.NewClienteRepository(testPool)
	pagoRepo := repository.NewPagoRepository(testPool)

	socioA, err := clienteRepo.FindByCodigoAcceso(ctx, "AAA111")
	require.NoError(t, err)
	socioB, err := clienteRepo.FindByCodigoAcceso(ctx, "BBB222")
	require.NoError(t, err)

	pagosA, totalA, err := pagoRepo.ListByClienteID(ctx, socioA.ID, 1, 10)
	require.NoError(t, err)
	pagosB, totalB, err := pagoRepo.ListByClienteID(ctx, socioB.ID, 1, 10)
	require.NoError(t, err)

	// Conteos exactos del seed del Bloque 1.
	assert.Equal(t, 2, totalA, "socio A debe tener exactamente 2 pagos sembrados")
	assert.Len(t, pagosA, 2)
	assert.Equal(t, 5, totalB, "socio B debe tener exactamente 5 pagos sembrados")
	assert.Len(t, pagosB, 5)

	idsA := make(map[string]bool, len(pagosA))
	for _, p := range pagosA {
		idsA[p.ID.String()] = true
	}
	for _, p := range pagosB {
		assert.False(t, idsA[p.ID.String()],
			"pago %s de socio B apareció en el historial de socio A — fuga de aislamiento", p.ID)
	}

	idsB := make(map[string]bool, len(pagosB))
	for _, p := range pagosB {
		idsB[p.ID.String()] = true
	}
	for _, p := range pagosA {
		assert.False(t, idsB[p.ID.String()],
			"pago %s de socio A apareció en el historial de socio B — fuga de aislamiento", p.ID)
	}
}

// TestListByClienteID_OrderDesc valida que los pagos vuelven ordenados por
// fecha_pago descendente — apoya AC-06.
func TestListByClienteID_OrderDesc(t *testing.T) {
	ctx := context.Background()
	clienteRepo := repository.NewClienteRepository(testPool)
	pagoRepo := repository.NewPagoRepository(testPool)

	socioB, err := clienteRepo.FindByCodigoAcceso(ctx, "BBB222")
	require.NoError(t, err)

	pagos, _, err := pagoRepo.ListByClienteID(ctx, socioB.ID, 1, 10)
	require.NoError(t, err)
	require.Len(t, pagos, 5)

	for i := 1; i < len(pagos); i++ {
		assert.False(t, pagos[i].FechaPago.After(pagos[i-1].FechaPago),
			"pagos no están ordenados descendentemente por fecha_pago en la posición %d", i)
	}

	// La fecha_pago más reciente del seed de socio B es 2026-06-01.
	assert.Equal(t, 2026, pagos[0].FechaPago.Year())
	assert.Equal(t, time.June, pagos[0].FechaPago.Month())
	assert.Equal(t, 1, pagos[0].FechaPago.Day())
}

// TestListByClienteID_Pagination valida que page/size recortan y desplazan
// correctamente sobre los 5 pagos sembrados del socio B — apoya AC-06.
func TestListByClienteID_Pagination(t *testing.T) {
	ctx := context.Background()
	clienteRepo := repository.NewClienteRepository(testPool)
	pagoRepo := repository.NewPagoRepository(testPool)

	socioB, err := clienteRepo.FindByCodigoAcceso(ctx, "BBB222")
	require.NoError(t, err)

	all, total, err := pagoRepo.ListByClienteID(ctx, socioB.ID, 1, 10)
	require.NoError(t, err)
	require.Equal(t, 5, total)
	require.Len(t, all, 5)

	page2, total2, err := pagoRepo.ListByClienteID(ctx, socioB.ID, 2, 2)
	require.NoError(t, err)
	assert.Equal(t, 5, total2, "el total no cambia con la paginación")
	require.Len(t, page2, 2)

	// page=2, size=2 sobre 5 pagos ordenados desc → posiciones 3ra y 4ta
	// (índices 0-based 2 y 3 de la lista completa), no la 1ra/2da.
	assert.Equal(t, all[2].ID, page2[0].ID)
	assert.Equal(t, all[3].ID, page2[1].ID)
	assert.NotEqual(t, all[0].ID, page2[0].ID)
	assert.NotEqual(t, all[1].ID, page2[0].ID)
}

// TestListByClienteID_EmptyHistory valida que un cliente sin pagos retorna
// slice vacío y total 0, nunca un error — apoya AC-04.
func TestListByClienteID_EmptyHistory(t *testing.T) {
	ctx := context.Background()
	clienteRepo := repository.NewClienteRepository(testPool)
	pagoRepo := repository.NewPagoRepository(testPool)

	socioC, err := clienteRepo.FindByCodigoAcceso(ctx, "CCC333")
	require.NoError(t, err)

	pagos, total, err := pagoRepo.ListByClienteID(ctx, socioC.ID, 1, 10)

	require.NoError(t, err)
	assert.Equal(t, 0, total)
	assert.NotNil(t, pagos)
	assert.Len(t, pagos, 0)
}

// --- Tests de escritura (Create/List/Delete, FEAT-010 Bloque 1) ---
//
// Mismo criterio que clientes_test.go/planes_test.go: cada test crea sus
// propios cliente/plan/pago vía los repositorios bajo prueba y registra su
// borrado en t.Cleanup — nunca opera sobre el seed (AAA111/BBB222/CCC333,
// planes 1/2) ni sobre filas de otro test (Regla #0 de
// .daw/rules/testing.instructions.md).

// createTestPago crea un pago propio del test vía PagoRepository.Create y
// registra su borrado en t.Cleanup.
func createTestPago(t *testing.T, repo repository.PagoRepository, clienteID uuid.UUID, planID int, monto float64, metodoPago string) *models.Pago {
	t.Helper()

	fechaPago := time.Date(2026, time.August, 1, 0, 0, 0, 0, time.UTC)
	fechaVencimiento := fechaPago.AddDate(0, 1, 0)

	pago, err := repo.Create(context.Background(), models.Pago{
		ClienteID:        clienteID,
		PlanID:           planID,
		Monto:            monto,
		FechaPago:        fechaPago,
		MetodoPago:       metodoPago,
		FechaVencimiento: fechaVencimiento,
	})
	require.NoError(t, err)

	t.Cleanup(func() {
		_, _ = testPool.Exec(context.Background(), "DELETE FROM pagos WHERE id = $1", pago.ID)
	})

	return pago
}

// TestPagoRepository_Create_Success valida AC-01: Create persiste el pago
// (incluido cliente_id) y retorna el id generado por la DB.
func TestPagoRepository_Create_Success(t *testing.T) {
	pagoRepo := repository.NewPagoRepository(testPool)
	clienteRepo := repository.NewClienteRepository(testPool)
	planRepo := repository.NewPlanRepository(testPool)

	cliente := createTestCliente(t, clienteRepo, "Cliente Pago Create", uniqueEmail(), "+54-11-8000-0001", uniqueCodigo())
	plan := createTestPlan(t, planRepo, "Plan Pago Create", 15000, 30)

	pago := createTestPago(t, pagoRepo, cliente.ID, plan.ID, 15000, "efectivo")

	assert.NotEqual(t, uuid.Nil, pago.ID)
	assert.Equal(t, cliente.ID, pago.ClienteID)
	assert.Equal(t, plan.ID, pago.PlanID)
	assert.Equal(t, 15000.0, pago.Monto)
	assert.Equal(t, "efectivo", pago.MetodoPago)
}

// TestPagoRepository_List_SinFiltro_IncluyeTodos valida AC-02: sin
// clienteID, List devuelve todos los pagos paginados (delta antes/después,
// sin asumir el estado global de la tabla).
func TestPagoRepository_List_SinFiltro_IncluyeTodos(t *testing.T) {
	ctx := context.Background()
	pagoRepo := repository.NewPagoRepository(testPool)
	clienteRepo := repository.NewClienteRepository(testPool)
	planRepo := repository.NewPlanRepository(testPool)

	cliente := createTestCliente(t, clienteRepo, "Cliente Pago List", uniqueEmail(), "+54-11-8000-0002", uniqueCodigo())
	plan := createTestPlan(t, planRepo, "Plan Pago List", 15000, 30)

	_, totalBefore, err := pagoRepo.List(ctx, nil, 1, 1000)
	require.NoError(t, err)

	p1 := createTestPago(t, pagoRepo, cliente.ID, plan.ID, 1000, "efectivo")
	p2 := createTestPago(t, pagoRepo, cliente.ID, plan.ID, 2000, "tarjeta")

	pagos, totalAfter, err := pagoRepo.List(ctx, nil, 1, 1000)
	require.NoError(t, err)
	assert.Equal(t, totalBefore+2, totalAfter)

	ids := make(map[string]bool, len(pagos))
	for _, p := range pagos {
		ids[p.ID.String()] = true
	}
	assert.True(t, ids[p1.ID.String()], "pago %s no apareció en List sin filtro", p1.ID)
	assert.True(t, ids[p2.ID.String()], "pago %s no apareció en List sin filtro", p2.ID)
}

// TestPagoRepository_List_ConClienteID_Filtra valida AC-03: con clienteID,
// List devuelve solo los pagos de ese cliente.
func TestPagoRepository_List_ConClienteID_Filtra(t *testing.T) {
	ctx := context.Background()
	pagoRepo := repository.NewPagoRepository(testPool)
	clienteRepo := repository.NewClienteRepository(testPool)
	planRepo := repository.NewPlanRepository(testPool)

	clienteX := createTestCliente(t, clienteRepo, "Cliente Pago Filtro X", uniqueEmail(), "+54-11-8000-0003", uniqueCodigo())
	clienteY := createTestCliente(t, clienteRepo, "Cliente Pago Filtro Y", uniqueEmail(), "+54-11-8000-0004", uniqueCodigo())
	plan := createTestPlan(t, planRepo, "Plan Pago Filtro", 15000, 30)

	pagoX := createTestPago(t, pagoRepo, clienteX.ID, plan.ID, 1000, "efectivo")
	createTestPago(t, pagoRepo, clienteY.ID, plan.ID, 2000, "tarjeta")

	pagos, total, err := pagoRepo.List(ctx, &clienteX.ID, 1, 10)

	require.NoError(t, err)
	assert.Equal(t, 1, total)
	require.Len(t, pagos, 1)
	assert.Equal(t, pagoX.ID, pagos[0].ID)
	assert.Equal(t, clienteX.ID, pagos[0].ClienteID)
}

// TestPagoRepository_Delete_Success valida AC-04: elimina un pago existente.
func TestPagoRepository_Delete_Success(t *testing.T) {
	ctx := context.Background()
	pagoRepo := repository.NewPagoRepository(testPool)
	clienteRepo := repository.NewClienteRepository(testPool)
	planRepo := repository.NewPlanRepository(testPool)

	cliente := createTestCliente(t, clienteRepo, "Cliente Pago Delete", uniqueEmail(), "+54-11-8000-0005", uniqueCodigo())
	plan := createTestPlan(t, planRepo, "Plan Pago Delete", 15000, 30)
	pago := createTestPago(t, pagoRepo, cliente.ID, plan.ID, 15000, "efectivo")

	err := pagoRepo.Delete(ctx, pago.ID)
	require.NoError(t, err)

	var count int
	countErr := testPool.QueryRow(ctx, "SELECT COUNT(*) FROM pagos WHERE id = $1", pago.ID).Scan(&count)
	require.NoError(t, countErr)
	assert.Equal(t, 0, count)
}

// TestPagoRepository_Delete_NotFound valida AC-07: un id inexistente
// responde ErrPagoNotFound.
func TestPagoRepository_Delete_NotFound(t *testing.T) {
	ctx := context.Background()
	pagoRepo := repository.NewPagoRepository(testPool)

	err := pagoRepo.Delete(ctx, uuid.New())

	assert.True(t, errors.Is(err, repository.ErrPagoNotFound), "expected ErrPagoNotFound, got %v", err)
}
