# PRD FEAT-010: Backend de pagos administrados

| Field | Value |
|-------|-------|
| Ticket | FEAT-010 |
| Tracker | none |
| Date | 2026-08-23 |
| PRD loops | 0 |

## Context and Problem

El sistema ya tiene la tabla `pagos` y un único endpoint de solo lectura para el socio
(`GET /api/v1/socios/{codigo_acceso}/pagos`, FEAT-001). El administrador no tiene forma de
registrar un pago cuando un socio abona su cuota, ni de listar todos los pagos del gimnasio, ni de
eliminar uno cargado por error — hoy esa operación solo sería posible escribiendo directo en la
base de datos. Sin esto, el CRUD de clientes (FEAT-006/007) y de planes (FEAT-008/009) no tiene
forma de conectarse con la operación real de cobro del gimnasio.

Además, `pagos.plan_id` no tiene foreign key a `planes.id` — decisión explícitamente diferida en
FEAT-008 ("no puede existir un pago real apuntando a un plan porque los pagos admin no estaban
implementados todavía") y que este ticket resuelve.

## Goals

- Dar al administrador la capacidad de registrar, listar (con filtro opcional por cliente) y
  eliminar pagos, replicando el patrón de CRUD administrado ya validado en FEAT-006 (clientes) y
  FEAT-008 (planes).
- Cerrar la integridad referencial pendiente entre `pagos` y `planes` sin tocar el endpoint de
  solo lectura del socio (FEAT-001) ni su contrato JSON.

## Functional Requirements

- FR-01: El sistema debe permitir al administrador registrar un pago asociando un cliente
  existente y un plan existente, con: monto, fecha de pago, método de pago (efectivo, tarjeta o
  transferencia) y fecha de vencimiento (RF-15).
- FR-02: El sistema debe permitir al administrador listar todos los pagos con paginación
  (parámetros `page` y `size`, tamaño por defecto 20) y un filtro opcional por `cliente_id`
  (RF-16).
- FR-03: El sistema debe permitir al administrador eliminar un pago registrado (RF-17).
- FR-04: El sistema debe rechazar el registro de un pago si el `cliente_id` indicado no
  corresponde a un cliente existente.
- FR-05: El sistema debe rechazar el registro de un pago si el `plan_id` indicado no corresponde
  a un plan existente.
- FR-06: El sistema debe agregar la restricción de integridad `pagos.plan_id → planes.id` (foreign
  key con `ON DELETE RESTRICT`) — a partir de este ticket, `DELETE /api/v1/planes/:id` (RF-14,
  FEAT-008) debe rechazar la eliminación de un plan que tenga al menos un pago asociado, en vez de
  eliminarlo siempre.
- FR-07: El listado administrado de pagos (FR-02) debe exponer el `cliente_id` de cada pago —
  el endpoint de solo lectura del socio (`GET /api/v1/socios/{codigo_acceso}/pagos`, FEAT-001) no
  se modifica y mantiene su contrato JSON actual sin `cliente_id`.

## Non-Functional Requirements

- NFR-01: Los nuevos endpoints deben seguir el mismo patrón de capas ya usado en
  `backend/internal/{repository,services,handlers}/planes.go` (FEAT-008): repository con errores
  centinela (`ErrPagoNotFound`), service que traduce esos errores con `errors.Is` y envuelve el
  resto con `fmt.Errorf("...: %w", err)`, handler con DTOs de request propios y el envelope
  uniforme (`apierr.Success`/`apierr.Error`).
- NFR-02: `pagos.id` sigue siendo UUID (ya cumplido desde el schema original) — no se cambia a
  clave autoincremental.
- NFR-03: El listado de pagos (FR-02) debe responder en ≤ 500ms p95 con hasta 10.000 registros en
  la tabla `pagos` (mismo criterio de paginación server-side que `clientes`/`planes`, sin filtrado
  en memoria).
- NFR-04: La migración que agrega la FK `pagos.plan_id → planes.id` (FR-06) debe ser idempotente
  en `db/init.sql`, consistente con RNF-05 del PRD maestro.
- NFR-05: La feature no introduce dependencias nuevas en `backend/go.mod`.

## Acceptance Criteria

- AC-01 (FR-01): WHEN el administrador envía `POST /api/v1/pagos` con
  `{cliente_id, plan_id, monto: 15000, fecha_pago: "2026-08-23", metodo_pago: "efectivo",
  fecha_vencimiento: "2026-09-23"}` referenciando un cliente y un plan existentes, THE sistema
  SHALL crear el pago y responder 201 con el pago creado, incluyendo su `id` generado.
- AC-02 (FR-02): WHEN el administrador envía `GET /api/v1/pagos` sin `cliente_id`, THE sistema
  SHALL responder 200 con todos los pagos paginados (`page`/`size`), incluyendo el `cliente_id` de
  cada uno.
- AC-03 (FR-02): WHEN el administrador envía `GET /api/v1/pagos?cliente_id={id}` con un cliente
  existente, THE sistema SHALL responder 200 con solo los pagos de ese cliente, paginados.
- AC-04 (FR-03): WHEN el administrador envía `DELETE /api/v1/pagos/{id}` con un pago existente,
  THE sistema SHALL eliminarlo y responder 200.
- AC-05 (FR-04): IF el `cliente_id` de un `POST /api/v1/pagos` no corresponde a ningún cliente,
  THEN THE sistema SHALL responder 400 con código `VALIDATION_ERROR` y no crear el pago.
- AC-06 (FR-05): IF el `plan_id` de un `POST /api/v1/pagos` no corresponde a ningún plan, THEN THE
  sistema SHALL responder 400 con código `VALIDATION_ERROR` y no crear el pago.
- AC-07 (FR-03): IF el `id` de un `DELETE /api/v1/pagos/{id}` no corresponde a ningún pago, THEN
  THE sistema SHALL responder 404 con código `PAGO_NOT_FOUND`.
- AC-08 (FR-01): IF el `monto`, `fecha_pago`, `metodo_pago` o `fecha_vencimiento` de un
  `POST /api/v1/pagos` son inválidos (monto ≤ 0, método fuera de
  `{efectivo, tarjeta, transferencia}`, fechas ausentes o mal formadas), THEN THE sistema SHALL
  responder 400 con código `VALIDATION_ERROR` sin crear el pago.
- AC-09 (FR-06): WHEN el administrador envía `DELETE /api/v1/planes/{id}` para un plan que tiene
  al menos un pago asociado, THE sistema SHALL rechazar la eliminación con 409 y código
  `PLAN_TIENE_PAGOS`, sin eliminar el plan ni los pagos.
- AC-10 (FR-06): WHEN el administrador envía `DELETE /api/v1/planes/{id}` para un plan sin pagos
  asociados, THE sistema SHALL eliminarlo con 200, igual que hoy (sin regresión sobre FEAT-008).
- AC-11 (FR-07): WHEN el socio consulta `GET /api/v1/socios/{codigo_acceso}/pagos`, THE sistema
  SHALL responder con el mismo contrato JSON que ya usa FEAT-003 (sin `cliente_id` en el body de
  cada pago).

## Out of Scope

- Actualizar/editar un pago existente — ni RF-15, RF-16 ni RF-17 lo piden; un pago mal cargado se
  elimina y se vuelve a registrar.
- Frontend de esta feature — queda para un ticket posterior, análogo a como FEAT-008 (backend de
  planes) precedió a FEAT-009 (frontend de planes).
- Asociar el registro de un pago al flujo de check-in (RF-01) — pertenece a la feature de acceso,
  fuera de este roadmap item.
- Dashboard financiero (RF-03) — consumirá estos endpoints en un ticket futuro, no se construye
  acá.
- Autenticación/autorización de "quién puede registrar/eliminar pagos" — explícitamente fuera de
  alcance de esta versión del proyecto completo (ver "What NOT to do" en AGENTS.md), mismo criterio
  ya aplicado en clientes (FEAT-006/007) y planes (FEAT-008/009).
- Filtros de listado además de `cliente_id` (por rango de fechas, por método de pago, etc.) — no
  hay AC del PRD maestro que los pida.

## Risks and Mitigations

- **Riesgo:** agregar la FK `pagos.plan_id → planes.id` con `ON DELETE RESTRICT` cambia el
  comportamiento de un endpoint ya shippeado (`DELETE /api/v1/planes/:id`, FEAT-008): antes
  siempre devolvía 200, ahora puede devolver 409 si el plan tiene pagos asociados. **Mitigación:**
  documentado explícitamente en AC-09/AC-10 de este PRD y en el threat model de FEAT-010; el
  código de error `PLAN_TIENE_PAGOS` es nuevo y debe agregarse a la capa de servicio de planes sin
  tocar su contrato de éxito (AC-10 confirma que el caso sin pagos sigue devolviendo 200 igual que
  antes).
- **Riesgo:** `models.Pago` no expone hoy `cliente_id` porque el único consumidor (FEAT-001)
  filtraba ya por cliente. Extenderlo sin cuidado podría filtrar `cliente_id` también al socio.
  **Mitigación:** AC-11 congela explícitamente que el endpoint del socio no cambia su contrato —
  la extensión del modelo (o un DTO separado para el listado admin) se decide en PLAN, pero el
  criterio de aceptación ya fija el resultado observable.
- **Riesgo (heredado, ya aceptado en FEAT-001/006/007/008/009):** sin autenticación/autorización,
  cualquiera con acceso a la API puede registrar o eliminar pagos. Aceptado explícitamente como
  fuera de alcance del proyecto (ver "What NOT to do" en AGENTS.md).

## Dependencies

- FEAT-006 (backend CRUD de clientes) y FEAT-008 (backend CRUD de planes) — este ticket referencia
  clientes y planes existentes; deben estar mergeados y disponibles (ya lo están).
- FEAT-001 (historial de pagos del socio) — comparte la tabla `pagos`; este ticket no debe romper
  su contrato (ver AC-11).
