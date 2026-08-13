package handlers

import (
	"errors"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/gymapp/backend/internal/apierr"
	"github.com/gymapp/backend/internal/models"
	"github.com/gymapp/backend/internal/services"
)

// ClienteHandler expone el CRUD de administración de clientes y el
// self-service de perfil de socio vía HTTP.
type ClienteHandler struct {
	service *services.ClienteService
}

// NewClienteHandler construye un ClienteHandler a partir del service del que
// depende.
func NewClienteHandler(service *services.ClienteService) *ClienteHandler {
	return &ClienteHandler{service: service}
}

// crearClienteRequest es el body esperado por POST /clientes. Los tags de
// binding reflejan las columnas de db/init.sql (VARCHAR(120)/VARCHAR(160)/
// VARCHAR(30)) — validación de forma/formato en la capa de transporte, no
// lógica de negocio (ver "Decisiones de diseño" del spec).
type crearClienteRequest struct {
	Nombre   string `json:"nombre" binding:"required,max=120"`
	Email    string `json:"email" binding:"required,email,max=160"`
	Telefono string `json:"telefono" binding:"required,max=30"`
}

// actualizarClienteRequest es el body esperado por PUT /clientes/:id.
type actualizarClienteRequest struct {
	Nombre   string `json:"nombre" binding:"required,max=120"`
	Email    string `json:"email" binding:"required,email,max=160"`
	Telefono string `json:"telefono" binding:"required,max=30"`
}

// cambiarEstadoRequest es el body esperado por PATCH /clientes/:id/estado.
// El tag oneof es la whitelist literal de estado (AC-08): cuando el binding
// falla, Gin ya responde el 400 — el service no necesita validar esto de
// nuevo (ver "Decisiones de diseño" del spec).
type cambiarEstadoRequest struct {
	Estado string `json:"estado" binding:"required,oneof=activo inactivo moroso"`
}

// clienteResponse es el DTO de administración: SÍ incluye id, porque el
// frontend lo necesita para los PUT/PATCH subsiguientes por id.
type clienteResponse struct {
	ID           string `json:"id"`
	Nombre       string `json:"nombre"`
	Email        string `json:"email"`
	Telefono     string `json:"telefono"`
	CodigoAcceso string `json:"codigo_acceso"`
	Estado       string `json:"estado"`
}

// perfilSocioResponse es el DTO self-service: NUNCA incluye id (AC-09) — un
// socio no necesita ni debe recibir el identificador interno de su propio
// registro.
type perfilSocioResponse struct {
	Nombre       string `json:"nombre"`
	Email        string `json:"email"`
	Telefono     string `json:"telefono"`
	CodigoAcceso string `json:"codigo_acceso"`
	Estado       string `json:"estado"`
}

// CrearCliente maneja POST /api/v1/clientes.
func (h *ClienteHandler) CrearCliente(c *gin.Context) {
	var req crearClienteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apierr.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "datos inválidos")
		return
	}

	cliente, err := h.service.CrearCliente(c.Request.Context(), req.Nombre, req.Email, req.Telefono)
	if err != nil {
		if errors.Is(err, services.ErrEmailTaken) {
			apierr.Error(c, http.StatusConflict, "EMAIL_DUPLICADO", "el email ya está en uso por otro cliente")
			return
		}
		if errors.Is(err, services.ErrCodigoAccesoExhausted) {
			// NFR-02: nunca se expone como error de validación (400/409) —
			// es un fallo interno de generación, el detalle real solo va al
			// log.
			log.Printf("crear cliente: %v", err)
			apierr.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "ocurrió un error interno")
			return
		}
		log.Printf("crear cliente: %v", err)
		apierr.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "ocurrió un error interno")
		return
	}

	apierr.Success(c, http.StatusCreated, toClienteResponse(cliente), 0)
}

// ListarClientes maneja GET /api/v1/clientes.
func (h *ClienteHandler) ListarClientes(c *gin.Context) {
	page := parseOptionalInt(c.Query("page"))
	size := parseOptionalInt(c.Query("size"))

	result, err := h.service.ListarClientes(c.Request.Context(), page, size)
	if err != nil {
		log.Printf("listar clientes: %v", err)
		apierr.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "ocurrió un error interno")
		return
	}

	data := make([]clienteResponse, 0, len(result.Clientes))
	for i := range result.Clientes {
		data = append(data, toClienteResponse(&result.Clientes[i]))
	}

	apierr.Success(c, http.StatusOK, data, result.Total)
}

// ActualizarCliente maneja PUT /api/v1/clientes/:id.
func (h *ClienteHandler) ActualizarCliente(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		// threat R-05: un id no parseable como UUID nunca llega al service.
		apierr.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "id inválido")
		return
	}

	var req actualizarClienteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apierr.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "datos inválidos")
		return
	}

	cliente, err := h.service.ActualizarCliente(c.Request.Context(), id, req.Nombre, req.Email, req.Telefono)
	if err != nil {
		if errors.Is(err, services.ErrClienteNotFound) {
			apierr.Error(c, http.StatusNotFound, "CLIENTE_NOT_FOUND", "no existe ningún cliente con ese id")
			return
		}
		if errors.Is(err, services.ErrEmailTaken) {
			apierr.Error(c, http.StatusConflict, "EMAIL_DUPLICADO", "el email ya está en uso por otro cliente")
			return
		}
		log.Printf("actualizar cliente: %v", err)
		apierr.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "ocurrió un error interno")
		return
	}

	apierr.Success(c, http.StatusOK, toClienteResponse(cliente), 0)
}

// CambiarEstado maneja PATCH /api/v1/clientes/:id/estado.
func (h *ClienteHandler) CambiarEstado(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		apierr.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "id inválido")
		return
	}

	var req cambiarEstadoRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		// Cubre AC-08: un estado fuera del whitelist "activo inactivo
		// moroso" falla el binding (oneof) y llega acá.
		apierr.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "estado inválido")
		return
	}

	cliente, err := h.service.CambiarEstado(c.Request.Context(), id, req.Estado)
	if err != nil {
		if errors.Is(err, services.ErrClienteNotFound) {
			apierr.Error(c, http.StatusNotFound, "CLIENTE_NOT_FOUND", "no existe ningún cliente con ese id")
			return
		}
		log.Printf("cambiar estado cliente: %v", err)
		apierr.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "ocurrió un error interno")
		return
	}

	apierr.Success(c, http.StatusOK, toClienteResponse(cliente), 0)
}

// GetPerfil maneja GET /api/v1/socios/:codigo_acceso — mismo shape de manejo
// de errores que PagoHandler.GetHistorial.
func (h *ClienteHandler) GetPerfil(c *gin.Context) {
	codigoAcceso := c.Param("codigo_acceso")

	cliente, err := h.service.ObtenerPerfilSocio(c.Request.Context(), codigoAcceso)
	if err != nil {
		if errors.Is(err, services.ErrSocioNotFound) {
			apierr.Error(c, http.StatusNotFound, "SOCIO_NOT_FOUND", "no existe ningún socio con ese código de acceso")
			return
		}
		log.Printf("get perfil socio: %v", err)
		apierr.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "ocurrió un error interno")
		return
	}

	apierr.Success(c, http.StatusOK, perfilSocioResponse{
		Nombre:       cliente.Nombre,
		Email:        cliente.Email,
		Telefono:     cliente.Telefono,
		CodigoAcceso: cliente.CodigoAcceso,
		Estado:       cliente.Estado,
	}, 0)
}

// toClienteResponse mapea models.Cliente al DTO de administración
// (clienteResponse), que sí incluye id.
func toClienteResponse(c *models.Cliente) clienteResponse {
	return clienteResponse{
		ID:           c.ID.String(),
		Nombre:       c.Nombre,
		Email:        c.Email,
		Telefono:     c.Telefono,
		CodigoAcceso: c.CodigoAcceso,
		Estado:       c.Estado,
	}
}
