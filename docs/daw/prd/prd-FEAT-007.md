# PRD FEAT-007: Frontend — CRUD de clientes

| Field | Value |
|-------|-------|
| Ticket | FEAT-007 |
| Tracker | none |
| Date | 2026-08-13 |
| PRD loops | 0 |

## Context and Problem

FEAT-006 expuso el CRUD de clientes en el backend (`POST /api/v1/clientes`,
`GET /api/v1/clientes`, `PUT /api/v1/clientes/:id`,
`PATCH /api/v1/clientes/:id/estado`), pero el administrador no tiene ninguna
forma de usarlo: no existe pantalla alguna bajo `frontend/src/features/` para
gestionar clientes. Hoy, dar de alta un socio, listarlos, corregir sus datos o
marcarlos como morosos requiere invocar la API a mano. Este ticket cierra esa
brecha con la interfaz de administración correspondiente a RF-05 a RF-08.

## Goals

- Que el administrador pueda dar de alta, listar, editar y cambiar el estado
  de un cliente sin salir del navegador ni tocar la API directamente.
- Reusar el contrato ya definido por el backend de FEAT-006 tal cual está
  (paginación `page`/`size`, envelope `{data, total}` / `{error: {code,
  message}}`) sin pedirle cambios.
- Seguir el patrón de feature ya establecido por `historial-pagos`
  (`api/`, `components/`, `hooks/`) para que el frontend mantenga una sola
  convención estructural.

## Functional Requirements

- FR-01: El sistema debe mostrar un formulario de alta de cliente con los
  campos `nombre`, `email` y `telefono`, y enviarlo a
  `POST /api/v1/clientes`.
- FR-02: El formulario de alta NO debe mostrar el `codigo_acceso` generado
  como feedback inmediato tras confirmar — el valor queda visible
  únicamente al consultarlo después en el listado.
- FR-03: El sistema debe listar los clientes existentes en una tabla
  paginada, consumiendo `GET /api/v1/clientes?page=&size=` y mostrando
  `nombre`, `email`, `telefono`, `codigo_acceso` y `estado` de cada fila.
- FR-04: El sistema debe permitir navegar entre páginas del listado
  (anterior/siguiente, o selección de página) sin recargar la pantalla
  completa.
- FR-05: El sistema debe permitir editar `nombre`, `email` y `telefono` de
  un cliente existente desde la misma pantalla del listado (sin navegar a
  una vista separada), enviando `PUT /api/v1/clientes/:id`.
- FR-06: El sistema debe permitir cambiar el `estado` de un cliente
  (`activo`, `inactivo`, `moroso`) desde la misma pantalla del listado,
  enviando `PATCH /api/v1/clientes/:id/estado`.
- FR-07: El sistema debe validar en el cliente, antes de enviar la petición,
  que `nombre` y `telefono` sean obligatorios y que `email` tenga formato de
  email — reflejando las restricciones ya impuestas por el backend
  (`binding:"required,email,max=..."`) para evitar un viaje de red inútil.
- FR-08: El sistema debe refrescar el listado (o actualizar la fila afectada)
  inmediatamente después de un alta, edición o cambio de estado exitosos, sin
  requerir que el administrador recargue la página manualmente.

## Non-Functional Requirements

- NFR-01: Todo el código nuevo debe ir en
  `frontend/src/features/clientes/` con la subestructura `api/`,
  `components/`, `hooks/`, en línea con el patrón de `historial-pagos`
  (`AGENTS.md` — Architecture conventions).
- NFR-02: El frontend debe estar en TypeScript estricto, sin `any` sin
  justificar (`AGENTS.md` — Code conventions).
- NFR-03: Los mensajes de error mostrados al administrador deben usar el
  `message` genérico que ya devuelve el backend en `error.message` — el
  frontend no debe inventar ni exponer detalle interno adicional.
- NFR-04: La UI debe seguir la guía visual del proyecto (skill
  `frontend-design`), consistente con el resto de las pantallas ya
  implementadas (historial de pagos, toggle de tema).
- NFR-05: Las llamadas a la API deben usar el cliente/base URL ya configurado
  por `historial-pagos/api/pagos.ts` (mismo origen, mismo manejo de
  `fetch`), no una implementación paralela.

## Acceptance Criteria

- AC-01 (FR-01, FR-02): WHEN el administrador completa el formulario de alta
  con `{nombre: "Juan Pérez", email: "juan@mail.com", telefono:
  "1122334455"}` y confirma, THE sistema SHALL enviar
  `POST /api/v1/clientes`, mostrar una confirmación de éxito sin exponer el
  `codigo_acceso` en esa confirmación, y agregar el nuevo cliente al
  listado.
- AC-02 (FR-01): IF el backend responde `409 EMAIL_DUPLICADO` al confirmar
  el alta, THEN THE sistema SHALL mostrar el mensaje de error devuelto por
  la API y mantener los datos del formulario para que el administrador
  pueda corregirlos, sin limpiar el formulario.
- AC-03 (FR-07): IF el email ingresado no tiene formato válido, THEN THE
  sistema SHALL bloquear el envío del formulario y mostrar el error de
  validación antes de llamar a la API.
- AC-04 (FR-03): WHEN el administrador abre el listado de clientes, THE
  sistema SHALL solicitar `GET /api/v1/clientes?page=1&size=20` (valores
  por defecto del backend) y mostrar el total de clientes (`total` del
  envelope) junto con la tabla.
- AC-05 (FR-03, FR-04): WHEN el administrador navega a la página siguiente
  del listado, THE sistema SHALL solicitar la página correspondiente vía
  el parámetro `page` y reemplazar las filas mostradas.
- AC-06 (FR-05, FR-08): WHEN el administrador edita nombre, email o
  teléfono de un cliente existente y confirma, THE sistema SHALL enviar
  `PUT /api/v1/clientes/:id` y reflejar los datos actualizados en esa fila
  del listado sin recargar la página.
- AC-07 (FR-05, FR-06): IF el backend responde `404 CLIENTE_NOT_FOUND` al
  editar o cambiar el estado de un cliente, THEN THE sistema SHALL mostrar
  el error y quitar esa fila del listado local (el cliente ya no existe).
- AC-08 (FR-06, FR-08): WHEN el administrador cambia el estado de un
  cliente a "moroso" desde el listado, THE sistema SHALL enviar
  `PATCH /api/v1/clientes/:id/estado` con `{estado: "moroso"}` y reflejar
  el nuevo estado en esa fila sin recargar la página.
- AC-09 (FR-06): IF el administrador intenta enviar un estado fuera de
  `activo`/`inactivo`/`moroso` (por ejemplo, mediante manipulación directa
  del control), THEN THE sistema SHALL impedir el envío — el selector de
  estado solo debe ofrecer esos tres valores.
- AC-10 (FR-01, FR-05, FR-06): IF la petición a cualquiera de los cuatro
  endpoints falla por un error de red o un `500 INTERNAL_ERROR`, THEN THE
  sistema SHALL mostrar un mensaje de error genérico sin detalle interno y
  permitir reintentar la acción.

## Out of Scope

- Autenticación/autorización de quién puede acceder a esta pantalla (fuera
  de alcance del proyecto completo, ver `AGENTS.md`).
- Eliminar (borrar) un cliente — el backend de FEAT-006 no expone
  `DELETE /api/v1/clientes/:id`; el ciclo de vida se maneja únicamente vía
  cambio de estado (RF-08).
- Búsqueda o filtrado de clientes por nombre/email/estado — el endpoint
  actual no soporta query params de filtro; queda para un ticket futuro si
  se decide agregarlo también en el backend.
- Vista de perfil del propio socio (`GET /api/v1/socios/:codigo_acceso`) —
  ya cubierta por el alcance de RF-09, no por este ticket.
- Cualquier cambio al backend: este ticket consume el contrato de FEAT-006
  tal como está.

## Risks and Mitigations

- **Riesgo:** que el administrador edite el estado desde el mismo control
  que edita nombre/email/teléfono y dispare accidentalmente el endpoint
  equivocado (`PUT` en vez de `PATCH` o viceversa).
  **Mitigación:** son dos acciones (y dos botones/controles) explícitamente
  separados en la misma pantalla, cada uno atado a su propio endpoint —
  se detalla en el spec de PLAN.
- **Riesgo:** paginación inconsistente si el total de clientes cambia entre
  el alta de uno nuevo y la página que el administrador está viendo.
  **Mitigación:** FR-08 exige refrescar el listado tras cada alta/edición/
  cambio de estado, evitando que quede desincronizado con el backend.
- **Riesgo:** duplicar la lógica de cliente HTTP en vez de reusar la de
  `historial-pagos`, generando dos formas distintas de hablar con la misma
  API.
  **Mitigación:** NFR-05 exige explícitamente reusar el cliente/base URL
  existente.

## Dependencies

- Backend de FEAT-006 (`ClienteHandler`, rutas `/api/v1/clientes*`), ya
  mergeado a `master`.
- Bootstrap de frontend y configuración de CORS de FEAT-003 (base para
  cualquier feature nueva del frontend).
- Skill `frontend-design`, obligatoria para cualquier trabajo de UI en la
  fase CODE de DAW.
