package services

import (
	"context"
	"errors"
	"fmt"

	"github.com/gymapp/backend/internal/models"
	"github.com/gymapp/backend/internal/repository"
)

// ErrPlanNotFound es el error tipado que expone este paquete cuando el id de
// plan no existe. Desacopla a los callers (handlers) del sentinel interno del
// repositorio.
var ErrPlanNotFound = errors.New("plan not found")

// ErrPlanTienePagos es el error tipado que expone este paquete cuando el
// plan no puede eliminarse porque tiene pagos asociados (FK
// pagos.plan_id -> planes.id, ON DELETE RESTRICT — FEAT-010). Desacopla a
// los callers (handlers) del sentinel interno del repositorio, mismo
// criterio que ErrPlanNotFound.
var ErrPlanTienePagos = errors.New("plan tiene pagos asociados")

// PlanService orquesta la creación, listado, actualización y baja de planes
// sobre el repositorio. Sin lógica de negocio adicional: a diferencia de
// ClienteService.CrearCliente (que reintenta la generación de
// codigo_acceso), planes.go no tiene nada que reintentar — no hay generación
// aleatoria ni constraint UNIQUE que pueda colisionar.
type PlanService struct {
	repo repository.PlanRepository
}

// NewPlanService construye un PlanService a partir de su dependencia.
func NewPlanService(repo repository.PlanRepository) *PlanService {
	return &PlanService{repo: repo}
}

// CrearPlan delega directo al repositorio: no hay nada que reintentar (sin
// generación aleatoria, sin constraint UNIQUE sobre `planes`).
func (s *PlanService) CrearPlan(ctx context.Context, nombre string, precio float64, duracionDias int) (*models.Plan, error) {
	plan, err := s.repo.Create(ctx, nombre, precio, duracionDias)
	if err != nil {
		return nil, fmt.Errorf("crear plan: %w", err)
	}
	return plan, nil
}

// ListarPlanes delega directo al repositorio y retorna todos los planes sin
// paginar (NFR-04) junto con el total.
func (s *PlanService) ListarPlanes(ctx context.Context) ([]models.Plan, int, error) {
	planes, total, err := s.repo.List(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("listar planes: %w", err)
	}
	return planes, total, nil
}

// ActualizarPlan actualiza nombre/precio/duracion_dias de un plan existente.
// Traduce repository.ErrPlanNotFound -> ErrPlanNotFound; cualquier otro error
// se envuelve y propaga sin traducir.
func (s *PlanService) ActualizarPlan(ctx context.Context, id int, nombre string, precio float64, duracionDias int) (*models.Plan, error) {
	plan, err := s.repo.Update(ctx, id, nombre, precio, duracionDias)
	if err != nil {
		if errors.Is(err, repository.ErrPlanNotFound) {
			return nil, ErrPlanNotFound
		}
		return nil, fmt.Errorf("actualizar plan: %w", err)
	}
	return plan, nil
}

// EliminarPlan elimina un plan existente. Traduce
// repository.ErrPlanNotFound -> ErrPlanNotFound y
// repository.ErrPlanTienePagos -> ErrPlanTienePagos; cualquier otro error se
// envuelve y propaga sin traducir.
func (s *PlanService) EliminarPlan(ctx context.Context, id int) error {
	err := s.repo.Delete(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrPlanNotFound) {
			return ErrPlanNotFound
		}
		if errors.Is(err, repository.ErrPlanTienePagos) {
			return ErrPlanTienePagos
		}
		return fmt.Errorf("eliminar plan: %w", err)
	}
	return nil
}
