package models

import (
	"time"

	"github.com/google/uuid"
)

// Pago representa un pago registrado por un socio (tabla `pagos`). Refleja
// las columnas expuestas por PagoRepository.ListByClienteID — no incluye
// cliente_id porque el listado ya viene filtrado por cliente y esa columna
// coincide 1:1 con el contrato de respuesta HTTP del Bloque 3.
type Pago struct {
	ID               uuid.UUID `json:"id"`
	Monto            float64   `json:"monto"`
	FechaPago        time.Time `json:"fecha_pago"`
	MetodoPago       string    `json:"metodo_pago"`
	FechaVencimiento time.Time `json:"fecha_vencimiento"`
	PlanID           int       `json:"plan_id"`
}
