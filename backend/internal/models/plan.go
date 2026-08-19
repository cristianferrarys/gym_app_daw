// Package models define las entidades de dominio compartidas entre las
// capas repository/service/handlers.
package models

// Plan representa un plan de membresía del gimnasio (tabla `planes`). Su PK
// es un SERIAL (int), no un UUID — a diferencia de Cliente/Pago, RNF-02 del
// PRD maestro solo aplica a esas dos tablas (ver "Decisiones de diseño" del
// spec de FEAT-008).
type Plan struct {
	ID           int     `json:"id"`
	Nombre       string  `json:"nombre"`
	Precio       float64 `json:"precio"`
	DuracionDias int     `json:"duracion_dias"`
}
