# PRD FEAT-011: Frontend de pagos administrados

| Field | Value |
|-------|-------|
| Ticket | FEAT-011 |
| Tracker | none |
| Date | 2026-08-26T22:30:00Z |
| PRD loops | 0 |

## Context and Problem

FEAT-010 expuso el CRUD administrado de pagos vía API REST
(`POST/GET /api/v1/pagos`, `DELETE /api/v1/pagos/:id`), pero el administrador
no tiene forma de gestionarlos desde la UI — hoy solo existen las vistas de
historial de socio (FEAT-003), clientes (FEAT-007) y planes (FEAT-009). Sin
una interfaz, registrar o eliminar un pago requiere hablar con la API directo
(curl, Postman), lo cual no es viable para el uso real del gimnasio.

A diferencia de clientes/planes, registrar un pago requiere elegir un cliente
y un plan **ya existentes** (dos relaciones, no datos sueltos), y el listado
de pagos sí pagina (`page`/`size`, igual que el historial de socio de
FEAT-001/003) — a diferencia de planes, que no pagina.

## Goals

- Dar al administrador una vista para registrar, listar (paginado, con filtro
  opcional por cliente) y eliminar pagos, consumiendo los endpoints ya
  implementados en FEAT-010, sin tocar el backend.
- Reutilizar los endpoints de listado de clientes (`GET /api/v1/clientes`) y
  planes (`GET /api/v1/planes`) para poblar los selects del formulario de
  registro, sin duplicar sus tipos de datos existentes
  (`features/clientes/api/`, `features/planes/api/`).
- Replicar el patrón ya validado en FEAT-007/FEAT-009 (frontend CRUD de
  clientes/planes): capa `api/` sin excepciones (result types), hook de
  estado, componentes de presentación separados por responsabilidad.

## Functional Requirements

- FR-01: El sistema debe mostrar un formulario para registrar un pago con:
  cliente (select), plan (select), monto, fecha de pago, método de pago
  (efectivo, tarjeta, transferencia) y fecha de vencimiento (RF-15).
- FR-02: El sistema debe poblar el select de clientes desde
  `GET /api/v1/clientes` y el de planes desde `GET /api/v1/planes` al abrir
  el formulario.
- FR-03: El sistema debe listar los pagos en una tabla paginada (RF-16),
  mostrando fecha de pago, monto, método de pago, fecha de vencimiento,
  plan y cliente.
- FR-04: El sistema debe permitir filtrar el listado de pagos por cliente,
  vía un select que reutiliza la misma fuente de datos del FR-02 (RF-16).
- FR-05: El sistema debe mostrar controles de paginación (página
  siguiente/anterior) en la tabla de pagos cuando haya más resultados que el
  tamaño de página.
- FR-06: El sistema debe permitir eliminar un pago existente desde la tabla,
  con una confirmación previa antes de ejecutar el borrado (RF-17).
- FR-07: El sistema debe refrescar la tabla de pagos automáticamente después
  de registrar o eliminar un pago, sin requerir recarga manual de la página.
- FR-08: La vista de pagos debe integrarse en `App.tsx` como una tab nueva,
  junto a las vistas de historial, clientes y planes ya existentes (mismo
  criterio que FEAT-007/FEAT-009: sin router, todas las vistas embebidas).

## Non-Functional Requirements

- NFR-01: El cliente HTTP de pagos (`frontend/src/features/pagos/api/`) debe
  seguir el mismo patrón que `clientes/api/clientes.ts` y `planes/api/
  planes.ts`: funciones `async` que devuelven un result type discriminado
  (`{ kind: 'ok' | ... }`), nunca lanzan excepciones, y son el único punto que
  llama a `fetch` dentro de la feature.
- NFR-02: Todo el código de la feature va en TypeScript estricto — sin `any`.
- NFR-03: Los componentes van en PascalCase, el resto de archivos en
  kebab-case, excepto los hooks (`useXxx.ts`), siguiendo la convención ya
  usada en `features/clientes/` y `features/planes/`.
- NFR-04: El `id` de pago (UUID) y el `cliente_id` usado como filtro viajan
  siempre vía `encodeURIComponent` en las llamadas `DELETE`/`GET`, por
  consistencia con la mitigación ya aplicada en
  `actualizarCliente`/`cambiarEstadoCliente` — defensa en profundidad aunque
  el origen del id sea la propia API.
- NFR-05: La feature no introduce dependencias nuevas (sin librería de
  formularios, sin librería de tablas, sin date-picker) — mismo criterio que
  FEAT-007/FEAT-009. Las fechas se ingresan como `<input type="date">` nativo
  (formato `YYYY-MM-DD`, igual al contrato de `POST /api/v1/pagos`).
- NFR-06: Los selects de cliente y plan del formulario de registro
  reutilizan las funciones de listado ya existentes en
  `features/clientes/api/clientes.ts` y `features/planes/api/planes.ts` —
  no se agregan llamadas `fetch` nuevas para datos que la API ya expone.

## Acceptance Criteria

- AC-01 (FR-01, FR-02): WHEN el formulario de registro se abre, THE sistema
  SHALL llamar a `GET /api/v1/clientes` y `GET /api/v1/planes` y poblar sus
  selects respectivos con los resultados.
- AC-02 (FR-01): WHEN el administrador completa el formulario con
  {cliente_id, plan_id, monto: 15000, fecha_pago: "2026-08-26",
  metodo_pago: "efectivo", fecha_vencimiento: "2026-09-26"} y lo envía, THE
  sistema SHALL enviar `POST /api/v1/pagos` y, si la respuesta es 201,
  agregar el pago registrado a la tabla sin recargar la página.
- AC-03 (FR-03): WHEN la vista de pagos se monta, THE sistema SHALL llamar a
  `GET /api/v1/pagos` (sin filtro) y mostrar la página de pagos devuelta
  junto con el total.
- AC-04 (FR-04): WHEN el administrador selecciona un cliente en el filtro,
  THE sistema SHALL llamar a `GET /api/v1/pagos?cliente_id=...` y mostrar
  solo los pagos de ese cliente.
- AC-05 (FR-05): WHEN hay más pagos que el tamaño de página actual, THE
  sistema SHALL mostrar un control para avanzar a la página siguiente, y
  ocultar o deshabilitar el de "anterior" en la primera página.
- AC-06 (FR-06): WHEN el administrador confirma la eliminación de un pago,
  THE sistema SHALL enviar `DELETE /api/v1/pagos/:id` y, si la respuesta es
  200, quitar el pago de la tabla.
- AC-07 (FR-06): WHEN el administrador hace click en "eliminar" sobre un
  pago, THE sistema SHALL pedir confirmación antes de enviar el `DELETE`.
- AC-08 (FR-01): IF el backend responde 400 (`VALIDATION_ERROR`) al
  registrar un pago, THEN THE sistema SHALL mostrar el mensaje de error
  devuelto y mantener los datos ingresados en el formulario para que el
  administrador los corrija sin volver a escribirlos.
- AC-09 (FR-06): IF el backend responde 404 (`PAGO_NOT_FOUND`) a una
  eliminación, THEN THE sistema SHALL mostrar un mensaje indicando que el
  pago ya no existe y refrescar la tabla.
- AC-10 (FR-01, FR-06): IF la llamada de red falla (error de conexión,
  timeout, respuesta no parseable) al registrar o eliminar un pago, THEN THE
  sistema SHALL mostrar un mensaje de error genérico sin romper la vista ni
  dejarla en un estado inconsistente.
- AC-11 (FR-01, FR-02): IF la carga de clientes o planes para los selects
  falla, THEN THE sistema SHALL mostrar un mensaje de error en el formulario
  y deshabilitar el envío hasta que ambas listas carguen correctamente.
- AC-12 (FR-07): WHEN se completa con éxito un registro o eliminación de
  pago, THE sistema SHALL refrescar la tabla de pagos sin requerir recarga
  manual de la página.
- AC-13 (FR-08): WHEN el administrador abre la aplicación, THE sistema SHALL
  mostrar la vista de pagos junto a las de historial, clientes y planes en
  `App.tsx`, sin navegación ni router entre ellas.

## Out of Scope

- Cualquier cambio al backend de pagos (`backend/internal/**/pagos.go`) —
  FEAT-010 ya lo cerró; esta feature es puramente de consumo.
- Edición de un pago existente — RF-15..17 no la piden; el backend de
  FEAT-010 no expone `PUT /api/v1/pagos/:id`.
- Selects de cliente/plan con más de 100 resultados: el listado de clientes
  comparte el tope de paginación de `GET /api/v1/clientes` (`size` máximo
  100, mismo límite que `GET /api/v1/pagos`); para un gimnasio pequeño o
  mediano (alcance del proyecto, ver `AGENTS.md`) esto cubre el caso de uso
  real. Paginar o buscar dentro del select queda fuera de este ticket.
- Ordenamiento de la tabla de pagos.
- Mostrar cuántos pagos tiene un cliente o un plan fuera de esta vista
  (pertenece al dashboard financiero, RF-16 solo pide listar/filtrar).

## Risks and Mitigations

- **Riesgo:** si el gimnasio tiene más de 100 clientes o planes, el select
  del formulario de registro no los mostrará todos (tope de `maxSize` en
  `backend/internal/services/clientes.go`/`planes.go`, reusado por pagos).
  **Mitigación:** documentado como Out of Scope; el proyecto está
  dimensionado para un gimnasio pequeño/mediano (ver `AGENTS.md`, sección
  "What this project is"). Si el negocio crece, un ticket futuro puede
  agregar búsqueda incremental al select sin tocar este ticket.
- **Riesgo:** el `cliente_id`/`plan_id` seleccionados en el formulario
  podrían no reflejar el estado real si la lista de clientes/planes cambió
  entre que se cargó el select y que se envía el formulario (p. ej. un
  cliente fue eliminado mientras tanto). **Mitigación:** el backend ya
  valida existencia de `cliente_id`/`plan_id` en `RegistrarPago` y responde
  400 `VALIDATION_ERROR` si no existen (AC-08) — el frontend no necesita
  revalidar por su cuenta, solo mostrar el error tal cual llega.
- **Riesgo (heredado, ya aceptado en FEAT-007/FEAT-008/FEAT-009/FEAT-010):**
  sin autenticación/autorización, cualquiera con acceso a la URL del
  frontend puede gestionar pagos. Aceptado explícitamente como fuera de
  alcance del proyecto (ver "What NOT to do" en `AGENTS.md`).

## Dependencies

- FEAT-010 (backend de pagos administrados) — debe estar mergeado y
  disponible; ya lo está (mergeado a `master`).
- FEAT-007 (frontend CRUD de clientes) y FEAT-009 (frontend CRUD de planes)
  — esta feature reutiliza sus funciones de listado (`api/clientes.ts`,
  `api/planes.ts`) para poblar los selects, y su estructura/convenciones de
  feature.
