package services

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"

	"github.com/google/uuid"

	"github.com/gymapp/backend/internal/models"
	"github.com/gymapp/backend/internal/repository"
)

// ErrClienteNotFound es el error tipado que expone este paquete cuando el id
// de cliente no existe. Desacopla a los callers (handlers) del sentinel
// interno del repositorio.
var ErrClienteNotFound = errors.New("cliente not found")

// ErrEmailTaken es el error tipado que expone este paquete cuando el email
// ya está en uso por otro cliente (creación o actualización).
var ErrEmailTaken = errors.New("email already taken")

// ErrCodigoAccesoExhausted se retorna cuando CrearCliente agota los
// maxCodigoAccesoAttempts reintentos de generación de codigo_acceso sin
// obtener un valor único (NFR-02). Nunca se traduce a un error de
// validación (400/409) en el handler — es un fallo interno (500), ver threat
// model R-04.
var ErrCodigoAccesoExhausted = errors.New("codigo_acceso generation exhausted retries")

// maxCodigoAccesoAttempts es el tope de reintentos de generación de
// codigo_acceso ante colisión de unicidad (NFR-02).
const maxCodigoAccesoAttempts = 5

// codigoAccesoAlphabet es el alfabeto usado para generar codigo_acceso: 26
// letras mayúsculas + 10 dígitos (36 símbolos).
const codigoAccesoAlphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

// codigoAccesoLength es la longitud fija de un codigo_acceso.
const codigoAccesoLength = 6

// ListClientesResult es el DTO que retorna ListarClientes: la página de
// clientes solicitada más el total de clientes (sin paginar).
type ListClientesResult struct {
	Clientes []models.Cliente
	Total    int
}

// ClienteService orquesta la creación, listado, actualización y consulta de
// clientes sobre el repositorio.
type ClienteService struct {
	repo repository.ClienteRepository
}

// NewClienteService construye un ClienteService a partir de su dependencia.
func NewClienteService(repo repository.ClienteRepository) *ClienteService {
	return &ClienteService{repo: repo}
}

// CrearCliente crea un cliente con un codigo_acceso generado aleatoriamente
// (crypto/rand — es una credencial de acceso self-service, no un identificador
// interno). Ante colisión de unicidad (repository.ErrCodigoAccesoTaken)
// reintenta con un código nuevo, hasta maxCodigoAccesoAttempts veces
// (NFR-02). Un email duplicado no se reintenta: retorna ErrEmailTaken de
// inmediato, ya que un código distinto no resuelve ese conflicto.
func (s *ClienteService) CrearCliente(ctx context.Context, nombre, email, telefono string) (*models.Cliente, error) {
	for attempt := 0; attempt < maxCodigoAccesoAttempts; attempt++ {
		codigo := generateCodigoAcceso()
		cliente, err := s.repo.Create(ctx, nombre, email, telefono, codigo)
		if err == nil {
			return cliente, nil
		}
		if errors.Is(err, repository.ErrCodigoAccesoTaken) {
			continue // reintenta con un código nuevo
		}
		if errors.Is(err, repository.ErrEmailTaken) {
			return nil, ErrEmailTaken // no tiene sentido reintentar
		}
		return nil, fmt.Errorf("crear cliente: %w", err)
	}
	return nil, ErrCodigoAccesoExhausted
}

// ListarClientes normaliza la paginación (reusa normalizePage/normalizeSize
// de pagos.go, mismo paquete) y retorna la página de clientes solicitada
// junto con el total.
func (s *ClienteService) ListarClientes(ctx context.Context, page, size *int) (*ListClientesResult, error) {
	normPage := normalizePage(page)
	normSize := normalizeSize(size)

	clientes, total, err := s.repo.List(ctx, normPage, normSize)
	if err != nil {
		return nil, fmt.Errorf("listar clientes: %w", err)
	}

	return &ListClientesResult{Clientes: clientes, Total: total}, nil
}

// ActualizarCliente actualiza nombre/email/telefono de un cliente existente.
// Traduce repository.ErrClienteNotFound -> ErrClienteNotFound y
// repository.ErrEmailTaken -> ErrEmailTaken; cualquier otro error se
// envuelve y propaga sin traducir.
func (s *ClienteService) ActualizarCliente(ctx context.Context, id uuid.UUID, nombre, email, telefono string) (*models.Cliente, error) {
	cliente, err := s.repo.UpdateDatos(ctx, id, nombre, email, telefono)
	if err != nil {
		if errors.Is(err, repository.ErrClienteNotFound) {
			return nil, ErrClienteNotFound
		}
		if errors.Is(err, repository.ErrEmailTaken) {
			return nil, ErrEmailTaken
		}
		return nil, fmt.Errorf("actualizar cliente: %w", err)
	}
	return cliente, nil
}

// CambiarEstado actualiza el estado de un cliente existente. No valida el
// valor de estado: para cuando llega acá, el binding del handler (Bloque 3)
// ya garantizó que es uno de los 3 valores permitidos — decisión de diseño
// documentada en el spec, no un descuido. Traduce
// repository.ErrClienteNotFound -> ErrClienteNotFound; cualquier otro error
// se envuelve y propaga sin traducir.
func (s *ClienteService) CambiarEstado(ctx context.Context, id uuid.UUID, estado string) (*models.Cliente, error) {
	cliente, err := s.repo.UpdateEstado(ctx, id, estado)
	if err != nil {
		if errors.Is(err, repository.ErrClienteNotFound) {
			return nil, ErrClienteNotFound
		}
		return nil, fmt.Errorf("cambiar estado: %w", err)
	}
	return cliente, nil
}

// ObtenerPerfilSocio resuelve un cliente por su codigo_acceso para el
// self-service de un socio. Traduce repository.ErrClienteNotFound al
// sentinel ya existente ErrSocioNotFound (definido en pagos.go, mismo
// paquete) en vez de introducir un segundo sentinel para el mismo concepto.
func (s *ClienteService) ObtenerPerfilSocio(ctx context.Context, codigoAcceso string) (*models.Cliente, error) {
	cliente, err := s.repo.FindByCodigoAcceso(ctx, codigoAcceso)
	if err != nil {
		if errors.Is(err, repository.ErrClienteNotFound) {
			return nil, ErrSocioNotFound
		}
		return nil, fmt.Errorf("obtener perfil socio: %w", err)
	}
	return cliente, nil
}

// generateCodigoAcceso genera un codigo_acceso de codigoAccesoLength
// caracteres tomados de codigoAccesoAlphabet, usando crypto/rand.Int por
// cada carácter para evitar el sesgo de módulo que introduciría "% len(alphabet)"
// sobre bytes aleatorios crudos.
func generateCodigoAcceso() string {
	alphabetSize := big.NewInt(int64(len(codigoAccesoAlphabet)))
	codigo := make([]byte, codigoAccesoLength)
	for i := range codigo {
		n, err := rand.Int(rand.Reader, alphabetSize)
		if err != nil {
			// crypto/rand.Reader no debería fallar en un entorno normal; un
			// fallback determinista sería peor que un panic acá, ya que
			// devolvería un codigo_acceso predecible/inseguro.
			panic(fmt.Errorf("generate codigo_acceso: %w", err))
		}
		codigo[i] = codigoAccesoAlphabet[n.Int64()]
	}
	return string(codigo)
}
