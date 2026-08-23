# Spec FEAT-010: Backend de pagos administrados

| Field | Value |
|-------|-------|
| Ticket | FEAT-010 |
| PRD | docs/daw/prd/prd-FEAT-010.md |
| Tier | FEATURE |
| Date | 2026-08-23 |
| Spec loops | 1 |

## Summary

Se agrega el CRUD administrado de pagos (`POST/GET/DELETE /api/v1/pagos`) siguiendo el mismo
patrón de 3 capas ya validado en `planes.go` (FEAT-008): repository con sentinels tipados, service
que valida y traduce, handler con DTOs propios. Se cierra la deuda de integridad referencial
dejada por FEAT-008 agregando la FK `pagos.plan_id → planes.id` con `ON DELETE RESTRICT`, lo que
requiere sembrar `planes` (id 1/2 fijos) antes de la migración para no romper el seed existente de
`pagos`. `DELETE /api/v1/planes/:id` gana un nuevo caso: 409 si el plan tiene pagos asociados. El
endpoint de solo lectura del socio (FEAT-001) no se toca.

## Coverage: PRD → blocks

| Requirement | Covered by |
|---|---|
| FR-01 | Block 2, Block 3 |
| FR-02 | Block 1, Block 3 |
| FR-03 | Block 1, Block 3 |
| FR-04 | Block 2, Block 3 |
| FR-05 | Block 2, Block 3 |
| FR-06 | Block 1, Block 3 |
| FR-07 | Block 3 |
| NFR-01 | Strategy: repository con sentinels tipados (`ErrPagoNotFound`, `ErrPlanTienePagos`), service que traduce con `errors.Is`/propagación directa, handler con DTOs propios y envelope `apierr` — mismo patrón que `planes.go` (Block 1-3) |
| NFR-02 | Strategy: `pagos.id` ya es UUID desde el schema original, sin cambios (Block 1) |
| NFR-03 | Strategy: paginación server-side (`page`/`size`, `LIMIT`/`OFFSET` + `COUNT(*)` separado) en `PagoRepository.List`, sin filtrado en memoria (Block 1) |
| NFR-04 | Strategy: migración en `db/init.sql` con seed de `planes` previo a la FK + bloque `DO $$ ... IF NOT EXISTS` para la constraint — ambos idempotentes (Block 1) |
| NFR-05 | Strategy: sin cambios en `go.mod` — todas las librerías (`pgx`, `pgconn`) ya están en uso (todos los bloques) |

## Dependencies between blocks

Block 1 (schema + repository) es prerequisito de Block 2 (los services llaman a los métodos nuevos
del repository) y de Block 3 (los handlers llaman a los services). Block 2 es prerequisito de
Block 3 (los handlers llaman a `RegistrarPago`/`ListarPagos`/`EliminarPago` y dependen de la nueva
firma de `NewPagoService`). Dentro de Block 1, el seed de `planes` debe insertarse antes que el
`ALTER TABLE ADD CONSTRAINT` (la FK valida las filas existentes de `pagos` al crearse). Orden de
ejecución: 1 → 2 → 3.

## Block 1 — Schema y capa de datos

**Files**
- `backend/db/init.sql` (modified)
- `backend/internal/models/pago.go` (modified)
- `backend/internal/repository/pagos.go` (modified)
- `backend/internal/repository/pagos_test.go` (modified)
- `backend/internal/repository/clientes.go` (modified)
- `backend/internal/repository/clientes_test.go` (modified)
- `backend/internal/repository/planes.go` (modified)
- `backend/internal/repository/planes_test.go` (modified)

**Logic**

`db/init.sql`:
- Después de `CREATE TABLE IF NOT EXISTS planes` y antes del seed existente de `pagos`, agrega:
  ```sql
  INSERT INTO planes (id, nombre, precio, duracion_dias)
  VALUES
      (1, 'Mensual', 5000.00, 30),
      (2, 'Trimestral', 12000.00, 90)
  ON CONFLICT (id) DO NOTHING;

  SELECT setval(pg_get_serial_sequence('planes', 'id'), GREATEST((SELECT MAX(id) FROM planes), 1));
  ```
  El `setval` es necesario porque `planes.id` es `SERIAL`: insertar ids explícitos (1, 2) no avanza
  la secuencia interna, y sin este ajuste el próximo `INSERT` sin id explícito (p. ej. desde
  `POST /api/v1/planes`, FEAT-008) intentaría reusar el id 1 y fallaría contra el `PRIMARY KEY`.
- Al final del archivo (después de los seeds de `clientes` y `pagos` ya existentes), agrega:
  ```sql
  DO $$
  BEGIN
      IF NOT EXISTS (
          SELECT 1 FROM pg_constraint WHERE conname = 'fk_pagos_plan'
      ) THEN
          ALTER TABLE pagos
              ADD CONSTRAINT fk_pagos_plan
              FOREIGN KEY (plan_id) REFERENCES planes(id)
              ON DELETE RESTRICT;
      END IF;
  END $$;
  ```
  Postgres no soporta `ADD CONSTRAINT IF NOT EXISTS`; este es el único guard idempotente real
  (verificado — mitigación R3 del threat model). Va al final porque valida las filas ya insertadas
  de `pagos` contra `planes`, que para entonces ya tiene las filas 1/2 sembradas arriba.

`models/pago.go`: agrega `ClienteID uuid.UUID` (json:"cliente_id") al struct `Pago`. El DTO de
respuesta del socio (`handlers/pagos.go:pagoResponse`) no lee este campo, así que el contrato JSON
de `GET /socios/:codigo_acceso/pagos` no cambia (AC-11).

`repository/pagos.go`: agrega a `PagoRepository`:
- `Create(ctx context.Context, pago models.Pago) (*models.Pago, error)` — `INSERT INTO pagos
  (cliente_id, plan_id, monto, fecha_pago, metodo_pago, fecha_vencimiento) VALUES (...) RETURNING
  id, cliente_id, plan_id, monto, fecha_pago, metodo_pago, fecha_vencimiento`.
- `List(ctx context.Context, clienteID *uuid.UUID, page, size int) ([]models.Pago, int, error)` —
  si `clienteID == nil`, sin `WHERE`; si no, `WHERE cliente_id = $1`. Mismo patrón de paginación
  (`LIMIT`/`OFFSET` + `COUNT(*)` separado) que `ListByClienteID`, que **no se modifica** — sigue
  existiendo para el endpoint del socio.
- `Delete(ctx context.Context, id uuid.UUID) error` — `DELETE FROM pagos WHERE id = $1` (sin
  `RETURNING`); si `tag.RowsAffected() == 0`, devuelve el nuevo sentinel `ErrPagoNotFound`.

`repository/clientes.go`: agrega `FindByID(ctx context.Context, id uuid.UUID) (*models.Cliente,
error)` — `SELECT ... WHERE id = $1`; `pgx.ErrNoRows` → `ErrClienteNotFound` (sentinel ya
existente).

`repository/planes.go`: agrega `FindByID(ctx context.Context, id int) (*models.Plan, error)` —
`SELECT ... WHERE id = $1`; `pgx.ErrNoRows` → `ErrPlanNotFound` (ya existente). Modifica `Delete`:
envuelve el `Exec` detectando el error de Postgres — si `errors.As(err, &pgErr)` y `pgErr.Code ==
"23503"` y `pgErr.ConstraintName == "fk_pagos_plan"`, devuelve el nuevo sentinel
`ErrPlanTienePagos` en vez de envolver el error crudo. Replica exactamente el patrón que
`repository/clientes.go` ya usa para `23505` (`ErrCodigoAccesoTaken`/`ErrEmailTaken`) — mitigación
R2 del threat model: el error de Postgres nunca sale del paquete `repository` sin traducir.

**API contract**

No aplica en este bloque — la capa de datos no expone HTTP directamente.

**Data model**

`pagos.plan_id`: agrega `FOREIGN KEY REFERENCES planes(id) ON DELETE RESTRICT` (antes: `INTEGER
NOT NULL` sin FK). `planes`: sin cambios de columnas, solo seed nuevo con ids 1/2 fijos.

**Input validation**

No aplica en este bloque (la validación de input de usuario vive en Block 3, handlers).

**Error handling**

- `ErrPagoNotFound` (nuevo, paquete `repository`): `Delete` sobre un id inexistente.
- `ErrPlanTienePagos` (nuevo, paquete `repository`): `Delete` de un plan con pagos asociados
  (violación de `fk_pagos_plan`, código Postgres `23503`).
- Cualquier otro error de `pgx`/`pgconn` se envuelve con `fmt.Errorf("...: %w", err)`, nunca se
  expone crudo.

**Required tests**

- [ ] `PagoRepository.Create` inserta y devuelve el pago con `id` generado — valida AC-01
- [ ] `PagoRepository.List` sin filtro devuelve todos los pagos paginados — valida AC-02
- [ ] `PagoRepository.List` con `clienteID` devuelve solo los pagos de ese cliente — valida AC-03
- [ ] `PagoRepository.Delete` elimina un pago existente — valida AC-04
- [ ] `PagoRepository.Delete` sobre un id inexistente devuelve `ErrPagoNotFound` — valida AC-07
- [ ] `ClienteRepository.FindByID` devuelve el cliente existente — sad path: `ErrClienteNotFound` si no existe
- [ ] `PlanRepository.FindByID` devuelve el plan existente — sad path: `ErrPlanNotFound` si no existe
- [ ] `PlanRepository.Delete` sobre un plan CON pagos asociados devuelve `ErrPlanTienePagos`, sin eliminar el plan ni los pagos — valida AC-09
- [ ] `PlanRepository.Delete` sobre un plan SIN pagos asociados elimina normalmente (200, sin regresión) — valida AC-10
- [ ] `db/init_test.sh` (o el mecanismo de idempotencia ya existente) sigue pasando tras aplicar `init.sql` dos veces — valida NFR-04

**Completion criterion**

`go test -p 1 ./internal/repository/...` pasa en verde; `db/init_test.sh` confirma que `init.sql`
es idempotente corriéndolo dos veces contra un Postgres limpio, sin errores de constraint.

## Block 2 — Lógica de negocio

**Files**
- `backend/internal/services/pagos.go` (modified)
- `backend/internal/services/pagos_test.go` (modified)
- `backend/internal/services/planes_test.go` (modified)

**Logic**

`services/pagos.go`: `PagoService` gana el campo `planRepo repository.PlanRepository`.
`NewPagoService(clienteRepo repository.ClienteRepository, pagoRepo repository.PagoRepository,
planRepo repository.PlanRepository) *PagoService` (nueva firma, 3 argumentos — rompe los call
sites existentes, ver Block 3). Agrega:

- `RegistrarPago(ctx, clienteID uuid.UUID, planID int, monto float64, fechaPago,
  fechaVencimiento time.Time, metodoPago string) (*models.Pago, error)`: llama a
  `clienteRepo.FindByID(ctx, clienteID)` — si devuelve `ErrClienteNotFound`, lo propaga tal cual
  (el handler decide el código HTTP, ver Block 3, mitigación 3 del threat model: validación
  explícita antes del insert). Llama a `planRepo.FindByID(ctx, planID)` — si devuelve
  `ErrPlanNotFound`, lo propaga igual. Si ambos existen, llama a `pagoRepo.Create`.
- `ListarPagos(ctx, clienteID *uuid.UUID, page, size *int) (*ListarPagosResult, error)`: normaliza
  paginación con el mismo helper (`normalizePage`/`normalizeSize`, defaults ya usados en
  `GetHistorial`), delega a `pagoRepo.List`.
- `EliminarPago(ctx, id uuid.UUID) error`: delega a `pagoRepo.Delete`, propaga `ErrPagoNotFound`
  tal cual.

`services/planes.go`: sin cambios de código — `EliminarPlan` ya propaga cualquier error de
`planRepo.Delete` sin traducirlo, así que `ErrPlanTienePagos` (nuevo sentinel de `repository`)
llega al handler de la misma forma que `ErrPlanNotFound` ya llega hoy. No se agrega un sentinel
duplicado en el paquete `services`.

**API contract**

No aplica en este bloque.

**Input validation**

`RegistrarPago` no revalida tipo/formato (eso ya lo hizo el `binding` de Gin en Block 3) — solo
valida existencia de `clienteID`/`planID` contra la base antes del insert.

**Error handling**

- `ErrClienteNotFound`, `ErrPlanNotFound` (ya existentes en `services`, reexportados/propagados
  desde `repository`): `RegistrarPago` con un cliente o plan inexistente.
- `ErrPagoNotFound` (nuevo en `services`, análogo a `ErrPlanNotFound`): `EliminarPago` sobre un id
  inexistente.
- `ErrPlanTienePagos`: propagado sin traducir desde `repository` en `EliminarPlan`.

**Required tests**

- [ ] `RegistrarPago` con cliente y plan existentes crea el pago — valida AC-01
- [ ] `RegistrarPago` con `clienteID` inexistente devuelve `ErrClienteNotFound`, sin crear el pago — valida AC-05
- [ ] `RegistrarPago` con `planID` inexistente devuelve `ErrPlanNotFound`, sin crear el pago — valida AC-06
- [ ] `ListarPagos` sin filtro devuelve todos los pagos — valida AC-02
- [ ] `ListarPagos` con `clienteID` filtra correctamente — valida AC-03
- [ ] `EliminarPago` existente lo elimina — valida AC-04
- [ ] `EliminarPago` inexistente devuelve `ErrPagoNotFound` — valida AC-07
- [ ] `EliminarPlan` propaga `ErrPlanTienePagos` cuando `planRepo.Delete` lo devuelve, sin traducirlo — valida AC-09

**Completion criterion**

`go test -p 1 ./internal/services/...` pasa en verde; los fakes (`fakeClienteRepo`, `fakePlanRepo`,
`fakePagoRepo`) compilan con los métodos nuevos y son usados por los tests nuevos y existentes sin
romper ninguno.

## Block 3 — HTTP

**Files**
- `backend/internal/handlers/pagos.go` (modified)
- `backend/internal/handlers/pagos_test.go` (modified)
- `backend/internal/handlers/planes.go` (modified)
- `backend/internal/handlers/planes_test.go` (modified)
- `backend/internal/handlers/clientes_test.go` (modified)
- `backend/internal/router/router.go` (modified)
- `backend/cmd/api/main.go` (modified)

**Logic**

`handlers/pagos.go`:
- DTO de request `registrarPagoRequest`: `ClienteID uuid.UUID` (binding:"required"), `PlanID int`
  (binding:"required"), `Monto float64` (binding:"required,gt=0"), `FechaPago string`
  (binding:"required"), `MetodoPago string` (binding:"required,oneof=efectivo tarjeta
  transferencia"), `FechaVencimiento string` (binding:"required") — mismo estilo que
  `crearPlanRequest`.
- DTO de respuesta **separado** `pagoAdminResponse` (incluye `cliente_id`, `plan_id`, `monto`,
  `fecha_pago`, `metodo_pago`, `fecha_vencimiento`, `id`) — **no** reemplaza ni modifica
  `pagoResponse` (usado por `GetHistorial`, que sigue sin `cliente_id`, AC-11).
- `RegistrarPago(c *gin.Context)`: bindea `registrarPagoRequest`, parsea fechas, llama a
  `pagoService.RegistrarPago`. **Excepción de diseño explícita** (mitigación del threat model,
  documentada para que no se pierda en la implementación): si el error es
  `services.ErrClienteNotFound` o `services.ErrPlanNotFound`, responde **400** `VALIDATION_ERROR`
  — no 404 como en el resto del repo — porque AC-05/AC-06 del PRD lo exigen explícitamente: un
  `cliente_id`/`plan_id` inexistente en el body de una creación es un error de validación del
  payload enviado, no "el recurso que quiero editar no existe" (que sí es el caso de un `PUT`/
  `DELETE` por id de path, donde 404 es correcto). Éxito: 201 con el pago creado.
- `ListarPagos(c *gin.Context)`: lee `cliente_id` (query param opcional, parseado a `*uuid.UUID`),
  `page`/`size`, llama a `pagoService.ListarPagos`, responde 200 con `pagoAdminResponse[]` +
  `total`.
- `EliminarPago(c *gin.Context)`: parsea `:id` como UUID (mismo helper que ya usa `clientes.go`
  para ids UUID de path). Si `services.ErrPagoNotFound`, responde 404 `PAGO_NOT_FOUND` (patrón
  estándar, sin excepción). Éxito: 200.

`handlers/planes.go`: el handler de `EliminarPlan` agrega un caso antes del genérico
`INTERNAL_ERROR`: si el error es `repository.ErrPlanTienePagos` (propagado sin traducir desde el
service), responde 409 con código `PLAN_TIENE_PAGOS` y un mensaje indicando que el plan tiene
pagos asociados y no puede eliminarse.

`router/router.go`: agrega dentro del grupo `v1` ya existente:
```go
v1.POST("/pagos", pagoHandler.RegistrarPago)
v1.GET("/pagos", pagoHandler.ListarPagos)
v1.DELETE("/pagos/:id", pagoHandler.EliminarPago)
```

`cmd/api/main.go`: mueve **solo** la línea `planRepo := repository.NewPlanRepository(pool)` para
que quede construida antes de `pagoService` (no reordena `planService`/`planHandler`, que se
construyen donde ya están). Pasa `planRepo` como tercer argumento a
`services.NewPagoService(clienteRepo, pagoRepo, planRepo)`.

**API contract**

| Method + path | Request | Response 2xx | Errores |
|---|---|---|---|
| `POST /api/v1/pagos` | `{cliente_id, plan_id, monto, fecha_pago, metodo_pago, fecha_vencimiento}` | 201 `{data: Pago}` | 400 `VALIDATION_ERROR` (input inválido, o cliente_id/plan_id inexistente) |
| `GET /api/v1/pagos` | query: `cliente_id?`, `page?`, `size?` | 200 `{data: Pago[], total}` | — |
| `DELETE /api/v1/pagos/:id` | — | 200 | 404 `PAGO_NOT_FOUND` |
| `DELETE /api/v1/planes/:id` (modificado) | — | 200 (sin pagos asociados) | 404 `PLAN_NOT_FOUND`, **409 `PLAN_TIENE_PAGOS`** (nuevo) |

Auth: ninguna (riesgo aceptado R1 del threat model, heredado de FEAT-001/006/007/008/009).

**Input validation**

- `cliente_id`, `plan_id`: requeridos, formato UUID/entero respectivamente (binding de Gin).
- `monto`: requerido, `> 0`.
- `metodo_pago`: requerido, uno de `efectivo`/`tarjeta`/`transferencia`.
- `fecha_pago`, `fecha_vencimiento`: requeridas, formato de fecha válido.

**Error handling**

- 400 `VALIDATION_ERROR`: input inválido en `POST /pagos` (binding), **o** `cliente_id`/`plan_id`
  inexistentes (excepción documentada arriba).
- 404 `PAGO_NOT_FOUND`: `DELETE /pagos/:id` sobre un id inexistente.
- 404 `PLAN_NOT_FOUND`: sin cambios (ya existente en `DELETE /planes/:id`).
- 409 `PLAN_TIENE_PAGOS` (nuevo): `DELETE /planes/:id` sobre un plan con pagos asociados.
- Cualquier otro error → 500 `INTERNAL_ERROR` genérico, logueado server-side con `log.Printf`,
  nunca con detalles internos en la respuesta (mismo patrón que el resto de los handlers).

**Required tests**

- [ ] `POST /pagos` con datos válidos devuelve 201 con el pago creado — valida AC-01
- [ ] `GET /pagos` sin filtro devuelve 200 con todos los pagos paginados, incluido `cliente_id` — valida AC-02
- [ ] `GET /pagos?cliente_id=...` devuelve 200 con solo los pagos de ese cliente — valida AC-03
- [ ] `DELETE /pagos/:id` existente devuelve 200 — valida AC-04
- [ ] `POST /pagos` con `cliente_id` inexistente devuelve 400 `VALIDATION_ERROR` (no 404) — valida AC-05
- [ ] `POST /pagos` con `plan_id` inexistente devuelve 400 `VALIDATION_ERROR` (no 404) — valida AC-06
- [ ] `DELETE /pagos/:id` inexistente devuelve 404 `PAGO_NOT_FOUND` — valida AC-07
- [ ] `POST /pagos` con `monto<=0`, `metodo_pago` inválido, o fechas ausentes devuelve 400 `VALIDATION_ERROR` — valida AC-08
- [ ] `DELETE /planes/:id` con pagos asociados devuelve 409 `PLAN_TIENE_PAGOS`, sin eliminar el plan — valida AC-09
- [ ] `DELETE /planes/:id` sin pagos asociados devuelve 200, sin regresión — valida AC-10
- [ ] `GET /socios/:codigo_acceso/pagos` sigue devolviendo el mismo contrato JSON (sin `cliente_id`) — valida AC-11

**Completion criterion**

`go test -p 1 ./internal/handlers/...` y `go test -p 1 ./...` (suite completa) pasan en verde;
`gofmt`/`golangci-lint`/`go vet` sin errores; los 3 endpoints nuevos responden según la tabla de
contrato de arriba, verificado con al menos un test de integración HTTP por caso.

## Final verification

- Los 3 bloques implementados, con sus tests en verde (`go test -p 1 ./...` desde `backend/`).
- `go vet ./...` y `gofmt -l .` sin hallazgos.
- `daw-security-sast` en verde — sin error de Postgres expuesto crudo, sin SQL concatenado.
- Los 11 AC del PRD (AC-01 a AC-11) verificables contra la API corriendo (Docker Compose).
- `db/init_test.sh` (o el mecanismo de idempotencia existente) sigue pasando tras el cambio de
  schema.
- `GET /socios/:codigo_acceso/pagos` (FEAT-001) responde exactamente igual que antes de este
  ticket — sin regresión de contrato.

**Rollback** (si hiciera falta revertir la FK): `ALTER TABLE pagos DROP CONSTRAINT
fk_pagos_plan;` — trivial, sin pérdida de datos (los pagos y planes ya sembrados quedan intactos,
solo se retira la restricción).
