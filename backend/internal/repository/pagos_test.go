package repository_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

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
