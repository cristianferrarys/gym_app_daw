package models

import (
	"time"

	"github.com/google/uuid"
)

// Pago representa un pago registrado por un socio (tabla `pagos`). Refleja
// las columnas expuestas por PagoRepository.ListByClienteID/Create/List —
// incluye cliente_id desde FEAT-010 (CRUD administrado de pagos). El DTO de
// respuesta del socio (handlers/pagos.go:pagoResponse) no lee este campo, así
// que el contrato JSON de GET /socios/:codigo_acceso/pagos no cambia.
type Pago struct {
	ID               uuid.UUID `json:"id"`
	ClienteID        uuid.UUID `json:"cliente_id"`
	Monto            float64   `json:"monto"`
	FechaPago        time.Time `json:"fecha_pago"`
	MetodoPago       string    `json:"metodo_pago"`
	FechaVencimiento time.Time `json:"fecha_vencimiento"`
	PlanID           int       `json:"plan_id"`
}
