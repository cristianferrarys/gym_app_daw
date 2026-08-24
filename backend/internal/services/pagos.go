// Package services contiene la lógica de negocio que orquesta los
// repositorios. Los handlers nunca hablan con los repositorios
// directamente — siempre a través de este paquete (convención de capas de
// AGENTS.md).
package services

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/gymapp/backend/internal/models"
	"github.com/gymapp/backend/internal/repository"
)

// ErrSocioNotFound es el error tipado que expone este paquete cuando el
// codigo_acceso no corresponde a ningún socio. Desacopla a los callers
// (handlers) del sentinel interno del repositorio.
var ErrSocioNotFound = errors.New("socio not found")

// ErrPagoNotFound es el error tipado que expone este paquete cuando el id de
// pago no existe. Análogo a ErrPlanNotFound en planes.go — desacopla a los
// callers (handlers) del sentinel interno del repositorio.
var ErrPagoNotFound = errors.New("pago not found")

const (
	defaultPage = 1
	defaultSize = 20
	maxSize     = 100
	// maxPage acota el costo del OFFSET en Postgres — mitigación #3 del
	// threat model FEAT-001. Es un tope nuevo introducido en el spec, no
	// está en el PRD.
	maxPage = 10000
)

// HistorialResult es el DTO que retorna GetHistorial: la página de pagos
// solicitada más el total de pagos del socio (sin paginar).
type HistorialResult struct {
	Pagos []models.Pago
	Total int
}

// ListarPagosResult es el DTO que retorna ListarPagos: la página de pagos
// solicitada (administrado, sin filtro obligatorio de cliente) más el total
// (sin paginar) — análogo a HistorialResult, pero para el CRUD administrado
// de FEAT-010.
type ListarPagosResult struct {
	Pagos []models.Pago
	Total int
}

// PagoService orquesta la resolución de un socio por su código de acceso, la
// consulta de su historial de pagos paginado, y el CRUD administrado de
// pagos (FEAT-010).
type PagoService struct {
	clienteRepo repository.ClienteRepository
	pagoRepo    repository.PagoRepository
	planRepo    repository.PlanRepository
}

// NewPagoService construye un PagoService a partir de sus dependencias.
func NewPagoService(clienteRepo repository.ClienteRepository, pagoRepo repository.PagoRepository, planRepo repository.PlanRepository) *PagoService {
	return &PagoService{clienteRepo: clienteRepo, pagoRepo: pagoRepo, planRepo: planRepo}
}

// GetHistorial normaliza la paginación, resuelve al socio por su
// codigo_acceso y retorna su historial de pagos. ctx se propaga en cada
// llamada (convención de AGENTS.md), nunca se reemplaza por
// context.Background().
func (s *PagoService) GetHistorial(ctx context.Context, codigoAcceso string, page, size *int) (*HistorialResult, error) {
	normPage := normalizePage(page)
	normSize := normalizeSize(size)

	cliente, err := s.clienteRepo.FindByCodigoAcceso(ctx, codigoAcceso)
	if err != nil {
		if errors.Is(err, repository.ErrClienteNotFound) {
			return nil, ErrSocioNotFound
		}
		return nil, fmt.Errorf("get historial: resolve cliente: %w", err)
	}

	pagos, total, err := s.pagoRepo.ListByClienteID(ctx, cliente.ID, normPage, normSize)
	if err != nil {
		return nil, fmt.Errorf("get historial: list pagos: %w", err)
	}

	return &HistorialResult{Pagos: pagos, Total: total}, nil
}

// normalizePage aplica los defaults/topes documentados en el spec: nulo o
// <=0 -> 1; > 10 000 -> 10 000.
func normalizePage(page *int) int {
	if page == nil || *page <= 0 {
		return defaultPage
	}
	if *page > maxPage {
		return maxPage
	}
	return *page
}

// normalizeSize aplica los defaults/topes documentados en el spec (y ya en
// el PRD): nulo o <=0 -> 20; > 100 -> 100.
func normalizeSize(size *int) int {
	if size == nil || *size <= 0 {
		return defaultSize
	}
	if *size > maxSize {
		return maxSize
	}
	return *size
}

// RegistrarPago valida que el cliente y el plan referenciados existan y, si
// ambos existen, crea el pago. Traduce
// repository.ErrClienteNotFound/repository.ErrPlanNotFound a
// ErrClienteNotFound/ErrPlanNotFound de este paquete — mismos sentinels que
// ya usan CrearCliente/ActualizarPlan, mismo patrón de dos niveles que
// EliminarPago aplica más abajo para ErrPagoNotFound. El handler (Bloque 3)
// decide el código HTTP: para este endpoint específico, ambos sentinels
// mapean a 400 VALIDATION_ERROR en vez del 404 que usan otros handlers —
// excepción de diseño documentada en el spec (un cliente_id/plan_id
// inexistente en el body de una creación es un error de validación del
// payload, no un 404 de "recurso no encontrado por id de path"). No
// revalida tipo/formato: eso ya lo hizo el binding de Gin.
func (s *PagoService) RegistrarPago(ctx context.Context, clienteID uuid.UUID, planID int, monto float64, fechaPago, fechaVencimiento time.Time, metodoPago string) (*models.Pago, error) {
	if _, err := s.clienteRepo.FindByID(ctx, clienteID); err != nil {
		if errors.Is(err, repository.ErrClienteNotFound) {
			return nil, ErrClienteNotFound
		}
		return nil, fmt.Errorf("registrar pago: resolve cliente: %w", err)
	}

	if _, err := s.planRepo.FindByID(ctx, planID); err != nil {
		if errors.Is(err, repository.ErrPlanNotFound) {
			return nil, ErrPlanNotFound
		}
		return nil, fmt.Errorf("registrar pago: resolve plan: %w", err)
	}

	pago, err := s.pagoRepo.Create(ctx, models.Pago{
		ClienteID:        clienteID,
		PlanID:           planID,
		Monto:            monto,
		FechaPago:        fechaPago,
		MetodoPago:       metodoPago,
		FechaVencimiento: fechaVencimiento,
	})
	if err != nil {
		return nil, fmt.Errorf("registrar pago: %w", err)
	}

	return pago, nil
}

// ListarPagos normaliza la paginación (mismo helper/defaults que
// GetHistorial) y delega a pagoRepo.List. clienteID nil lista todos los
// pagos del gimnasio (uso administrado, FEAT-010); no nil filtra por ese
// cliente.
func (s *PagoService) ListarPagos(ctx context.Context, clienteID *uuid.UUID, page, size *int) (*ListarPagosResult, error) {
	normPage := normalizePage(page)
	normSize := normalizeSize(size)

	pagos, total, err := s.pagoRepo.List(ctx, clienteID, normPage, normSize)
	if err != nil {
		return nil, fmt.Errorf("listar pagos: %w", err)
	}

	return &ListarPagosResult{Pagos: pagos, Total: total}, nil
}

// EliminarPago elimina un pago existente. Traduce
// repository.ErrPagoNotFound -> ErrPagoNotFound; cualquier otro error se
// envuelve y propaga sin traducir — mismo patrón que
// PlanService.EliminarPlan.
func (s *PagoService) EliminarPago(ctx context.Context, id uuid.UUID) error {
	err := s.pagoRepo.Delete(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrPagoNotFound) {
			return ErrPagoNotFound
		}
		return fmt.Errorf("eliminar pago: %w", err)
	}
	return nil
}
