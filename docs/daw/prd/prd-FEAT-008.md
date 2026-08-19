# PRD FEAT-008: Backend — CRUD de planes de membresía

| Field | Value |
|-------|-------|
| Ticket | FEAT-008 |
| Tracker | none |
| Date | 2026-08-19T22:15:00Z |
| PRD loops | 0 |

## Context and Problem

La tabla `planes` no existe todavía en el schema (`backend/db/init.sql`). La columna
`pagos.plan_id` ya existe desde FEAT-001, pero está declarada como `INTEGER` **sin foreign key**,
con un comentario explícito dejando constancia de por qué: *"planes no existe en el alcance de
este ticket"*. Hoy no hay ningún endpoint que permita al administrador crear, listar, actualizar o
eliminar un plan (RF-11 a RF-14 del PRD maestro).

Este ticket es el cuarto del roadmap post-FEAT-005 (clientes → planes → pagos admin → accesos →
dashboard → ejercicios → rutinas, según quedó definido en FEAT-005/FEAT-006). Es un prerrequisito
directo de la futura feature de pagos admin (RF-15 a RF-17): para registrar un pago validando que
el plan asociado exista, primero tiene que existir la tabla y el endpoint de lectura.

## Goals

Que el administrador pueda gestionar el ciclo de vida completo de un plan de membresía (alta,
listado, edición, baja) vía la API REST, con el mismo patrón de capas (`repository` → `service` →
`handler`) usado en `clientes` (FEAT-006), y dejando la tabla `planes` lista para que un futuro
ticket agregue la foreign key desde `pagos.plan_id`.

## Functional Requirements

- FR-01: El sistema debe permitir al administrador crear un plan con nombre, precio y duración en
  días.
- FR-02: El sistema debe permitir al administrador listar todos los planes.
- FR-03: El sistema debe permitir al administrador actualizar un plan existente (nombre, precio,
  duración en días).
- FR-04: El sistema debe permitir al administrador eliminar un plan.

## Non-Functional Requirements

- NFR-01: El precio debe validarse como un valor numérico mayor a 0, coherente con el `CHECK (monto
  > 0)` ya aplicado a `pagos.monto` en el schema.
- NFR-02: La duración en días debe validarse como un entero mayor a 0.
- NFR-03: El nombre del plan debe validarse como no vacío y con un máximo de 80 caracteres.
- NFR-04: El listado de planes debe responder en menos de 1 segundo (percentil 95) — volumen
  esperado bajo (decenas de planes, no miles), a diferencia del listado paginado de clientes
  (NFR-07 del PRD maestro).

## Acceptance Criteria

- AC-01 (FR-01): WHEN el administrador crea un plan con datos válidos {nombre: "Mensual", precio:
  15000, duracion_dias: 30}, THE sistema SHALL responder HTTP 201 con el plan creado, incluyendo su
  `id` autogenerado.
- AC-02 (FR-01): IF el precio enviado es 0 o negativo, THEN THE sistema SHALL rechazar la creación
  con HTTP 400 sin crear el plan.
- AC-03 (FR-01): IF la duración en días enviada es 0 o negativa, THEN THE sistema SHALL rechazar la
  creación con HTTP 400 sin crear el plan.
- AC-04 (FR-02): WHEN hay 3 planes en la base y el administrador lista planes, THE sistema SHALL
  devolver los 3 planes.
- AC-05 (FR-02): WHEN no hay planes en la base y el administrador lista planes, THE sistema SHALL
  responder HTTP 200 con una lista vacía.
- AC-06 (FR-03): WHEN el administrador actualiza el precio de un plan existente con id 1 a 18000,
  THE sistema SHALL responder HTTP 200 con el precio actualizado.
- AC-07 (FR-03): IF el id del plan a actualizar no existe, THEN THE sistema SHALL responder HTTP
  404 sin modificar ningún registro.
- AC-08 (FR-04): WHEN el administrador elimina un plan existente con id 1, THE sistema SHALL
  responder HTTP 200 y el plan SHALL dejar de aparecer en el listado.
- AC-09 (FR-04): IF el id del plan a eliminar no existe, THEN THE sistema SHALL responder HTTP 404
  sin modificar ningún registro.

## Out of Scope

- Agregar la foreign key `pagos.plan_id → planes.id` — este ticket solo crea la tabla `planes`;
  conectar `pagos` con ella es responsabilidad del futuro ticket de pagos admin (RF-15 a RF-17), que
  es quien primero necesita esa relación para validar el plan al registrar un pago.
- Impedir eliminar un plan que ya tiene pagos asociados (integridad referencial) — no aplica todavía
  porque no existe la FK; queda para cuando se agregue.
- Autenticación/autorización de quién puede llamar los endpoints — fuera de alcance del proyecto
  completo (ver "Riesgos y Dependencias" del PRD maestro).
- Historial/auditoría de cambios de precio.
- Planes inactivos/soft delete — RF-14 pide eliminación directa (`DELETE`), no un cambio de estado
  como en `clientes` (RF-08).

## Risks and Mitigations

- Riesgo: eliminar un plan que ya tiene pagos asociados en `pagos.plan_id` (sin FK todavía) deja
  pagos "huérfanos" apuntando a un `plan_id` inexistente. Mitigación: aceptado para este ticket —
  no hay pagos admin todavía (RF-15 a RF-17 no están implementados), así que hoy no puede existir un
  pago real apuntando a un plan eliminado; el futuro ticket de pagos admin es quien debe decidir si
  agrega la FK con `ON DELETE RESTRICT` o similar.
- Riesgo: sin autenticación, cualquiera con acceso a la red puede invocar los endpoints admin.
  Mitigación: riesgo ya aceptado a nivel de todo el proyecto (ver PRD maestro) — este ticket no
  introduce mitigación nueva ni la retira.

## Dependencies

- `backend/db/init.sql` — este ticket agrega la tabla `planes` (nueva), sin modificar `clientes` ni
  `pagos`.
- Middleware CORS ya montado en `internal/router/` (FEAT-001, FEAT-003) — los nuevos endpoints se
  agregan al mismo grupo `/api/v1`, heredándolo.
- Patrón de capas de `internal/repository`, `internal/services` y `internal/handlers` establecido
  por `clientes` (FEAT-006) — este ticket lo replica para `planes`, sin modificar el código de
  `clientes`.
- `pagos.monto` (schema de FEAT-001) — NFR-01 toma como precedente el mismo `CHECK (monto > 0)` ya
  aplicado a esa columna, sin modificarla.
