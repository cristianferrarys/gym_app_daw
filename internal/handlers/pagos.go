// Package handlers implementa la capa HTTP (Gin) de la API. Los handlers
// nunca acceden a la base de datos directamente — siempre a través de
// internal/services (convención de capas de AGENTS.md).
package handlers

import (
	"errors"
	"log"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/gymapp/backend/internal/apierr"
	"github.com/gymapp/backend/internal/services"
)

// PagoHandler expone el historial de pagos de un socio vía HTTP.
type PagoHandler struct {
	service *services.PagoService
}

// NewPagoHandler construye un PagoHandler a partir del service del que
// depende.
func NewPagoHandler(service *services.PagoService) *PagoHandler {
	return &PagoHandler{service: service}
}

// pagoResponse es el DTO de un pago en la respuesta HTTP. Se define acá,
// separado de models.Pago, para no acoplar el contrato HTTP a cambios
// futuros en el modelo de dominio.
type pagoResponse struct {
	ID               string  `json:"id"`
	Monto            float64 `json:"monto"`
	FechaPago        string  `json:"fecha_pago"`
	MetodoPago       string  `json:"metodo_pago"`
	FechaVencimiento string  `json:"fecha_vencimiento"`
	PlanID           int     `json:"plan_id"`
}

// fechaFormat es el formato de fecha del contrato de API (YYYY-MM-DD).
const fechaFormat = "2006-01-02"

// GetHistorial maneja GET /api/v1/socios/:codigo_acceso/pagos.
func (h *PagoHandler) GetHistorial(c *gin.Context) {
	codigoAcceso := c.Param("codigo_acceso")
	page := parseOptionalInt(c.Query("page"))
	size := parseOptionalInt(c.Query("size"))

	result, err := h.service.GetHistorial(c.Request.Context(), codigoAcceso, page, size)
	if err != nil {
		if errors.Is(err, services.ErrSocioNotFound) {
			apierr.Error(c, http.StatusNotFound, "SOCIO_NOT_FOUND", "no existe ningún socio con ese código de acceso")
			return
		}
		// Detalle interno solo en el log del servidor — el body de la
		// respuesta nunca lo expone (mitigación de fuga de información).
		log.Printf("get historial pagos: %v", err)
		apierr.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "ocurrió un error interno")
		return
	}

	data := make([]pagoResponse, 0, len(result.Pagos))
	for _, p := range result.Pagos {
		data = append(data, pagoResponse{
			ID:               p.ID.String(),
			Monto:            p.Monto,
			FechaPago:        p.FechaPago.Format(fechaFormat),
			MetodoPago:       p.MetodoPago,
			FechaVencimiento: p.FechaVencimiento.Format(fechaFormat),
			PlanID:           p.PlanID,
		})
	}

	apierr.Success(c, http.StatusOK, data, result.Total)
}

// parseOptionalInt parsea un query param opcional a *int. Ausente o no
// numérico se tratan igual — nil — nunca provocan un 400 (contrato del
// spec: page/size siempre clampean, jamás rechazan la request).
func parseOptionalInt(raw string) *int {
	if raw == "" {
		return nil
	}
	v, err := strconv.Atoi(raw)
	if err != nil {
		return nil
	}
	return &v
}
