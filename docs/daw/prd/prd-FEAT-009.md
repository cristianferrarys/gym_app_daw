# PRD FEAT-009: Frontend CRUD de planes de membresía

| Field | Value |
|-------|-------|
| Ticket | FEAT-009 |
| Tracker | none |
| Date | 2026-08-19T23:57:06Z |
| PRD loops | 0 |

## Context and Problem

FEAT-008 expuso el CRUD de planes de membresía vía API REST
(`POST/GET/PUT/DELETE /api/v1/planes`), pero el administrador no tiene forma
de gestionarlos: hoy solo existe la vista de clientes (FEAT-007). Sin una UI,
crear, editar o eliminar un plan requiere hablar con la API directo (curl,
Postman), lo cual no es viable para el uso real del gimnasio.

## Goals

- Dar al administrador una vista para crear, listar, actualizar y eliminar
  planes de membresía, consumiendo los endpoints ya implementados en
  FEAT-008, sin tocar el backend.
- Replicar el patrón ya validado en FEAT-007 (frontend CRUD de clientes):
  capa `api/` sin excepciones (result types), hook de estado, componentes de
  presentación separados por responsabilidad.

## Functional Requirements

- FR-01: El sistema debe mostrar un formulario para crear un plan con:
  nombre, precio y duración en días (RF-11).
- FR-02: El sistema debe listar todos los planes existentes en una tabla, sin
  paginación (RF-12) — el backend de FEAT-008 responde el listado completo en
  una sola llamada (`GET /api/v1/planes` sin query params).
- FR-03: El sistema debe permitir editar nombre, precio y duración en días de
  un plan existente desde la tabla (RF-13).
- FR-04: El sistema debe permitir eliminar un plan existente desde la tabla,
  con una confirmación previa antes de ejecutar el borrado (RF-14).
- FR-05: El sistema debe refrescar la tabla de planes automáticamente después
  de crear, actualizar o eliminar un plan, sin requerir recarga manual de la
  página.
- FR-06: La vista de planes debe integrarse en `App.tsx` junto a la vista de
  clientes ya existente (mismo criterio que FEAT-007: sin router, ambas
  vistas embebidas).

## Non-Functional Requirements

- NFR-01: El cliente HTTP de planes (`frontend/src/features/planes/api/`)
  debe seguir el mismo patrón que `clientes/api/clientes.ts`: funciones
  `async` que devuelven un result type discriminado (`{ kind: 'ok' | ... }`),
  nunca lanzan excepciones, y son el único punto que llama a `fetch` dentro
  de la feature.
- NFR-02: Todo el código de la feature va en TypeScript estricto — sin `any`.
- NFR-03: Los componentes van en PascalCase, el resto de archivos en
  kebab-case, excepto los hooks (`useXxx.ts`), siguiendo la convención ya
  usada en `features/clientes/`.
- NFR-04: El `id` de plan (numérico, a diferencia del UUID de clientes) viaja
  siempre como parte de la URL vía `encodeURIComponent` en las llamadas
  `PUT`/`DELETE`, por consistencia con la mitigación ya aplicada en
  `actualizarCliente`/`cambiarEstadoCliente` — defensa en profundidad aunque
  el origen del id sea la propia API.
- NFR-05: La feature no introduce dependencias nuevas (sin librería de
  formularios, sin librería de tablas) — mismo criterio que FEAT-007.

## Acceptance Criteria

- AC-01 (FR-01): WHEN el administrador completa el formulario con
  {nombre: "Mensual", precio: 15000, duracion_dias: 30} y lo envía, THE
  sistema SHALL enviar `POST /api/v1/planes` y, si la respuesta es 201,
  agregar el plan creado a la tabla sin recargar la página.
- AC-02 (FR-02): WHEN la vista de planes se monta, THE sistema SHALL llamar a
  `GET /api/v1/planes` y mostrar todos los planes devueltos en la tabla.
- AC-03 (FR-03): WHEN el administrador edita un plan existente y guarda los
  cambios, THE sistema SHALL enviar `PUT /api/v1/planes/:id` y, si la
  respuesta es 200, reflejar los datos actualizados en la tabla.
- AC-04 (FR-04): WHEN el administrador confirma la eliminación de un plan,
  THE sistema SHALL enviar `DELETE /api/v1/planes/:id` y, si la respuesta es
  200, quitar el plan de la tabla.
- AC-05 (FR-01, FR-03): IF el backend responde 400 (VALIDATION_ERROR) a una
  creación o edición, THEN THE sistema SHALL mostrar el mensaje de error
  devuelto y mantener los datos ingresados en el formulario para que el
  administrador los corrija sin volver a escribirlos.
- AC-06 (FR-03, FR-04): IF el backend responde 404 (PLAN_NOT_FOUND) a una
  edición o eliminación, THEN THE sistema SHALL mostrar un mensaje indicando
  que el plan ya no existe y refrescar la tabla.
- AC-07 (FR-01, FR-03, FR-04): IF la llamada de red falla (error de conexión,
  timeout, respuesta no parseable), THEN THE sistema SHALL mostrar un mensaje
  de error genérico sin romper la vista ni dejarla en un estado
  inconsistente.
- AC-08 (FR-04): WHEN el administrador hace click en "eliminar" sobre un
  plan, THE sistema SHALL pedir confirmación antes de enviar el `DELETE`.
- AC-09 (FR-05): WHEN se completa con éxito una creación, edición o
  eliminación de plan, THE sistema SHALL refrescar la tabla de planes sin
  requerir recarga manual de la página.
- AC-10 (FR-06): WHEN el administrador abre la aplicación, THE sistema SHALL
  mostrar la vista de planes junto a la de clientes en `App.tsx`, sin
  navegación ni router entre ambas.

## Out of Scope

- Cualquier cambio al backend de planes (`backend/internal/**/planes.go`) —
  FEAT-008 ya lo cerró; esta feature es puramente de consumo.
- Paginación de la tabla de planes — el backend no la implementa (RF-12:
  "listar todos los planes"), y no hay AC del PRD.md que la pida.
- Navegación/routing entre la vista de clientes y la de planes — ambas quedan
  embebidas en `App.tsx`, mismo criterio que FEAT-007.
- Asociar planes a pagos o mostrar cuántos clientes tienen un plan activo
  (pertenece a la feature de pagos, RF-15..17, fuera de este roadmap item).
- Ordenamiento o filtrado de la tabla de planes.
- Validación de que un plan en uso (con pagos asociados) no se pueda
  eliminar — el backend de FEAT-008 no implementa esa restricción (ver
  `services/planes.go`: `EliminarPlan` no verifica dependencias), así que el
  frontend tampoco la agrega.

## Risks and Mitigations

- **Riesgo:** el id numérico de plan podría tratarse por error como string
  vacío o `NaN` en la URL si el estado de la tabla no se sincroniza bien tras
  un update. **Mitigación:** el hook de estado (`usePlanes`) reemplaza el
  plan editado por la respuesta del backend (fuente de verdad), nunca por los
  datos del formulario.
- **Riesgo (heredado, ya aceptado en FEAT-007/FEAT-008):** sin
  autenticación/autorización, cualquiera con acceso a la URL del frontend
  puede gestionar planes. Aceptado explícitamente como fuera de alcance del
  proyecto (ver "What NOT to do" en AGENTS.md).

## Dependencies

- FEAT-008 (backend CRUD de planes de membresía) — debe estar mergeado y
  disponible; ya lo está (mergeado a `master`).
- FEAT-005 (bootstrap de frontend + CORS) y FEAT-007 (patrón de feature
  CRUD) — esta feature reutiliza su estructura y convenciones.
