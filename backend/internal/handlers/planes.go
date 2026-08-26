package handlers

import (
	"errors"
	"log"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/gymapp/backend/internal/apierr"
	"github.com/gymapp/backend/internal/models"
	"github.com/gymapp/backend/internal/services"
)

// PlanHandler expone el CRUD de planes de membresía vía HTTP.
type PlanHandler struct {
	service *services.PlanService
}

// NewPlanHandler construye un PlanHandler a partir del service del que
// depende.
func NewPlanHandler(service *services.PlanService) *PlanHandler {
	return &PlanHandler{service: service}
}

// crearPlanRequest es el body esperado por POST /planes. Los tags de binding
// reflejan las columnas/CHECK de db/init.sql (VARCHAR(80), precio > 0,
// duracion_dias > 0) — validación de forma en la capa de transporte, primera
// línea de defensa antes del CHECK de DB (ver "Decisiones de diseño" del spec
// de FEAT-008).
type crearPlanRequest struct {
	Nombre       string  `json:"nombre" binding:"required,max=80"`
	Precio       float64 `json:"precio" binding:"required,gt=0"`
	DuracionDias int     `json:"duracion_dias" binding:"required,gt=0"`
}

// actualizarPlanRequest es el body esperado por PUT /planes/:id.
type actualizarPlanRequest struct {
	Nombre       string  `json:"nombre" binding:"required,max=80"`
	Precio       float64 `json:"precio" binding:"required,gt=0"`
	DuracionDias int     `json:"duracion_dias" binding:"required,gt=0"`
}

// planResponse es el DTO de respuesta de los 4 endpoints de planes.
type planResponse struct {
	ID           int     `json:"id"`
	Nombre       string  `json:"nombre"`
	Precio       float64 `json:"precio"`
	DuracionDias int     `json:"duracion_dias"`
}

// CrearPlan maneja POST /api/v1/planes.
func (h *PlanHandler) CrearPlan(c *gin.Context) {
	var req crearPlanRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apierr.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "datos inválidos")
		return
	}

	plan, err := h.service.CrearPlan(c.Request.Context(), req.Nombre, req.Precio, req.DuracionDias)
	if err != nil {
		log.Printf("crear plan: %v", err)
		apierr.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "ocurrió un error interno")
		return
	}

	apierr.Success(c, http.StatusCreated, toPlanResponse(plan), 0)
}

// ListarPlanes maneja GET /api/v1/planes. Sin query params — sin paginación
// (NFR-04).
func (h *PlanHandler) ListarPlanes(c *gin.Context) {
	planes, total, err := h.service.ListarPlanes(c.Request.Context())
	if err != nil {
		log.Printf("listar planes: %v", err)
		apierr.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "ocurrió un error interno")
		return
	}

	data := make([]planResponse, 0, len(planes))
	for i := range planes {
		data = append(data, toPlanResponse(&planes[i]))
	}

	apierr.Success(c, http.StatusOK, data, total)
}

// ActualizarPlan maneja PUT /api/v1/planes/:id.
func (h *PlanHandler) ActualizarPlan(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		// threat R-04: un id no parseable como entero nunca llega al service.
		apierr.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "id inválido")
		return
	}

	var req actualizarPlanRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apierr.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "datos inválidos")
		return
	}

	plan, err := h.service.ActualizarPlan(c.Request.Context(), id, req.Nombre, req.Precio, req.DuracionDias)
	if err != nil {
		if errors.Is(err, services.ErrPlanNotFound) {
			apierr.Error(c, http.StatusNotFound, "PLAN_NOT_FOUND", "no existe ningún plan con ese id")
			return
		}
		log.Printf("actualizar plan: %v", err)
		apierr.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "ocurrió un error interno")
		return
	}

	apierr.Success(c, http.StatusOK, toPlanResponse(plan), 0)
}

// EliminarPlan maneja DELETE /api/v1/planes/:id.
func (h *PlanHandler) EliminarPlan(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		apierr.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "id inválido")
		return
	}

	if err := h.service.EliminarPlan(c.Request.Context(), id); err != nil {
		if errors.Is(err, services.ErrPlanNotFound) {
			apierr.Error(c, http.StatusNotFound, "PLAN_NOT_FOUND", "no existe ningún plan con ese id")
			return
		}
		if errors.Is(err, services.ErrPlanTienePagos) {
			// El plan tiene al menos un pago asociado (violación de
			// fk_pagos_plan, ON DELETE RESTRICT — FEAT-010).
			apierr.Error(c, http.StatusConflict, "PLAN_TIENE_PAGOS", "el plan tiene pagos asociados y no puede eliminarse")
			return
		}
		log.Printf("eliminar plan: %v", err)
		apierr.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "ocurrió un error interno")
		return
	}

	apierr.Success(c, http.StatusOK, nil, 0)
}

// toPlanResponse mapea models.Plan al DTO de respuesta.
func toPlanResponse(p *models.Plan) planResponse {
	return planResponse{
		ID:           p.ID,
		Nombre:       p.Nombre,
		Precio:       p.Precio,
		DuracionDias: p.DuracionDias,
	}
}
