# Threat Model FEAT-010: Backend de pagos administrados

| Field | Value |
|-------|-------|
| Ticket | FEAT-010 |
| Date | 2026-08-23 |
| Scope | `backend/db/init.sql` (FK nueva + seed de planes), `internal/repository/{pagos,clientes,planes}.go`, `internal/services/{pagos,planes}.go`, `internal/handlers/{pagos,planes}.go`, `internal/router/router.go`, `cmd/api/main.go` |

## Componentes y superficies de ataque

| Componente | Superficie |
|---|---|
| `POST /api/v1/pagos` (nuevo) | Entrada de usuario directa: `cliente_id`, `plan_id`, `monto`, `fecha_pago`, `metodo_pago`, `fecha_vencimiento` |
| `GET /api/v1/pagos` (nuevo) | Lectura masiva de datos financieros de todos los clientes, con filtro opcional `cliente_id` |
| `DELETE /api/v1/pagos/:id` (nuevo) | Eliminación de un registro financiero por `id` (UUID de la URL, no tipeado por el usuario en el flujo previsto) |
| `repository/planes.go:Delete` (modificado) | Traduce la violación de la FK nueva (`pgconn.PgError` 23503) a un sentinel tipado — primer punto del repo que traduce este código de error |
| `db/init.sql` (modificado) | Migración de schema: agrega FK `fk_pagos_plan ON DELETE RESTRICT` + seed de `planes` (id 1/2 fijos) requerido para que el seed existente de `pagos` no rompa el bootstrap |

## Límites de confianza (trust boundaries)

- **TB1 — Navegador/cliente HTTP (sin autenticar) → API (heredado de FEAT-001/006/008/009):** sin
  cambios de fondo. Sigue sin autenticación — cualquier actor con acceso de red puede invocar
  cualquiera de los 3 endpoints nuevos.
- **TB2 — API ↔ PostgreSQL (heredado):** todas las queries van parametrizadas vía `pgx`; la FK
  nueva y su traducción de error se agregan sin introducir concatenación de strings.
- **TB3 (nuevo) — `RegistrarPago` → `ClienteRepository.FindByID` / `PlanRepository.FindByID`:**
  el `cliente_id`/`plan_id` del body de `POST /pagos` son entrada no confiable hasta que se
  validan contra la base — el service no asume que existen solo porque el binding de Gin los
  parseó como UUID/int válidos.

## Análisis STRIDE

### Escritura (`POST /pagos`, `DELETE /pagos/:id`)

| STRIDE | Evaluación |
|---|---|
| Spoofing | No aplica — sin identidad que impersonar; sigue sin auth, igual que FEAT-006/008. |
| Tampering | `monto`/`metodo_pago`/fechas validados por `binding` de Gin + `CHECK` de DB (mismo patrón que `planes.go`). `cliente_id`/`plan_id` validados explícitamente vía `FindByID` antes del `INSERT` (Block 2) — un id inexistente nunca llega a intentar el insert, evita depender solo de la FK para detectarlo. |
| Repudiation | Sin cambios respecto a FEAT-001/006/008: `middleware.RequestLog()` sigue registrando cada request, sin atribución a un actor (no hay auth). |
| Information Disclosure | **Ver R1** — materializa con endpoints REST la misma superficie de escritura/lectura financiera que antes solo existía como filas en la tabla `pagos` (accesible solo vía DB directa o el endpoint de solo lectura del socio, ya acotado a su propio historial). |
| Denial of Service | Sin amplificación nueva — rate limiting heredado sobre `/api/v1`. |
| Elevation of Privilege | No aplica — no hay niveles de privilegio en el proyecto. |

### Lectura (`GET /pagos`)

| STRIDE | Evaluación |
|---|---|
| Information Disclosure | **R1**: expone `monto`, `fecha_pago`, `metodo_pago`, `fecha_vencimiento` y `cliente_id` de **todos** los pagos del gimnasio en una sola llamada, sin auth — a diferencia del endpoint del socio (FEAT-001), que solo expone el propio historial. Es dato financiero-transaccional real (montos efectivamente cobrados), de mayor sensibilidad que el `precio` de un plan (que es una definición de tarifa, no un cobro concreto). |
| Tampering | Contenido renderizado/serializado como JSON tipado (`pagoAdminResponse`) — sin concatenación de strings ni riesgo de inyección en la respuesta. |
| Denial of Service | Paginación server-side (`page`/`size`, NFR-03 del PRD) evita que una sola request traiga toda la tabla sin límite. |

### Traducción de error de constraint (`repository/planes.go:Delete`, nuevo)

| STRIDE | Evaluación |
|---|---|
| Information Disclosure | **R2**: si la violación de la FK (`23503`) no se traduce a un sentinel tipado antes de llegar al handler, el mensaje crudo de `pgconn.PgError` (nombres de tabla/constraint/columna internos) podría filtrarse en la respuesta HTTP. Mitigación: seguir exactamente el patrón ya usado para `23505` en `repository/clientes.go` — capturar el error en el repository, devolver `ErrPlanTienePagos` (sentinel propio, sin detalles de Postgres), loguear el error original solo server-side (`log.Printf`), y que el handler responda siempre el mensaje genérico asociado al código `PLAN_TIENE_PAGOS`. |

### Migración de schema (`db/init.sql`, nuevo)

| STRIDE | Evaluación |
|---|---|
| Denial of Service (accidental) | **R3**: si el `ALTER TABLE ... ADD CONSTRAINT` corre contra un `pagos` con filas cuyo `plan_id` no existe en `planes` (como ocurriría con el seed actual, que referencia `plan_id 1`/`2` sin que `planes` tenga esas filas), la migración falla y el contenedor no arranca — no es una vulnerabilidad explotable por un atacante externo, pero sí una falla de disponibilidad operacional. Mitigado en el propio diseño del Block 1: sembrar `planes` (id 1/2 fijos) **antes** del `ALTER TABLE`. |
| Tampering (integridad referencial, positivo) | **Este ticket MITIGA el riesgo aceptado R-05 de `threat-FEAT-008.md`** (`pagos.plan_id` sin protección referencial) — la FK `ON DELETE RESTRICT` pasa ese riesgo de "aceptado" a "mitigado". Se documenta como cierre explícito de ese riesgo heredado, no como uno nuevo. |

## Clasificación de datos sensibles (F-TM-05)

| Dato | Clasificación |
|---|---|
| `monto`, `fecha_pago`, `metodo_pago`, `fecha_vencimiento` | **Financiero** — a diferencia del `precio` de un plan (definición de tarifa, clasificado como dato de negocio en `threat-FEAT-008.md`), acá es un cobro real efectivamente registrado. Mayor sensibilidad, aunque no es PII ni credencial. |
| `cliente_id`, `plan_id` | No sensibles por sí solos (UUID/entero sin significado fuera del sistema) — su combinación con `monto` es lo que le da sensibilidad financiera al registro completo. |

F-TM-07 (cifrado para PII/credenciales) **no aplica**: los datos de este ticket se clasifican como
Financiero, no PII ni credenciales. Mismo entorno de desarrollo (Docker Compose local, sin TLS)
que el resto del proyecto — riesgo aceptado heredado, sin cambios de este ticket.

## Riesgos identificados

| # | Riesgo | STRIDE | Likelihood | Impact | Mitigación |
|---|---|---|---|---|---|
| R1 (extiende R-01 de FEAT-001/006/008/009) | Sin autenticación, `GET /pagos` permite leer todos los montos y fechas de pago del gimnasio; `POST`/`DELETE` permiten registrar o borrar pagos reales, sin restricción. | Information Disclosure, Tampering | Alta (sin auth, endpoints trivialmente descubribles) | Media (dato financiero-transaccional, no credenciales; impacto de negocio/reputacional, no legal directo) | 🟡 **Riesgo aceptado** — ver abajo, extiende el riesgo aceptado de FEAT-001/006/007/008/009 a esta superficie. |
| R2 | Traducción incompleta del error de la FK (`23503`) podría filtrar detalles internos de Postgres al cliente HTTP. | Information Disclosure | Baja (patrón ya probado con `23505` en `clientes.go`) | Media (si ocurriera, expone estructura interna de la DB) | 🟢 Mitigado: `repository/planes.go` traduce `23503` → `ErrPlanTienePagos` (sentinel tipado, sin detalles de Postgres) antes de que el error salga del paquete `repository` (Block 1). |
| R3 | El seed existente de `pagos` (plan_id 1/2) rompe el bootstrap del contenedor al agregar la FK, porque `planes` no tiene esas filas sembradas. | Tampering / disponibilidad operacional | Alta si no se corrige (determinístico en cada `docker compose up` desde cero) | Alta (el backend no arranca) | 🟢 Mitigado: seed de `planes` (id 1/2 fijos + `setval` de la secuencia) agregado **antes** del `ALTER TABLE ADD CONSTRAINT` en `db/init.sql` (Block 1). |
| R4 | (Positivo — no es un riesgo nuevo) Cierre del riesgo aceptado R-05 de `threat-FEAT-008.md` (pagos sin protección referencial contra planes eliminados). | Tampering (integridad referencial) | — | — | 🟢 **Mitigado por este ticket**: FK `fk_pagos_plan ON DELETE RESTRICT` (Block 1) — `DELETE /planes/:id` ahora rechaza con 409 si el plan tiene pagos asociados (AC-09/AC-10 del PRD). |

## Riesgos aceptados (F-TM-04)

### Riesgo aceptado — R1: extensión del riesgo aceptado de `threat-FEAT-001/006/007/008/009.md` (sin autenticación) a la superficie de pagos administrados

- **Quién lo acepta:** el usuario del proyecto (dueño del producto) — la misma decisión ya
  confirmada en los threat models de FEAT-001, FEAT-006, FEAT-007, FEAT-008 y FEAT-009, y
  reconfirmada una vez más en esta fase para FEAT-010. Confirmado explícitamente por el usuario al
  aprobar este spec.
- **Justificación:** este ticket no introduce una vulnerabilidad técnica nueva — expone vía REST
  operaciones que ya eran posibles contra la base de datos directamente, y que el PRD maestro
  acepta explícitamente como fuera de alcance para esta versión (`docs/daw/prd/PRD.md`, "Riesgos y
  Dependencias"). Implementar autenticación para poder registrar pagos desde una API sería alcance
  no aprobado para este ticket.
- **Condiciones de revisión:** idénticas a las ya fijadas — reevaluar obligatoriamente antes de:
  (a) desplegar el sistema fuera de un entorno de desarrollo/demo controlado, o (b) cargar datos
  financieros reales del gimnasio. Este ticket no cambia esa condición, solo la hereda una vez más
  — y la extiende explícitamente al primer endpoint que maneja dinero real, no solo definiciones de
  precio.

## Mitigaciones a incorporar al spec

1. `repository/planes.go:Delete` traduce `pgconn.PgError` código `23503` (constraint
   `fk_pagos_plan`) a `ErrPlanTienePagos`, replicando el patrón exacto ya usado para `23505` en
   `repository/clientes.go` — nunca exponer el error crudo de Postgres al cliente HTTP (Block 1) — R2.
2. `db/init.sql`: seed de `planes` (id 1/2 fijos + `setval` de la secuencia) insertado **antes**
   del `ALTER TABLE pagos ADD CONSTRAINT fk_pagos_plan` (Block 1) — R3.
3. `services/pagos.go:RegistrarPago` valida `cliente_id`/`plan_id` vía `FindByID` antes del
   `INSERT`, en vez de depender únicamente de la FK para detectarlo (Block 2) — refuerza R2 con
   defensa en profundidad.
4. Reconfirmación explícita del riesgo aceptado R1 (sin auth, heredado y extendido a pagos reales),
   sin acción de código adicional.
5. Documentar el cierre de R-05 de `threat-FEAT-008.md` como parte de este ticket (R4), para que
   quede trazable que la FK pendiente se resolvió acá y no quedó perdida entre PRDs.

## Resultado

```
┌─────────────────────────────────────────────────────────┐
│  /daw-threat-modeling — PASSED                            │
├─────────────────────────────────────────────────────────┤
│  Attack surfaces identified: 5 (POST/GET/DELETE pagos,     │
│    traducción de error FK, migración de schema)             │
│  Trust boundaries declared: 3                                │
│                                                              │
│  Risks:                                                      │
│    🟡 R1: sin autenticación — ACEPTADO (extiende el riesgo   │
│       aceptado de FEAT-001/006/007/008/009, mismas 3          │
│       condiciones F-TM-04, extendido explícitamente a datos   │
│       financieros reales)                                     │
│    🟢 R2: filtración de error Postgres (23503) — mitigado     │
│       (traducción a sentinel tipado, Block 1)                  │
│    🟢 R3: bootstrap roto por seed faltante — mitigado          │
│       (seed de planes antes del ALTER TABLE, Block 1)          │
│    🟢 R4: integridad referencial pagos↔planes — MITIGADO       │
│       por este ticket (cierra el riesgo aceptado R-05 de       │
│       FEAT-008)                                                │
│                                                                │
│  Mitigations to fold into the spec:                           │
│    1. Traducción 23503→ErrPlanTienePagos en repository/        │
│       planes.go (Block 1)                                      │
│    2. Seed de planes antes del ALTER TABLE (Block 1)           │
│    3. FindByID explícito antes del INSERT en RegistrarPago     │
│       (Block 2)                                                 │
│    4. Reconfirmación de R1 (sin auth, extendido a pagos)        │
│                                                                │
│  ─────────────────────────────────────────────────────         │
│  Risks: C:0 H:0 M:0 L:0 + 2 mitigados (R2, R3) + 1 aceptado    │
│  (R1, heredado y extendido) + 1 cerrado por este ticket (R4)   │
│  Report: docs/daw/security/threat-FEAT-010.md                  │
└─────────────────────────────────────────────────────────┘
```
