# Spec FEAT-001: Socio consulta su propio historial de pagos

| Field | Value |
|-------|-------|
| Ticket | FEAT-001 |
| PRD | docs/daw/prd/prd-FEAT-001.md |
| Tier | FEATURE |
| Date | 2026-08-06 |
| Spec loops | 0 |

## Summary

Se construye el primer slice vertical del backend: esquema de `clientes`/`pagos` en PostgreSQL con
seed idempotente (Bloque 1), repositorios que aíslan y ordenan los pagos por socio (Bloque 2), y un
endpoint HTTP de solo lectura `GET /api/v1/socios/{codigo_acceso}/pagos` (Bloque 3) que resuelve al
socio por su código de acceso y devuelve su historial paginado. Sin autenticación (fuera de alcance
del PRD madre); el aislamiento es puramente por datos. Incorpora las 7 mitigaciones del threat model
(`docs/daw/security/threat-FEAT-001.md`): rate limiting, queries parametrizadas, tope en `page`,
secretos vía variables de entorno, puerto de Postgres solo en localhost, logging con código
enmascarado, y `pgxpool` con `MaxConns` explícito.

## Coverage: PRD → blocks

| Requirement | Covered by |
|---|---|
| FR-01 | Block 3 |
| FR-02 | Block 2 (LIMIT/OFFSET), Block 3 (defaults y clamping) |
| FR-03 | Block 2 (modelo), Block 3 (mapeo a la respuesta) |
| FR-04 | Block 2 (ORDER BY fecha_pago DESC) |
| FR-05 | Block 2 (WHERE cliente_id), Block 3 (resolución de cliente_id vía codigo_acceso) |
| FR-06 | Block 1 |
| NFR-01 | Strategy: Block 1 — `id UUID DEFAULT gen_random_uuid()` en `clientes` y `pagos` |
| NFR-02 | Strategy: Block 1 — `INSERT ... ON CONFLICT (id) DO NOTHING` con UUIDs fijos en el seed, `CREATE TABLE IF NOT EXISTS` |
| NFR-03 | Strategy: Block 1 — `docker-compose.yml` con healthchecks, `docker compose up` levanta DB + API |
| NFR-04 | Strategy: Block 1 — índice compuesto `pagos(cliente_id, fecha_pago DESC)`; Block 3 — tope de `size` (100) y `page` (10 000) que acotan el costo de cada consulta |

## Dependencies between blocks

Block 1 → Block 2 → Block 3 (orden estricto: el esquema debe existir antes de los repositorios, y
los repositorios antes de la capa HTTP que los consume).

## Block 1 — Infraestructura y esquema de datos

**Files**
- `docker-compose.yml` (new) — servicios `db` (postgres:16-alpine) y `api`
- `db/init.sql` (new) — esquema + seed idempotente
- `go.mod`, `go.sum` (new)
- `cmd/api/main.go` (new) — boot mínimo: config → pool de DB → log de éxito/fallo (el router se agrega en el Bloque 3)
- `internal/config/config.go` (new) — lee variables de entorno
- `internal/database/postgres.go` (new) — `NewPool(ctx, dsn string) (*pgxpool.Pool, error)`, `MaxConns` explícito
- `.env.example` (new) — placeholders, nunca valores reales
- `.gitignore` (modified) — agrega `.env`

**Logic**

`docker-compose.yml` define:
- `db`: `postgres:16-alpine`, variables `POSTGRES_USER`/`POSTGRES_PASSWORD`/`POSTGRES_DB` leídas de
  `.env` (nunca hardcodeadas — mitigación #4 del threat model), puerto mapeado como
  `127.0.0.1:5432:5432` (no `5432:5432` — mitigación #5), volumen
  `./db/init.sql:/docker-entrypoint-initdb.d/init.sql:ro`, healthcheck con `pg_isready`.
- `api`: build local (`golang:1.21-alpine`, `go run ./cmd/api`), `depends_on: db` con
  `condition: service_healthy`, variables de entorno desde `.env`.

`db/init.sql`:
- `CREATE EXTENSION IF NOT EXISTS pgcrypto;` (para `gen_random_uuid()`).
- `CREATE TABLE IF NOT EXISTS clientes (...)`, `CREATE TABLE IF NOT EXISTS pagos (...)`.
- Índice `CREATE INDEX IF NOT EXISTS idx_pagos_cliente_fecha ON pagos(cliente_id, fecha_pago DESC);`.
- Seed con UUIDs fijos y `ON CONFLICT (id) DO NOTHING`: socio A (`codigo_acceso='AAA111'`, 2 pagos),
  socio B (`codigo_acceso='BBB222'`, 5 pagos con `fecha_pago` distintas y espaciadas, para poder
  verificar el orden), socio C (`codigo_acceso='CCC333'`, 0 pagos).

`internal/database/postgres.go`: `NewPool` configura `pgxpool.Config.MaxConns` (p. ej. 10 —
mitigación #7 del threat model) y retorna error si el ping inicial falla.

**Data model**

`clientes`:
| Campo | Tipo | Constraints |
|---|---|---|
| id | UUID | PK, DEFAULT gen_random_uuid() |
| nombre | VARCHAR(120) | NOT NULL |
| email | VARCHAR(160) | NOT NULL, UNIQUE |
| telefono | VARCHAR(30) | NOT NULL |
| codigo_acceso | CHAR(6) | NOT NULL, UNIQUE |
| estado | VARCHAR(20) | NOT NULL, DEFAULT 'activo', CHECK IN ('activo','inactivo','moroso') |
| created_at | TIMESTAMPTZ | NOT NULL, DEFAULT now() |

`pagos`:
| Campo | Tipo | Constraints |
|---|---|---|
| id | UUID | PK, DEFAULT gen_random_uuid() |
| cliente_id | UUID | NOT NULL, FK → clientes(id) |
| plan_id | INTEGER | NOT NULL — sin FK: la tabla `planes` no existe en el alcance de este ticket (ver PRD, "Out of Scope") |
| monto | NUMERIC(10,2) | NOT NULL, CHECK (monto > 0) |
| fecha_pago | DATE | NOT NULL |
| metodo_pago | VARCHAR(20) | NOT NULL, CHECK IN ('efectivo','tarjeta','transferencia') |
| fecha_vencimiento | DATE | NOT NULL |
| created_at | TIMESTAMPTZ | NOT NULL, DEFAULT now() |

Índice: `idx_pagos_cliente_fecha ON pagos(cliente_id, fecha_pago DESC)`.

**Input validation**

N/A — este bloque no recibe entrada de usuario (esquema y boot únicamente).

**Error handling**

- `NewPool` retorna `fmt.Errorf("connect to postgres: %w", err)` en vez de hacer panic.
- `cmd/api/main.go`: si `NewPool` falla, loguea el error y sale con `os.Exit(1)` — nunca falla en
  silencio.

**Required tests**
- [ ] `db/init_test.sh` (o test Go equivalente) — corre `init.sql` dos veces contra un Postgres
      descartable y verifica que el conteo de filas en `clientes`/`pagos` sea idéntico en ambas
      corridas — valida AC-07.
- [ ] `internal/database/postgres_test.go::TestNewPool_InvalidDSN` — un DSN inválido retorna error,
      nunca panic — valida el error handling documentado arriba.

**Completion criterion**

`docker compose up -d db` deja Postgres healthy; `clientes` tiene 3 filas y `pagos` tiene 7 tras el
seed; correr `init.sql` una segunda vez deja los mismos conteos; `go test ./internal/database/...`
pasa.

## Block 2 — Repositorios de clientes y pagos

**Files**
- `internal/models/cliente.go` (new)
- `internal/models/pago.go` (new)
- `internal/repository/clientes.go` (new)
- `internal/repository/pagos.go` (new)
- `internal/repository/clientes_test.go` (new)
- `internal/repository/pagos_test.go` (new)

**Logic**

`ClienteRepository.FindByCodigoAcceso(ctx context.Context, codigo string) (*models.Cliente, error)`
ejecuta `SELECT id, nombre, email, telefono, codigo_acceso, estado FROM clientes WHERE
codigo_acceso = $1` (parametrizado — mitigación #2 del threat model); retorna el sentinel
`repository.ErrClienteNotFound` cuando `pgx.ErrNoRows`.

`PagoRepository.ListByClienteID(ctx context.Context, clienteID uuid.UUID, page, size int) ([]models.Pago, int, error)`
ejecuta `SELECT id, monto, fecha_pago, metodo_pago, fecha_vencimiento, plan_id FROM pagos WHERE
cliente_id = $1 ORDER BY fecha_pago DESC LIMIT $2 OFFSET $3` (parametrizado) más
`SELECT COUNT(*) FROM pagos WHERE cliente_id = $1` para `total`. `ctx` se propaga en cada llamada
(convención de `AGENTS.md`), nunca se reemplaza por `context.Background()`.

**API contract**

N/A — este bloque no expone endpoints.

**Data model**

Reutiliza el esquema del Bloque 1. Sin cambios nuevos.

**Input validation**

N/A — recibe `page`/`size` ya normalizados (enteros) y un `uuid.UUID`, no entrada cruda de usuario;
la validación de la entrada cruda ocurre en el Bloque 3.

**Error handling**

- `FindByCodigoAcceso`: `ErrClienteNotFound` (sentinel) en 0 filas; cualquier otro error de DB se
  envuelve como `fmt.Errorf("find cliente by codigo_acceso: %w", err)`.
- `ListByClienteID`: un cliente sin pagos NO es un error — retorna `([]models.Pago{}, 0, nil)`.

**Required tests**
- [ ] `TestFindByCodigoAcceso_Found` — retorna el cliente correcto para un código sembrado — apoya AC-01.
- [ ] `TestFindByCodigoAcceso_NotFound` — retorna `ErrClienteNotFound` para un código desconocido — apoya AC-03.
- [ ] `TestListByClienteID_IsolatesBySocio` — el socio A (seed, 2 pagos) nunca incluye pagos del socio B (seed, 5 pagos) — valida AC-02.
- [ ] `TestListByClienteID_OrderDesc` — los pagos vuelven ordenados por `fecha_pago` descendente — valida AC-06.
- [ ] `TestListByClienteID_Pagination` — `page`/`size` recorta y desplaza correctamente sobre los 5 pagos sembrados del socio B — valida AC-06.
- [ ] `TestListByClienteID_EmptyHistory` — el socio C (seed, 0 pagos) retorna slice vacío y total 0 — valida AC-04.

**Completion criterion**

`go test ./internal/repository/...` pasa contra el Postgres dockerizado del Bloque 1 (con
`docker compose up -d db` corriendo), usando los datos del seed.

## Block 3 — Capa HTTP

**Files**
- `internal/services/pagos.go` (new)
- `internal/handlers/pagos.go` (new)
- `internal/router/router.go` (new)
- `internal/apierr/response.go` (new) — helpers de respuesta/error compartidos
- `internal/middleware/ratelimit.go` (new) — mitigación #1 del threat model
- `internal/middleware/requestlog.go` (new) — mitigación #6 del threat model
- `internal/handlers/pagos_test.go` (new)
- `internal/services/pagos_test.go` (new)
- `cmd/api/main.go` (modified) — conecta config → pool → repos → services → handlers → router →
  middlewares → `http.ListenAndServe`

**Logic**

`PagoService.GetHistorial(ctx, codigoAcceso string, page, size *int) (*HistorialResult, error)`:
1. Normaliza paginación: `page` nulo/≤0 → 1; `size` nulo/≤0 → 20; `size` > 100 → 100 (tope ya
   definido en el PRD); **`page` > 10 000 → 10 000** (tope nuevo, mitigación #3 del threat model,
   acota el costo de `OFFSET` en Postgres).
2. Llama `ClienteRepository.FindByCodigoAcceso`; si `ErrClienteNotFound` → retorna `ErrSocioNotFound`
   (tipado).
3. Llama `PagoRepository.ListByClienteID` y mapea las filas al DTO de respuesta.

`internal/handlers/pagos.go`: handler Gin que parsea `codigo_acceso` (path) y `page`/`size` (query,
`*int`, `nil` si están ausentes o no son numéricos — no numérico se trata igual que ausente, nunca
un 400), llama al service, mapea `ErrSocioNotFound` → 404, cualquier otro error → 500 (logueado
server-side, sin detalle interno en el body de la respuesta).

`internal/middleware/ratelimit.go`: token bucket por IP (`golang.org/x/time/rate`) sobre el grupo
`/api/v1/socios/*/pagos`, 30 req/min por IP; excedido → 429 `RATE_LIMITED`.

`internal/middleware/requestlog.go`: log estructurado por request (timestamp, método, path con
`codigo_acceso` enmascarado a sus últimos 2 caracteres, status, latencia).

**API contract**

- Method + path: `GET /api/v1/socios/{codigo_acceso}/pagos`
- Path param: `codigo_acceso` (string, requerido)
- Query params: `page` (int, opcional, default 1, tope 10 000), `size` (int, opcional, default 20,
  tope 100)
- Request body: ninguno
- Response 200: `{"data": [{"id": "uuid", "monto": number, "fecha_pago": "YYYY-MM-DD", "metodo_pago": "efectivo|tarjeta|transferencia", "fecha_vencimiento": "YYYY-MM-DD", "plan_id": integer}], "total": integer}`
- Response 404: `{"error": {"code": "SOCIO_NOT_FOUND", "message": "..."}}`
- Response 429: `{"error": {"code": "RATE_LIMITED", "message": "..."}}`
- Response 500: `{"error": {"code": "INTERNAL_ERROR", "message": "..."}}`
- Auth: ninguna — fuera de alcance (ver PRD "Out of Scope" y threat model, riesgo aceptado 1)

**Input validation**

- `codigo_acceso`: string no vacío; sin más validación de formato — un código inexistente o
  malformado resuelven ambos a 404 vía el repositorio (sin distinguir, para no filtrar qué códigos
  están "bien formados pero no asignados").
- `page`, `size`: enteros opcionales; ausentes, no numéricos, ≤0, o (`size`) >100 se clampean a los
  valores por defecto/tope documentados arriba — nunca un 400.

**Error handling**

- `ErrSocioNotFound` → 404 `SOCIO_NOT_FOUND`.
- Error de repositorio/DB → 500 `INTERNAL_ERROR`, logueado con el detalle server-side, mensaje
  genérico en la respuesta.
- Rate limit excedido → 429 `RATE_LIMITED`.

**Required tests**
- [ ] `TestGetHistorial_DefaultsPageSize` — `page`/`size` nulos → normaliza a (1, 20); `size=500` →
      clampea a 100; `page=-5` → clampea a 1 — unitario puro, repos mockeados, sin DB — valida AC-05.
- [ ] `TestHandler_ValidSocioWithPagos` — 200, campos correctos, `total` correcto — valida AC-01.
- [ ] `TestHandler_IsolatesBySocio` — end-to-end contra la DB sembrada: la respuesta del socio A
      nunca contiene pagos del socio B — valida AC-02.
- [ ] `TestHandler_UnknownCodigoAcceso` — 404 `SOCIO_NOT_FOUND` — valida AC-03.
- [ ] `TestHandler_EmptyHistory` — socio C (seed) → 200, `data: []`, `total: 0` — valida AC-04.
- [ ] `TestHandler_OrderAndPagination` — socio B (seed, 5 pagos, fechas distintas) con
      `page=2&size=2` → los 2 registros correctos en orden descendente — valida AC-06.
- [ ] `TestHandler_RepositoryFailure_Returns500` — un error mockeado del repositorio se traduce en
      500 `INTERNAL_ERROR` — valida el error handling documentado (F-SPEC-16).
- [ ] `TestRateLimit_BlocksAfterThreshold` — el request N+1 dentro de la ventana desde la misma IP →
      429 `RATE_LIMITED` — valida el error handling documentado (F-SPEC-16).

**Completion criterion**

`go test ./internal/services/... ./internal/handlers/... ./internal/middleware/...` pasa;
`docker compose up -d` (stack completo) + `curl` contra el endpoint corriendo reproduce AC-01 a
AC-06 manualmente.

## New dependencies

- `github.com/jackc/pgx/v5` (+ `pgxpool`): driver/pool de Postgres estándar de facto en Go, con
  soporte nativo de `context.Context` (exigido por la convención de código de `AGENTS.md`) y queries
  parametrizadas nativas. Alternativa considerada: `database/sql` + `lib/pq` — descartada porque
  `lib/pq` está en modo mantenimiento y no trae pool, health checks ni cacheo de prepared statements.
- `github.com/google/uuid`: parseo/validación de UUIDs desde Postgres — la stdlib no tiene un tipo UUID.
- `golang.org/x/time/rate`: rate limiter tipo token-bucket, sub-repositorio oficial de Go (no una
  dependencia de terceros en el sentido de auditoría de seguridad), usado para la mitigación de
  rate limiting.

## Rollback considerations

Esta es la primera migración del proyecto (no hay esquema previo que preservar). Revertir es
trivial: `docker compose down -v` elimina el volumen de Postgres y con él el esquema y el seed
completos; no hay datos reales de producción que perder en este entorno. No se requiere un script
de reversa (`down.sql`) porque no hay un estado anterior al que volver — el "rollback" de este
ticket es, en los hechos, "no levantar el stack".

## Final verification

- `go test ./...` pasa contra el Postgres dockerizado.
- `docker compose up` levanta un stack completo y funcional desde un entorno limpio en menos de
  2 minutos (en línea con el espíritu de AC-38 del PRD madre).
- AC-01 a AC-07 verificados manualmente vía `curl`/`psql` contra el stack levantado.
- Las 7 mitigaciones de `docs/daw/security/threat-FEAT-001.md` están presentes en el diff: rate
  limiting, queries parametrizadas, tope en `page`, secretos vía env vars, puerto de Postgres solo
  en localhost, logging con código enmascarado, `pgxpool.MaxConns` explícito.
