# Spec FEAT-006: Backend — CRUD de clientes

| Field | Value |
|-------|-------|
| Ticket | FEAT-006 |
| PRD | docs/daw/prd/prd-FEAT-006.md |
| Tier | FEATURE |
| Date | 2026-08-12T23:50:10Z |
| Spec loops | 0 |

## Summary

Se extiende `ClienteRepository` (hoy solo `FindByCodigoAcceso`, usado por el flujo de pagos) con 4
métodos nuevos (`Create`, `List`, `UpdateDatos`, `UpdateEstado`), se agrega `ClienteService` en el
mismo paquete que `PagoService` (reutiliza su normalización de paginación), y `ClienteHandler` expone
5 endpoints nuevos bajo `/api/v1`: 4 de administración (`POST/GET/PUT/PATCH /clientes[...]`) y 1
self-service (`GET /socios/:codigo_acceso`). La validación de formato/whitelist de input vive en tags
de `binding` de Gin (sin agregar dependencias — `validator/v10` ya es indirecta de Gin), no en el
service. `router.New` gana un parámetro nuevo; se actualizan sus 5 call sites existentes.

## Coverage: PRD → blocks

| Requirement | Covered by |
|---|---|
| FR-01 (crear cliente, codigo_acceso único, estado activo) | Block 1, 2, 3 |
| FR-02 (listar clientes paginado) | Block 1, 2, 3 |
| FR-03 (actualizar datos de cliente) | Block 1, 2, 3 |
| FR-04 (cambiar estado) | Block 1, 2, 3 |
| FR-05 (socio ve sus propios datos) | Block 2, 3 |
| NFR-01 (listado <1s p95, 10k registros) | Strategy: `List` usa el mismo patrón LIMIT/OFFSET + COUNT ya validado en `PagoRepository.ListByClienteID` (FEAT-001), sin filtro adicional que degrade el plan de consulta |
| NFR-02 (unicidad codigo_acceso, máx. 5 reintentos) | Strategy: retry loop en `ClienteService.CrearCliente` (Block 2), `ErrCodigoAccesoExhausted` → 500 (nunca 400/409, threat model R-04) |
| NFR-03 (formato/longitud de email) | Strategy: tag `binding:"required,email,max=160"` en el DTO de request (Block 3), vía `validator/v10` (ya indirecta de Gin) |

## Dependencies between blocks

Block 1 (repository) → Block 2 (service, consume el repositorio extendido) → Block 3 (handlers +
router + main, consume el service). Estrictamente secuencial: Block 2 no compila sin los métodos de
Block 1; Block 3 no compila sin `ClienteService` de Block 2.

## Decisiones de diseño (contexto para CODE)

- **Validación de input en tags de `binding`, no en el service.** `required`/`max=N`/`email`/
  `oneof=activo inactivo moroso` en los DTOs de request (Block 3) es validación de forma/formato —
  capa de transporte, no lógica de negocio (confirmado en PLAN por `daw-arch-auditor`: no viola la
  regla de "business logic in transport layer" de AGENTS.md, que apunta a queries/transformaciones,
  no a shape-validation). Por esto `ClienteService.CambiarEstado` **no** tiene un
  `ErrEstadoInvalido`: por el momento en que un `estado` llega al service, Gin ya garantizó que es
  uno de los 3 valores válidos — mismo criterio que `PagoService` ya aplica (confía en que
  page/size llegan normalizados). **Decisión consciente, no implícita**: si `CambiarEstado` se
  invocara alguna vez fuera de HTTP, no hay defensa en profundidad en el service — aceptado para
  este ticket porque no hay otro caller hoy ni planeado.
- **`GetPerfil` usa un DTO de respuesta propio (`perfilSocioResponse`), nunca serializa
  `models.Cliente` directo.** `models.Cliente` incluye `ID` (`json:"id"`); AC-09 exige que la
  respuesta self-service exponga únicamente `nombre, email, telefono, estado, codigo_acceso` — sin
  `id`. Mismo criterio que `pagoResponse` en `internal/handlers/pagos.go` ya aplica ("no acoplar el
  contrato HTTP al modelo de dominio"), acá con más peso porque hay un campo que debe **excluirse**,
  no solo desacoplarse.
- **Tabla explícita sentinel → HTTP status** (evita que cada endpoint invente su propio mapeo):

  | Endpoint | Sentinel | HTTP | Code |
  |---|---|---|---|
  | `POST /clientes` | `services.ErrEmailTaken` | 409 | `EMAIL_DUPLICADO` |
  | `POST /clientes` | `services.ErrCodigoAccesoExhausted` | 500 | `INTERNAL_ERROR` (nunca 400/409 — NFR-02, threat R-04: no se expone como error de validación) |
  | `PUT /clientes/:id` | `services.ErrClienteNotFound` | 404 | `CLIENTE_NOT_FOUND` |
  | `PUT /clientes/:id` | `services.ErrEmailTaken` | 409 | `EMAIL_DUPLICADO` |
  | `PATCH /clientes/:id/estado` | `services.ErrClienteNotFound` | 404 | `CLIENTE_NOT_FOUND` |
  | `GET /socios/:codigo_acceso` | `services.ErrSocioNotFound` | 404 | `SOCIO_NOT_FOUND` (reusa el mismo sentinel y code que `GetHistorial`, FEAT-001) |
  | Cualquier endpoint | binding falla o `:id` no parsea como UUID | 400 | `VALIDATION_ERROR` |
  | Cualquier endpoint | cualquier otro error | 500 | `INTERNAL_ERROR` (mensaje genérico, detalle real solo en `log.Printf`, mismo patrón que `GetHistorial`) |

- **`:id` de path se valida como UUID antes de tocar el service** (`uuid.Parse`) — un id no
  parseable responde 400 `VALIDATION_ERROR` sin llegar a `ClienteService` ni al repositorio (threat
  model R-05).
- **`codigo_acceso` se genera con `crypto/rand`** (no `math/rand`) — es un identificador que actúa
  como credencial de acceso self-service (confirmado como elección correcta en PLAN por
  `daw-arch-auditor`), alfabeto `ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789` (36 caracteres), longitud 6.
- **Los dos `fakeClienteRepo` duplicados (uno en `services_test`, otro en `handlers_test`) NO se
  consolidan en este ticket.** Es deuda técnica reconocida explícitamente (no silenciosa): el
  patrón ya existía para 1 método antes de este ticket; después de este ticket la interfaz tiene 5
  métodos replicados en 2 archivos. Si el costo de mantenimiento sigue subiendo en próximos tickets
  de CRUD (planes, pagos, ejercicios, rutinas seguirán el mismo patrón), vale evaluar un
  test-double compartido — decisión para un ticket futuro, no este.
- **Todo error no-sentinel en el repositorio se envuelve con `fmt.Errorf("...: %w", err)`**, igual
  que `FindByCodigoAcceso`/`ListByClienteID` — ningún método nuevo debe dejar pasar un error de pgx
  sin envolver.
- **Los tests de escritura en `internal/repository/clientes_test.go` son el primer precedente de
  este patrón en el repo** (hasta ahora todos los tests de repository/handlers son de solo lectura
  contra el seed). Cada test que escribe (`Create`, `UpdateDatos`, `UpdateEstado`) debe crear su
  propia fila en el setup y borrarla con `t.Cleanup` — nunca tocar `AAA111`/`BBB222`/`CCC333` (Regla
  #0 de `.daw/rules/testing.instructions.md`). No hay un helper existente que copiar; este bloque lo
  establece.

## Block 1 — Repository

**Files**
- `internal/repository/clientes.go` (modified) — extiende `ClienteRepository` + `pgClienteRepository`.
- `internal/repository/clientes_test.go` (modified, ya existe) — agrega tests de los 4 métodos nuevos.
- `internal/services/pagos_test.go` (modified) — agrega los 4 métodos nuevos a `fakeClienteRepo`
  (paquete `services_test`) como stubs configurables, requerido para que el paquete siga
  compilando (Go exige satisfacción completa de la interfaz).
- `internal/handlers/pagos_test.go` (modified) — mismo motivo, para el `fakeClienteRepo` del
  paquete `handlers_test`.

**Logic**

`internal/repository/clientes.go`:
```go
var ErrCodigoAccesoTaken = errors.New("codigo_acceso already taken")
var ErrEmailTaken = errors.New("email already taken")

type ClienteRepository interface {
    FindByCodigoAcceso(ctx context.Context, codigo string) (*models.Cliente, error)
    Create(ctx context.Context, nombre, email, telefono, codigoAcceso string) (*models.Cliente, error)
    List(ctx context.Context, page, size int) ([]models.Cliente, int, error)
    UpdateDatos(ctx context.Context, id uuid.UUID, nombre, email, telefono string) (*models.Cliente, error)
    UpdateEstado(ctx context.Context, id uuid.UUID, estado string) (*models.Cliente, error)
}
```
- `Create`: un único `INSERT ... RETURNING id, nombre, email, telefono, codigo_acceso, estado`
  (estado siempre `'activo'` literal en la query, no viene del caller). Si falla con
  `pgconn.PgError.Code == "23505"`: `ConstraintName == "clientes_codigo_acceso_key"` →
  `ErrCodigoAccesoTaken`; `ConstraintName == "clientes_email_key"` → `ErrEmailTaken`. Cualquier otro
  error: `fmt.Errorf("create cliente: %w", err)`. Sin reintento acá — es responsabilidad del service
  (Block 2).
- `List`: mismo patrón que `PagoRepository.ListByClienteID` (`internal/repository/pagos.go`) pero
  sin `WHERE`: `SELECT ... FROM clientes ORDER BY nombre ASC LIMIT $1 OFFSET $2` +
  `SELECT COUNT(*) FROM clientes`. `page`/`size` llegan ya normalizados por el caller (igual que
  `ListByClienteID`) — acá no se valida ni se clampea nada.
- `UpdateDatos`: `UPDATE clientes SET nombre=$1, email=$2, telefono=$3 WHERE id=$4 RETURNING ...`.
  `pgx.ErrNoRows` → `ErrClienteNotFound` (sentinel ya existente). `23505` en `clientes_email_key` →
  `ErrEmailTaken`.
- `UpdateEstado`: `UPDATE clientes SET estado=$1 WHERE id=$2 RETURNING ...`. `pgx.ErrNoRows` →
  `ErrClienteNotFound`. Sin manejo de unicidad (estado no es único).

`internal/services/pagos_test.go` y `internal/handlers/pagos_test.go` — extender cada
`fakeClienteRepo` con campos configurables y stubs, ej.:
```go
type fakeClienteRepo struct {
    cliente *models.Cliente
    err     error
    // nuevos, para los métodos agregados en este bloque:
    createFn       func(ctx context.Context, nombre, email, telefono, codigo string) (*models.Cliente, error)
    listClientes   []models.Cliente
    listTotal      int
    listErr        error
    updateDatosFn  func(ctx context.Context, id uuid.UUID, nombre, email, telefono string) (*models.Cliente, error)
    updateEstadoFn func(ctx context.Context, id uuid.UUID, estado string) (*models.Cliente, error)
}
func (f *fakeClienteRepo) Create(ctx context.Context, nombre, email, telefono, codigo string) (*models.Cliente, error) {
    if f.createFn != nil { return f.createFn(ctx, nombre, email, telefono, codigo) }
    return nil, nil
}
// List/UpdateDatos/UpdateEstado análogos: devuelven los campos fijos o delegan a la func si está seteada.
```
El patrón `func`-opcional (en vez de solo campos fijos) es necesario porque Block 2 va a testear el
retry de `CrearCliente`, que necesita que `Create` devuelva distinto en cada llamada sucesiva — un
campo fijo no alcanza.

**Error handling**
- Todo error de pgx que no sea `pgx.ErrNoRows` ni `23505` en las dos columnas únicas se envuelve con
  `fmt.Errorf("<operación>: %w", err)` y se propaga — el caller (service) lo trata como error
  genérico → 500.

**Required tests**
- [ ] `Create` con datos válidos retorna el cliente creado con estado `"activo"` y el
  `codigo_acceso` pasado por el caller — valida AC-01 (parcial: la generación/reintento la valida
  Block 2).
- [ ] `Create` con un email ya sembrado (`socio.a@example.com`) retorna `ErrEmailTaken` — valida
  AC-02.
- [ ] `Create` con un `codigo_acceso` ya sembrado (`"AAA111"`) retorna `ErrCodigoAccesoTaken`.
- [ ] `List` con page=1/size=2 sobre los 3 clientes sembrados + 1 creado en el test (total 4)
  retorna 2 filas y total=4 — valida AC-03/AC-04 (parcial).
- [ ] `UpdateDatos` sobre un cliente creado en el test actualiza nombre/email/teléfono y los
  retorna — valida AC-05.
- [ ] `UpdateDatos` con un id inexistente (`uuid.New()`) retorna `ErrClienteNotFound` — valida AC-06.
- [ ] `UpdateDatos` con un email ya usado por otro cliente retorna `ErrEmailTaken`.
- [ ] `UpdateEstado` sobre un cliente creado en el test, para cada uno de `activo`/`inactivo`/
  `moroso`, actualiza y retorna el estado — valida AC-07.
- [ ] `UpdateEstado` con un id inexistente retorna `ErrClienteNotFound`.
- [ ] Cada test de escritura registra su fila creada y la borra en `t.Cleanup` (verificación
  estructural del propio test, no un caso de negocio).

**Completion criterion**
`go test ./internal/repository/... ./internal/services/... ./internal/handlers/...` compila y pasa
(los dos últimos paquetes solo por los stubs agregados de `fakeClienteRepo`, sin tests nuevos
propios todavía — esos son Block 2/3); ningún test de escritura deja filas huérfanas en la tabla
`clientes` tras correr la suite completa dos veces seguidas.

## Block 2 — Service

**Files**
- `internal/services/clientes.go` (new).
- `internal/services/clientes_test.go` (new).

**Logic**

```go
var (
    ErrClienteNotFound       = errors.New("cliente not found")
    ErrEmailTaken             = errors.New("email already taken")
    ErrCodigoAccesoExhausted = errors.New("codigo_acceso generation exhausted retries")
)

const maxCodigoAccesoAttempts = 5 // NFR-02
const codigoAccesoAlphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
const codigoAccesoLength = 6

type ClienteService struct {
    repo repository.ClienteRepository
}

func NewClienteService(repo repository.ClienteRepository) *ClienteService { ... }

func (s *ClienteService) CrearCliente(ctx context.Context, nombre, email, telefono string) (*models.Cliente, error) {
    for attempt := 0; attempt < maxCodigoAccesoAttempts; attempt++ {
        codigo := generateCodigoAcceso() // crypto/rand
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

func (s *ClienteService) ListarClientes(ctx context.Context, page, size *int) (*ListClientesResult, error) {
    // reusa normalizePage/normalizeSize/defaultPage/defaultSize/maxSize de pagos.go (mismo paquete)
    normPage := normalizePage(page)
    normSize := normalizeSize(size)
    clientes, total, err := s.repo.List(ctx, normPage, normSize)
    if err != nil { return nil, fmt.Errorf("listar clientes: %w", err) }
    return &ListClientesResult{Clientes: clientes, Total: total}, nil
}

func (s *ClienteService) ActualizarCliente(ctx context.Context, id uuid.UUID, nombre, email, telefono string) (*models.Cliente, error) {
    cliente, err := s.repo.UpdateDatos(ctx, id, nombre, email, telefono)
    if err != nil {
        if errors.Is(err, repository.ErrClienteNotFound) { return nil, ErrClienteNotFound }
        if errors.Is(err, repository.ErrEmailTaken) { return nil, ErrEmailTaken }
        return nil, fmt.Errorf("actualizar cliente: %w", err)
    }
    return cliente, nil
}

func (s *ClienteService) CambiarEstado(ctx context.Context, id uuid.UUID, estado string) (*models.Cliente, error) {
    // Sin validar `estado` acá — ya llega garantizado por el binding del handler (ver spec, Decisiones de diseño).
    cliente, err := s.repo.UpdateEstado(ctx, id, estado)
    if err != nil {
        if errors.Is(err, repository.ErrClienteNotFound) { return nil, ErrClienteNotFound }
        return nil, fmt.Errorf("cambiar estado: %w", err)
    }
    return cliente, nil
}

func (s *ClienteService) ObtenerPerfilSocio(ctx context.Context, codigoAcceso string) (*models.Cliente, error) {
    cliente, err := s.repo.FindByCodigoAcceso(ctx, codigoAcceso)
    if err != nil {
        if errors.Is(err, repository.ErrClienteNotFound) { return nil, ErrSocioNotFound } // reusa el sentinel de pagos.go
        return nil, fmt.Errorf("obtener perfil socio: %w", err)
    }
    return cliente, nil
}
```

`generateCodigoAcceso()` usa `crypto/rand.Int(rand.Reader, big.NewInt(int64(len(codigoAccesoAlphabet))))`
por cada uno de los 6 caracteres — sin sesgo de módulo (a diferencia de `% len(alphabet)` sobre bytes
crudos, que sí lo tendría).

**Error handling**
- `repo.Create`/`UpdateDatos`/`UpdateEstado`/`List`/`FindByCodigoAcceso` — cualquier error que no sea
  uno de los sentinels documentados arriba se envuelve con `fmt.Errorf("<operación>: %w", err)` y se
  propaga sin traducir (el handler lo trata como 500 genérico).
- `CrearCliente` agotando los 5 intentos → `ErrCodigoAccesoExhausted`, nunca silencioso, nunca
  reintentado indefinidamente.

**Required tests**
- [ ] `CrearCliente` exitoso al primer intento retorna el cliente — valida AC-01.
- [ ] `CrearCliente` con `repo.Create` devolviendo `ErrCodigoAccesoTaken` en los primeros 2 intentos
  y éxito en el 3ro, retorna el cliente y `Create` fue invocado exactamente 3 veces con 3 códigos
  distintos — valida AC-12/NFR-02.
- [ ] `CrearCliente` con `repo.Create` devolviendo `ErrCodigoAccesoTaken` los 5 intentos retorna
  `ErrCodigoAccesoExhausted` y `Create` fue invocado exactamente 5 veces (nunca una 6ta) — valida
  NFR-02.
- [ ] `CrearCliente` con `repo.Create` devolviendo `ErrEmailTaken` en el primer intento retorna
  `ErrEmailTaken` de inmediato, `Create` invocado exactamente 1 vez (sin reintentar) — valida AC-02.
- [ ] `ListarClientes` sin page/size normaliza a (1, 20) antes de llamar a `repo.List` — mismo
  patrón tabla-driven que `TestGetHistorial_DefaultsPageSize` — valida AC-04.
- [ ] `ActualizarCliente` con `repo.UpdateDatos` devolviendo `repository.ErrClienteNotFound` traduce
  a `services.ErrClienteNotFound` — valida AC-06.
- [ ] `ActualizarCliente` con `repo.UpdateDatos` devolviendo `repository.ErrEmailTaken` traduce a
  `services.ErrEmailTaken`.
- [ ] `CambiarEstado` con `repo.UpdateEstado` devolviendo `repository.ErrClienteNotFound` traduce a
  `services.ErrClienteNotFound`.
- [ ] `ObtenerPerfilSocio` con `repo.FindByCodigoAcceso` devolviendo `repository.ErrClienteNotFound`
  traduce a `services.ErrSocioNotFound` (el mismo sentinel que `PagoService.GetHistorial` ya usa) —
  valida AC-10.
- [ ] `ObtenerPerfilSocio` exitoso retorna el cliente correcto — valida AC-09, AC-11 (aislamiento:
  se verifica con dos llamadas, una por cada `codigo_acceso` de dos clientes fake distintos,
  confirmando que cada una retorna solo su propio fake, nunca el del otro).
- [ ] Cada uno de `CrearCliente`/`ActualizarCliente`/`CambiarEstado`/`ObtenerPerfilSocio`, con el
  fake retornando un error genérico (no un sentinel conocido), propaga un error no-nil que NO
  satisface `errors.Is` contra ninguno de los sentinels del paquete — cubre el "cualquier otro
  error se envuelve y propaga" documentado en "Error handling" de este bloque (F-SPEC-16).

**Completion criterion**
`go test ./internal/services/...` pasa; el retry de `CrearCliente` es verificable contando
invocaciones al fake, no solo el resultado final.

## Block 3 — HTTP

**Files**
- `internal/handlers/clientes.go` (new).
- `internal/handlers/clientes_test.go` (new).
- `internal/router/router.go` (modified).
- `cmd/api/main.go` (modified).

**Logic**

`internal/handlers/clientes.go`:
```go
type ClienteHandler struct {
    service *services.ClienteService
}
func NewClienteHandler(service *services.ClienteService) *ClienteHandler { ... }

type crearClienteRequest struct {
    Nombre   string `json:"nombre" binding:"required,max=120"`
    Email    string `json:"email" binding:"required,email,max=160"`
    Telefono string `json:"telefono" binding:"required,max=30"`
}
type actualizarClienteRequest struct {
    Nombre   string `json:"nombre" binding:"required,max=120"`
    Email    string `json:"email" binding:"required,email,max=160"`
    Telefono string `json:"telefono" binding:"required,max=30"`
}
type cambiarEstadoRequest struct {
    Estado string `json:"estado" binding:"required,oneof=activo inactivo moroso"`
}

// clienteResponse: DTO de admin — SÍ incluye id (lo necesita el frontend para PUT/PATCH por id).
type clienteResponse struct {
    ID           string `json:"id"`
    Nombre       string `json:"nombre"`
    Email        string `json:"email"`
    Telefono     string `json:"telefono"`
    CodigoAcceso string `json:"codigo_acceso"`
    Estado       string `json:"estado"`
}

// perfilSocioResponse: DTO self-service — NUNCA incluye id (AC-09).
type perfilSocioResponse struct {
    Nombre       string `json:"nombre"`
    Email        string `json:"email"`
    Telefono     string `json:"telefono"`
    CodigoAcceso string `json:"codigo_acceso"`
    Estado       string `json:"estado"`
}
```

- `CrearCliente` (POST `/clientes`): `ShouldBindJSON(&req)` → binding falla → 400
  `VALIDATION_ERROR`. Éxito → `service.CrearCliente(...)`. `ErrEmailTaken` → 409
  `EMAIL_DUPLICADO`. `ErrCodigoAccesoExhausted` → 500 `INTERNAL_ERROR` (log interno con detalle,
  nunca 400/409 — NFR-02). Otro error → 500 `INTERNAL_ERROR`. Éxito → 201 con `clienteResponse`.
- `ListarClientes` (GET `/clientes`): reusa `parseOptionalInt` (ya en el paquete, `pagos.go`) para
  `page`/`size`. `service.ListarClientes(...)` → 200 con `[]clienteResponse` + total (envelope de
  `apierr.Success`).
- `ActualizarCliente` (PUT `/clientes/:id`): `uuid.Parse(c.Param("id"))` falla → 400
  `VALIDATION_ERROR` (threat R-05), antes de tocar el service. `ShouldBindJSON` falla → 400
  `VALIDATION_ERROR`. `ErrClienteNotFound` → 404 `CLIENTE_NOT_FOUND`. `ErrEmailTaken` → 409
  `EMAIL_DUPLICADO`. Éxito → 200 con `clienteResponse`.
- `CambiarEstado` (PATCH `/clientes/:id/estado`): mismo parseo de `:id`. `ShouldBindJSON` falla
  (incluye `estado` fuera del `oneof`) → 400 `VALIDATION_ERROR` (cubre AC-08). `ErrClienteNotFound`
  → 404 `CLIENTE_NOT_FOUND`. Éxito → 200 con `clienteResponse`.
- `GetPerfil` (GET `/socios/:codigo_acceso`): mismo shape que `PagoHandler.GetHistorial`.
  `ErrSocioNotFound` → 404 `SOCIO_NOT_FOUND`. Éxito → 200 con `perfilSocioResponse` (sin `id`).

`internal/router/router.go`:
```go
func New(
    pagoHandler *handlers.PagoHandler,
    clienteHandler *handlers.ClienteHandler,
    rateLimiter gin.HandlerFunc,
    corsMiddleware gin.HandlerFunc,
) *gin.Engine {
    // ... igual que hoy ...
    v1 := engine.Group("/api/v1")
    v1.Use(middleware.RequestLog())
    v1.Use(rateLimiter)
    {
        v1.GET("/socios/:codigo_acceso/pagos", pagoHandler.GetHistorial)
        v1.GET("/socios/:codigo_acceso", clienteHandler.GetPerfil)
        v1.POST("/clientes", clienteHandler.CrearCliente)
        v1.GET("/clientes", clienteHandler.ListarClientes)
        v1.PUT("/clientes/:id", clienteHandler.ActualizarCliente)
        v1.PATCH("/clientes/:id/estado", clienteHandler.CambiarEstado)
    }
    return engine
}
```

`cmd/api/main.go`: agrega, tras la construcción de `pagoHandler`:
```go
clienteService := services.NewClienteService(clienteRepo) // reusa el clienteRepo ya instanciado
clienteHandler := handlers.NewClienteHandler(clienteService)
```
y actualiza la llamada a `router.New(pagoHandler, clienteHandler, rateLimiter, corsMiddleware)`.

**Actualizar los 4 call sites restantes de `router.New`** en `internal/handlers/pagos_test.go`
(líneas 102, 116, 293, 319 al momento de este spec) — cada uno debe construir un `clienteHandler`
mínimo (puede ser sobre un `fakeClienteRepo` vacío, ya que esos tests ejercitan `PagoHandler`, no
`ClienteHandler`) y pasarlo como segundo argumento.

**API contract**

| Método + path | Request | Response 2xx | Errores |
|---|---|---|---|
| `POST /api/v1/clientes` | `{nombre, email, telefono}` (todos requeridos, ver binding) | 201 `clienteResponse` | 400, 409, 500 |
| `GET /api/v1/clientes?page=&size=` | query opcional | 200 `{data: [clienteResponse], total: N}` | 500 |
| `PUT /api/v1/clientes/:id` | `{nombre, email, telefono}` | 200 `clienteResponse` | 400, 404, 409, 500 |
| `PATCH /api/v1/clientes/:id/estado` | `{estado}` (uno de activo/inactivo/moroso) | 200 `clienteResponse` | 400, 404, 500 |
| `GET /api/v1/socios/:codigo_acceso` | — | 200 `perfilSocioResponse` | 404, 500 |

Auth: ninguna (heredado del alcance del proyecto — ver threat model, riesgo aceptado).

**Input validation**

Ver tags de `binding` arriba. `max=120`/`max=160`/`max=30` reflejan `VARCHAR(120)`/`VARCHAR(160)`/
`VARCHAR(30)` de `db/init.sql`. `email` usa el validador de formato de `validator/v10`. `oneof` es
la whitelist literal de `estado`.

**Error handling**

Ver la tabla sentinel → HTTP status en "Decisiones de diseño". Todo error no mapeado explícitamente
→ 500 `INTERNAL_ERROR`, mensaje genérico, detalle real solo en `log.Printf` (mismo patrón que
`GetHistorial`, nunca se filtra al cliente HTTP).

**Required tests**
- [ ] `POST /clientes` con datos válidos → 201, `codigo_acceso` de 6 caracteres, `estado: "activo"`
  — valida AC-01. Test de integración contra Postgres real; borra la fila creada en `t.Cleanup`.
- [ ] `POST /clientes` con email ya sembrado (`socio.a@example.com`) → 409 `EMAIL_DUPLICADO` —
  valida AC-02.
- [ ] `POST /clientes` con `nombre` vacío o `email` con formato inválido → 400 `VALIDATION_ERROR` —
  cubre NFR-03 y el binding `required`.
- [ ] `GET /clientes?page=1&size=2` sobre el seed (3 clientes) + 2 creados en el test (5 total) →
  200, 2 filas, `total: 5` — valida AC-03.
- [ ] `GET /clientes` sin `page`/`size` → usa defaults (1, 20) — valida AC-04.
- [ ] `PUT /clientes/:id` sobre un cliente creado en el test, con email nuevo válido → 200, email
  actualizado — valida AC-05.
- [ ] `PUT /clientes/:id` con un `id` que es un UUID válido pero no existe → 404
  `CLIENTE_NOT_FOUND` — valida AC-06.
- [ ] `PUT /clientes/:id` con un `id` que NO es un UUID válido (ej. `"abc"`) → 400
  `VALIDATION_ERROR` — valida threat R-05.
- [ ] `PATCH /clientes/:id/estado` con `{"estado": "moroso"}` sobre un cliente creado en el test →
  200, estado actualizado — valida AC-07.
- [ ] `PATCH /clientes/:id/estado` con `{"estado": "jubilado"}` (no está en el whitelist) → 400
  `VALIDATION_ERROR` — valida AC-08.
- [ ] `GET /socios/AAA111` (seed) → 200, `perfilSocioResponse` sin campo `id` en el JSON — valida
  AC-09.
- [ ] `GET /socios/ZZZ999` (no existe) → 404 `SOCIO_NOT_FOUND` — valida AC-10.
- [ ] `GET /socios/AAA111` y `GET /socios/BBB222` en el mismo test devuelven cada uno solo sus
  propios datos (nombres distintos, sin cruce) — valida AC-11.
- [ ] Los 4 call sites de `router.New` actualizados en `pagos_test.go` siguen compilando y sus
  tests existentes (`TestHandler_RepositoryFailure_Returns500`,
  `TestRateLimit_BlocksAfterThreshold`, y los 2 restantes) siguen pasando sin modificar sus
  aserciones — regresión cero sobre `PagoHandler`.
- [ ] Un error inesperado del service (no sentinel) en al menos uno de los 5 endpoints nuevos (ej.
  `POST /clientes` con un `ClienteService` construido sobre un fake que retorna un error genérico)
  → 500 `INTERNAL_ERROR` con mensaje genérico, sin filtrar el detalle interno en el body — mismo
  patrón que `TestHandler_RepositoryFailure_Returns500` (FEAT-001) — cubre el "cualquier otro
  error" documentado en "Error handling" de este bloque (F-SPEC-16).

**Completion criterion**
`go build ./...` sin errores; `go test ./...` (suite completa del backend) pasa; los 5 endpoints
nuevos responden según la tabla de contrato API; ningún test deja filas huérfanas en `clientes`
tras dos corridas consecutivas de la suite completa.

## Final verification

- Las 12 AC del PRD (`docs/daw/prd/prd-FEAT-006.md`) quedan cubiertas por al menos un test de los 3
  bloques.
- `go vet ./...` y `gofmt -l .` sin salida.
- `golangci-lint run` (si está disponible) sin errores nuevos.
- SAST (`daw-security-sast`) sin hallazgos abiertos relacionados a R-01 a R-05 del threat model.
- `router.New` y sus 5 call sites (incluido `main.go`) compilan con la firma nueva.
