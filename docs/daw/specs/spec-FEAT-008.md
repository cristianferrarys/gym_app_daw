# Spec FEAT-008: Backend — CRUD de planes de membresía

| Field | Value |
|-------|-------|
| Ticket | FEAT-008 |
| PRD | docs/daw/prd/prd-FEAT-008.md |
| Tier | FEATURE |
| Date | 2026-08-19T22:30:00Z |
| Spec loops | 0 |

## Summary

Se agrega la tabla `planes` (PK `SERIAL`, no UUID — RNF-02 del PRD maestro solo aplica a `clientes`
y `pagos`) a `db/init.sql`, y se replica el patrón de 3 capas ya establecido por `clientes`
(FEAT-006): `PlanRepository` sobre `pgxpool`, `PlanService` que traduce sus sentinels, y
`PlanHandler` con 4 endpoints nuevos bajo `/api/v1` (`POST/GET /planes`, `PUT/DELETE /planes/:id`).
`GET /planes` no pagina (NFR-04: volumen bajo esperado). `router.New` gana un parámetro nuevo; se
actualizan sus 8 call sites existentes (1 en `main.go`, 7 en tests de `clientes`/`pagos` que pasan
`nil` porque no ejercitan rutas de planes).

## Coverage: PRD → blocks

| Requirement | Covered by |
|---|---|
| FR-01 (crear plan) | Block 1, 2, 3 |
| FR-02 (listar todos los planes) | Block 1, 2, 3 |
| FR-03 (actualizar plan) | Block 1, 2, 3 |
| FR-04 (eliminar plan) | Block 1, 2, 3 |
| NFR-01 (precio > 0) | Strategy: `CHECK (precio > 0)` en DB (Block 1) + `binding:"required,gt=0"` en el DTO de request (Block 3) |
| NFR-02 (duración en días > 0) | Strategy: `CHECK (duracion_dias > 0)` en DB (Block 1) + `binding:"required,gt=0"` en el DTO de request (Block 3) |
| NFR-03 (nombre no vacío, máx. 80) | Strategy: `binding:"required,max=80"` en el DTO de request (Block 3), mismo criterio que `nombre` de clientes (FEAT-006) |
| NFR-04 (listado <1s p95, volumen bajo) | Strategy: `List` sin `LIMIT`/`OFFSET` — una sola query `SELECT ... FROM planes ORDER BY nombre ASC`, sin el costo de paginación que sí necesita `clientes` a mayor volumen |

## Dependencies between blocks

Block 1 (schema + repository) → Block 2 (service, consume el repositorio) → Block 3 (handlers +
router + main, consume el service). Estrictamente secuencial: Block 2 no compila sin
`PlanRepository` de Block 1; Block 3 no compila sin `PlanService` de Block 2.

## Decisiones de diseño (contexto para CODE)

- **PK `SERIAL` (entero), no UUID.** RNF-02 del PRD maestro (`docs/daw/prd/PRD.md`) dice
  textualmente "en las tablas `clientes` y `pagos`" — `planes` no está incluida. Además,
  `pagos.plan_id` ya es `INTEGER` desde FEAT-001 (sin FK, comentario explícito dejando constancia).
  Usar `SERIAL` en `planes.id` deja ambos tipos alineados para cuando un futuro ticket agregue la FK.
  Confirmado por `daw-arch-auditor` en PLAN.
- **Sin `UNIQUE` sobre `nombre`.** Ningún AC del PRD exige unicidad de nombre de plan (a diferencia
  del `email` de clientes). `PlanRepository.Create`/`Update` no necesitan capturar una
  `unique_violation` de Postgres sobre esa columna — solo sobre ninguna, de hecho: `planes` no tiene
  ninguna constraint `UNIQUE` en este ticket.
- **Sin seed de `planes` en `init.sql`.** El PRD no lo pide. `init_test.sh` (Block 1) valida que el
  conteo de filas de `planes` se mantenga estable entre las dos corridas (0 y 0) — prueba que el
  `CREATE TABLE IF NOT EXISTS` no falla en la segunda aplicación, no que haya datos.
  ver RNF-05 del PRD maestro.
- **`GET /planes` no pagina.** RF-12 pide literalmente "listar todos los planes"; NFR-04 documenta
  la razón (volumen bajo, decenas de planes, no miles) — a diferencia de RNF-07 del PRD maestro, que
  solo exige paginación explícitamente para el listado de **clientes**. Confirmado por
  `daw-arch-auditor` como defendible por escrito, no una omisión silenciosa.
- **`id` de path parseado con `strconv.Atoi`, no `uuid.Parse`.** Mismo criterio de defensa que
  `clientes` (threat model R-05 de FEAT-006, ahora R-04 de este ticket): un id no parseable responde
  400 `VALIDATION_ERROR` antes de llegar al service.
- **Los 7 call sites existentes de `router.New` en `clientes_test.go`/`pagos_test.go` pasan `nil`
  como `planHandler`.** Ninguno de esos tests ejercita rutas `/planes`; un `*handlers.PlanHandler`
  nil nunca se deferencia porque sus métodos no se invocan en esos tests. Evita construir un
  `PlanService`/`PlanRepository` completo (real o fake) para tests que no lo necesitan.
- **Tabla explícita sentinel → HTTP status:**

  | Endpoint | Sentinel | HTTP | Code |
  |---|---|---|---|
  | `PUT /planes/:id` | `services.ErrPlanNotFound` | 404 | `PLAN_NOT_FOUND` |
  | `DELETE /planes/:id` | `services.ErrPlanNotFound` | 404 | `PLAN_NOT_FOUND` |
  | cualquiera | (binding fallido: `precio`/`duracion_dias` ≤ 0, `nombre` vacío/>80, `id` no numérico) | 400 | `VALIDATION_ERROR` |
  | cualquiera | error interno no traducido | 500 | `INTERNAL_ERROR` |

## Block 1 — Schema + modelo + repository

**Files**
- `backend/db/init.sql` (modified) — agrega la tabla `planes`.
- `backend/db/init_test.sh` (modified) — agrega el chequeo de idempotencia de `planes`.
- `backend/internal/models/plan.go` (new) — struct `Plan`.
- `backend/internal/repository/planes.go` (new) — interfaz `PlanRepository` + `pgPlanRepository`.
- `backend/internal/repository/planes_test.go` (new) — tests de integración contra Postgres
  dockerizado.

**Logic**

`db/init.sql` agrega, después de la tabla `pagos` (sin modificarla):

```sql
CREATE TABLE IF NOT EXISTS planes (
    id             SERIAL PRIMARY KEY,
    nombre         VARCHAR(80) NOT NULL,
    precio         NUMERIC(10, 2) NOT NULL CHECK (precio > 0),
    duracion_dias  INTEGER NOT NULL CHECK (duracion_dias > 0),
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);
```

`db/init_test.sh` agrega, junto a los conteos existentes de `clientes`/`pagos`:
- `count_rows planes` después de cada corrida de `run_sql`.
- Assert de que el conteo de `planes` no cambia entre la corrida 1 y 2 (mismo criterio que
  `CLIENTES_1`/`CLIENTES_2`), sin assert de valor absoluto (no hay seed, se espera 0 en ambas).

`internal/models/plan.go`:

```go
type Plan struct {
    ID           int     `json:"id"`
    Nombre       string  `json:"nombre"`
    Precio       float64 `json:"precio"`
    DuracionDias int     `json:"duracion_dias"`
}
```

`internal/repository/planes.go`, mismo patrón que `clientes.go` (FEAT-006):

```go
var ErrPlanNotFound = errors.New("plan not found")

type PlanRepository interface {
    Create(ctx context.Context, nombre string, precio float64, duracionDias int) (*models.Plan, error)
    List(ctx context.Context) ([]models.Plan, int, error)
    Update(ctx context.Context, id int, nombre string, precio float64, duracionDias int) (*models.Plan, error)
    Delete(ctx context.Context, id int) error
}
```

- `Create`: `INSERT ... RETURNING id, nombre, precio, duracion_dias`. Sin manejo de
  `unique_violation` (no hay constraint `UNIQUE` en `planes`).
- `List`: una sola query `SELECT id, nombre, precio, duracion_dias FROM planes ORDER BY nombre ASC`
  (sin `LIMIT`/`OFFSET`) + `SELECT COUNT(*) FROM planes` para el total — mismo shape de dos queries
  que `ClienteRepository.List`, pero sin paginar.
- `Update`: `UPDATE ... WHERE id = $4 RETURNING ...`; `pgx.ErrNoRows` → `ErrPlanNotFound`.
- `Delete`: `DELETE FROM planes WHERE id = $1`; se verifica `CommandTag.RowsAffected() == 0` →
  `ErrPlanNotFound` (no hay `RETURNING` en un `DELETE` sin `RETURNING`, así que no se puede usar
  `pgx.ErrNoRows` — a diferencia de `Update`).

**API contract**

No aplica en este bloque (repository, no HTTP).

**Data model**

- Tabla `planes`: `id SERIAL PK`, `nombre VARCHAR(80) NOT NULL`, `precio NUMERIC(10,2) NOT NULL CHECK (precio > 0)`, `duracion_dias INTEGER NOT NULL CHECK (duracion_dias > 0)`, `created_at TIMESTAMPTZ NOT NULL DEFAULT now()`. Sin FK, sin `UNIQUE`, sin índices adicionales (volumen bajo, NFR-04).

**Input validation**

No aplica en este bloque (la validación de forma vive en el DTO del handler, Block 3).

**Error handling**

- `pgx.ErrNoRows` en `Update` → `ErrPlanNotFound` (envuelto, `fmt.Errorf("... : %w", err)` para
  cualquier otro error de DB).
- `RowsAffected() == 0` en `Delete` → `ErrPlanNotFound`.

**Required tests**

- [ ] `TestPlanRepository_Create_Success` — valida AC-01.
- [ ] `TestPlanRepository_Create_PrecioInvalido` — precio 0 o negativo, el `CHECK` de DB rechaza el
      insert (valida que la constraint existe, más allá del binding del handler) — apoya AC-02.
- [ ] `TestPlanRepository_Create_DuracionInvalida` — duracion_dias 0 o negativa, mismo criterio —
      apoya AC-03.
- [ ] `TestPlanRepository_List_ConPlanes` — valida AC-04.
- [ ] `TestPlanRepository_List_Vacio` — valida AC-05.
- [ ] `TestPlanRepository_Update_Success` — valida AC-06.
- [ ] `TestPlanRepository_Update_NotFound` — valida AC-07.
- [ ] `TestPlanRepository_Delete_Success` — valida AC-08.
- [ ] `TestPlanRepository_Delete_NotFound` — valida AC-09.

**Completion criterion**

`go test ./internal/repository/...` pasa incluyendo los tests nuevos de `planes`; `./db/init_test.sh`
pasa incluyendo el chequeo de `planes`.

## Block 2 — Service

**Files**
- `backend/internal/services/planes.go` (new) — `PlanService`.
- `backend/internal/services/planes_test.go` (new) — tests con `fakePlanRepo` privado.

**Logic**

```go
var ErrPlanNotFound = errors.New("plan not found")

type PlanService struct {
    repo repository.PlanRepository
}

func NewPlanService(repo repository.PlanRepository) *PlanService
func (s *PlanService) CrearPlan(ctx context.Context, nombre string, precio float64, duracionDias int) (*models.Plan, error)
func (s *PlanService) ListarPlanes(ctx context.Context) ([]models.Plan, int, error)
func (s *PlanService) ActualizarPlan(ctx context.Context, id int, nombre string, precio float64, duracionDias int) (*models.Plan, error)
func (s *PlanService) EliminarPlan(ctx context.Context, id int) error
```

Cada método delega directo al repositorio y traduce `repository.ErrPlanNotFound` →
`services.ErrPlanNotFound` (mismo patrón que `ClienteService.ActualizarCliente`/`CambiarEstado`).
Sin lógica de negocio adicional: a diferencia de `ClienteService.CrearCliente` (que reintenta la
generación de `codigo_acceso`), `CrearPlan` no tiene nada que reintentar — no hay generación
aleatoria ni constraint `UNIQUE` que pueda colisionar.

**API contract**

No aplica en este bloque (service, no HTTP).

**Data model**

No aplica en este bloque.

**Input validation**

No aplica en este bloque (delega en el binding del handler, Block 3).

**Error handling**

- `repository.ErrPlanNotFound` → `services.ErrPlanNotFound` en `ActualizarPlan` y `EliminarPlan`.
- Cualquier otro error del repositorio se envuelve (`fmt.Errorf("... : %w", err)`) y se propaga sin
  traducir.

**Required tests**

- [ ] `TestPlanService_CrearPlan_Success` — delega correctamente al repo.
- [ ] `TestPlanService_ListarPlanes_Success` — delega correctamente al repo.
- [ ] `TestPlanService_ActualizarPlan_Success`
- [ ] `TestPlanService_ActualizarPlan_NotFound` — traduce el sentinel.
- [ ] `TestPlanService_EliminarPlan_Success`
- [ ] `TestPlanService_EliminarPlan_NotFound` — traduce el sentinel.

**Completion criterion**

`go test ./internal/services/...` pasa incluyendo los tests nuevos de `planes`.

## Block 3 — Handlers + router + main

**Files**
- `backend/internal/handlers/planes.go` (new) — `PlanHandler`.
- `backend/internal/handlers/planes_test.go` (new) — tests con `fakePlanRepo` privado (paquete
  `handlers`, independiente del de `services`).
- `backend/internal/router/router.go` (modified) — nuevo parámetro `planHandler`.
- `backend/cmd/api/main.go` (modified) — wiring de `planRepo → planService → planHandler`.
- `backend/internal/handlers/clientes_test.go` (modified) — 3 call sites de `router.New` pasan
  `nil` como `planHandler`.
- `backend/internal/handlers/pagos_test.go` (modified) — 4 call sites de `router.New` pasan `nil`
  como `planHandler`.

**Logic**

`internal/handlers/planes.go`, mismo patrón que `clientes.go`:

```go
type PlanHandler struct {
    service *services.PlanService
}

func NewPlanHandler(service *services.PlanService) *PlanHandler

func (h *PlanHandler) CrearPlan(c *gin.Context)      // POST /planes
func (h *PlanHandler) ListarPlanes(c *gin.Context)   // GET /planes
func (h *PlanHandler) ActualizarPlan(c *gin.Context) // PUT /planes/:id
func (h *PlanHandler) EliminarPlan(c *gin.Context)   // DELETE /planes/:id
```

DTOs de request:

```go
type crearPlanRequest struct {
    Nombre       string  `json:"nombre" binding:"required,max=80"`
    Precio       float64 `json:"precio" binding:"required,gt=0"`
    DuracionDias int     `json:"duracion_dias" binding:"required,gt=0"`
}

type actualizarPlanRequest struct {
    Nombre       string  `json:"nombre" binding:"required,max=80"`
    Precio       float64 `json:"precio" binding:"required,gt=0"`
    DuracionDias int     `json:"duracion_dias" binding:"required,gt=0"`
}
```

DTO de respuesta:

```go
type planResponse struct {
    ID           int     `json:"id"`
    Nombre       string  `json:"nombre"`
    Precio       float64 `json:"precio"`
    DuracionDias int     `json:"duracion_dias"`
}
```

`ActualizarPlan`/`EliminarPlan` parsean `c.Param("id")` con `strconv.Atoi` **antes** de invocar al
service — un id no numérico responde 400 `VALIDATION_ERROR` sin llegar a la capa de datos (mismo
criterio que `uuid.Parse` en `clientes`, R-04 del threat model de este ticket).

`internal/router/router.go`: `New(...)` gana el parámetro `planHandler *handlers.PlanHandler` (se
agrega después de `clienteHandler`, antes de `rateLimiter`) y registra:

```go
v1.POST("/planes", planHandler.CrearPlan)
v1.GET("/planes", planHandler.ListarPlanes)
v1.PUT("/planes/:id", planHandler.ActualizarPlan)
v1.DELETE("/planes/:id", planHandler.EliminarPlan)
```

`cmd/api/main.go`: agrega `planRepo := repository.NewPlanRepository(pool)`,
`planService := services.NewPlanService(planRepo)`,
`planHandler := handlers.NewPlanHandler(planService)`, y pasa `planHandler` a `router.New(...)`.

`clientes_test.go`/`pagos_test.go`: sus 7 call sites de `router.New(...)` agregan `nil` en la
posición del nuevo parámetro — ninguno de esos tests ejercita rutas `/planes`.

**API contract**

- `POST /api/v1/planes` — Request: `{nombre: string, precio: number, duracion_dias: int}`. Response
  201: `{data: {id, nombre, precio, duracion_dias}, total: 0}`. Errores: 400 `VALIDATION_ERROR`.
  Auth: ninguna (riesgo aceptado R-01/R-02, threat model).
- `GET /api/v1/planes` — Sin query params (sin paginación, NFR-04). Response 200:
  `{data: [{id, nombre, precio, duracion_dias}, ...], total: N}`. Auth: ninguna.
- `PUT /api/v1/planes/:id` — Request: igual que `POST`. Response 200: igual que `POST`. Errores: 400
  `VALIDATION_ERROR` (body o id inválidos), 404 `PLAN_NOT_FOUND`. Auth: ninguna.
- `DELETE /api/v1/planes/:id` — Sin body. Response 200: `{data: null, total: 0}`. Errores: 400
  `VALIDATION_ERROR` (id inválido), 404 `PLAN_NOT_FOUND`. Auth: ninguna.

**Data model**

No aplica en este bloque (ya cubierto en Block 1).

**Input validation**

- `nombre`: requerido, máximo 80 caracteres (NFR-03).
- `precio`: requerido, mayor a 0 (NFR-01).
- `duracion_dias`: requerido, entero mayor a 0 (NFR-02).
- `id` de path: debe parsear como entero (`strconv.Atoi`).

**Error handling**

- Binding fallido (`ShouldBindJSON`) → 400 `VALIDATION_ERROR`.
- `id` no parseable → 400 `VALIDATION_ERROR`, antes de invocar al service.
- `services.ErrPlanNotFound` → 404 `PLAN_NOT_FOUND`.
- Cualquier otro error → se loguea (`log.Printf`) y 500 `INTERNAL_ERROR` (nunca se expone el detalle
  interno en el body, mismo criterio que `clientes`/`pagos`).

**Required tests**

- [ ] `TestPlanHandler_CrearPlan_Success` — 201, valida AC-01.
- [ ] `TestPlanHandler_CrearPlan_PrecioInvalido` — 400, valida AC-02.
- [ ] `TestPlanHandler_CrearPlan_DuracionInvalida` — 400, valida AC-03.
- [ ] `TestPlanHandler_ListarPlanes_ConPlanes` — 200, valida AC-04.
- [ ] `TestPlanHandler_ListarPlanes_Vacio` — 200 con lista vacía, valida AC-05.
- [ ] `TestPlanHandler_ActualizarPlan_Success` — 200, valida AC-06.
- [ ] `TestPlanHandler_ActualizarPlan_NotFound` — 404, valida AC-07.
- [ ] `TestPlanHandler_ActualizarPlan_IDInvalido` — 400, id no numérico.
- [ ] `TestPlanHandler_EliminarPlan_Success` — 200, valida AC-08.
- [ ] `TestPlanHandler_EliminarPlan_NotFound` — 404, valida AC-09.
- [ ] `TestPlanHandler_EliminarPlan_IDInvalido` — 400, id no numérico.
- [ ] `TestPlanHandler_RepositoryFailure_Returns500` — mismo patrón que el test homónimo de
      `clientes`/`pagos`.

**Completion criterion**

`go test -p 1 ./...` pasa completo (incluyendo `clientes_test.go`/`pagos_test.go` recompilados con
la nueva firma de `router.New`); `gofmt -l` y `golangci-lint run` sin hallazgos sobre los archivos
tocados; el binario `cmd/api` compila.

## Final verification

- Los 4 endpoints de `planes` responden según el contrato documentado, verificado por los tests de
  Block 3.
- `db/init_test.sh` pasa, confirmando que `init.sql` sigue siendo idempotente con la tabla `planes`
  agregada (RNF-05).
- Ningún archivo de `clientes`/`pagos` cambia su comportamiento — solo los call sites de
  `router.New` se actualizan mecánicamente para compilar.
- `go vet ./...` y `gofmt -l .` sin hallazgos.
