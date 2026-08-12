// Package services contiene la lógica de negocio que orquesta los
// repositorios. Los handlers nunca hablan con los repositorios
// directamente — siempre a través de este paquete (convención de capas de
// AGENTS.md).
package services

import (
	"context"
	"errors"
	"fmt"

	"github.com/gymapp/backend/internal/models"
	"github.com/gymapp/backend/internal/repository"
)

// ErrSocioNotFound es el error tipado que expone este paquete cuando el
// codigo_acceso no corresponde a ningún socio. Desacopla a los callers
// (handlers) del sentinel interno del repositorio.
var ErrSocioNotFound = errors.New("socio not found")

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

// PagoService orquesta la resolución de un socio por su código de acceso y
// la consulta de su historial de pagos paginado.
type PagoService struct {
	clienteRepo repository.ClienteRepository
	pagoRepo    repository.PagoRepository
}

// NewPagoService construye un PagoService a partir de sus dependencias.
func NewPagoService(clienteRepo repository.ClienteRepository, pagoRepo repository.PagoRepository) *PagoService {
	return &PagoService{clienteRepo: clienteRepo, pagoRepo: pagoRepo}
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
