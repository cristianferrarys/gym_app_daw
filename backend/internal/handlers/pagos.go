// Package handlers implementa la capa HTTP (Gin) de la API. Los handlers
// nunca acceden a la base de datos directamente — siempre a través de
// internal/services (convención de capas de AGENTS.md).
package handlers

import (
	"errors"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/gymapp/backend/internal/apierr"
	"github.com/gymapp/backend/internal/models"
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

// registrarPagoRequest es el body esperado por POST /pagos — mismo estilo de
// binding que crearPlanRequest (planes.go): validación de forma en la capa
// de transporte, primera línea de defensa antes de que el service valide
// existencia de cliente_id/plan_id.
type registrarPagoRequest struct {
	ClienteID        uuid.UUID `json:"cliente_id" binding:"required"`
	PlanID           int       `json:"plan_id" binding:"required"`
	Monto            float64   `json:"monto" binding:"required,gt=0"`
	FechaPago        string    `json:"fecha_pago" binding:"required"`
	MetodoPago       string    `json:"metodo_pago" binding:"required,oneof=efectivo tarjeta transferencia"`
	FechaVencimiento string    `json:"fecha_vencimiento" binding:"required"`
}

// pagoAdminResponse es el DTO de respuesta del CRUD administrado de pagos
// (FEAT-010) — separado de pagoResponse (usado por GetHistorial) porque este
// SÍ incluye cliente_id; pagoResponse no se toca (AC-11, contrato del socio
// congelado).
type pagoAdminResponse struct {
	ID               string  `json:"id"`
	ClienteID        string  `json:"cliente_id"`
	PlanID           int     `json:"plan_id"`
	Monto            float64 `json:"monto"`
	FechaPago        string  `json:"fecha_pago"`
	MetodoPago       string  `json:"metodo_pago"`
	FechaVencimiento string  `json:"fecha_vencimiento"`
}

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

// RegistrarPago maneja POST /api/v1/pagos. Excepción de diseño explícita
// (spec Block 3, mitigación del threat model): si el cliente_id/plan_id
// referenciados no existen, responde 400 VALIDATION_ERROR — no 404 como el
// resto de los handlers de este repo — porque en una creación un
// cliente_id/plan_id inexistente en el body es un error de validación del
// payload, no "el recurso que quiero editar no existe".
func (h *PagoHandler) RegistrarPago(c *gin.Context) {
	var req registrarPagoRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apierr.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "datos inválidos")
		return
	}

	fechaPago, err := time.Parse(fechaFormat, req.FechaPago)
	if err != nil {
		apierr.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "fecha_pago inválida")
		return
	}

	fechaVencimiento, err := time.Parse(fechaFormat, req.FechaVencimiento)
	if err != nil {
		apierr.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "fecha_vencimiento inválida")
		return
	}

	pago, err := h.service.RegistrarPago(c.Request.Context(), req.ClienteID, req.PlanID, req.Monto, fechaPago, fechaVencimiento, req.MetodoPago)
	if err != nil {
		if errors.Is(err, services.ErrClienteNotFound) || errors.Is(err, services.ErrPlanNotFound) {
			apierr.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "cliente_id o plan_id inexistente")
			return
		}
		log.Printf("registrar pago: %v", err)
		apierr.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "ocurrió un error interno")
		return
	}

	apierr.Success(c, http.StatusCreated, toPagoAdminResponse(pago), 0)
}

// ListarPagos maneja GET /api/v1/pagos. cliente_id es un filtro opcional por
// query param; ausente o vacío lista todos los pagos del gimnasio.
func (h *PagoHandler) ListarPagos(c *gin.Context) {
	var clienteID *uuid.UUID
	if raw := c.Query("cliente_id"); raw != "" {
		if parsed, err := uuid.Parse(raw); err == nil {
			clienteID = &parsed
		}
	}

	page := parseOptionalInt(c.Query("page"))
	size := parseOptionalInt(c.Query("size"))

	result, err := h.service.ListarPagos(c.Request.Context(), clienteID, page, size)
	if err != nil {
		log.Printf("listar pagos: %v", err)
		apierr.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "ocurrió un error interno")
		return
	}

	data := make([]pagoAdminResponse, 0, len(result.Pagos))
	for i := range result.Pagos {
		data = append(data, toPagoAdminResponse(&result.Pagos[i]))
	}

	apierr.Success(c, http.StatusOK, data, result.Total)
}

// EliminarPago maneja DELETE /api/v1/pagos/:id.
func (h *PagoHandler) EliminarPago(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		apierr.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "id inválido")
		return
	}

	if err := h.service.EliminarPago(c.Request.Context(), id); err != nil {
		if errors.Is(err, services.ErrPagoNotFound) {
			apierr.Error(c, http.StatusNotFound, "PAGO_NOT_FOUND", "no existe ningún pago con ese id")
			return
		}
		log.Printf("eliminar pago: %v", err)
		apierr.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "ocurrió un error interno")
		return
	}

	apierr.Success(c, http.StatusOK, nil, 0)
}

// toPagoAdminResponse mapea models.Pago al DTO de respuesta del CRUD
// administrado (pagoAdminResponse), que sí incluye cliente_id.
func toPagoAdminResponse(p *models.Pago) pagoAdminResponse {
	return pagoAdminResponse{
		ID:               p.ID.String(),
		ClienteID:        p.ClienteID.String(),
		PlanID:           p.PlanID,
		Monto:            p.Monto,
		FechaPago:        p.FechaPago.Format(fechaFormat),
		MetodoPago:       p.MetodoPago,
		FechaVencimiento: p.FechaVencimiento.Format(fechaFormat),
	}
}
