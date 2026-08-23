# Spec FEAT-009: Frontend CRUD de planes de membresía

| Field | Value |
|-------|-------|
| Ticket | FEAT-009 |
| PRD | docs/daw/prd/prd-FEAT-009.md |
| Tier | FEATURE |
| Date | 2026-08-23 |
| Spec loops | 1 |

## Summary

Se construye la feature `frontend/src/features/planes/` replicando el patrón ya validado en
`clientes/` (FEAT-007): una capa `api/` sin excepciones (result types discriminados), un hook de
estado (`usePlanes`) y componentes de presentación separados por responsabilidad (formulario, fila,
tabla, vista contenedora). A diferencia de `clientes/`, no hay paginación (el backend de FEAT-008
devuelve el listado completo) y el `id` de plan es `number`, no `string`. El borrado usa
`window.confirm()` nativo como paso de confirmación (sin dependencias nuevas). La vista se integra
en `App.tsx` extendiendo el tab switcher existente (`'pagos' | 'clientes'`) a un tercer valor
`'planes'`.

## Coverage: PRD → blocks

| Requirement | Covered by |
|---|---|
| FR-01 | Block 1, Block 2 |
| FR-02 | Block 1, Block 3 |
| FR-03 | Block 1, Block 3 |
| FR-04 | Block 1, Block 3 |
| FR-05 | Block 3 |
| FR-06 | Block 4 |
| NFR-01 | Strategy: `planes/api/planes.ts` replica 1:1 el patrón de result types de `clientes/api/clientes.ts` — funciones `async`, nunca `throw`, único punto que llama a `fetch` dentro de la feature (Block 1) |
| NFR-02 | Strategy: TypeScript estricto en todo el código nuevo, sin `any` en ningún archivo de `planes/` (todos los bloques) |
| NFR-03 | Strategy: componentes en PascalCase, resto de archivos en kebab-case salvo hooks (`useXxx.ts`), igual que `features/clientes/` (todos los bloques) |
| NFR-04 | Strategy: `encodeURIComponent(String(id))` en las URLs de `PUT`/`DELETE` de `api/planes.ts` (Block 1) |
| NFR-05 | Strategy: sin librerías nuevas — formulario y tabla con HTML nativo, confirmación de borrado vía `window.confirm()` nativo (todos los bloques) |

## Dependencies between blocks

Block 1 (api + hook) es prerequisito de Block 2 y Block 3, que consumen `usePlanes`. Block 2
(`FormularioPlan.tsx`) es prerequisito de Block 3, porque `FilaPlan.tsx` importa la función pura
`validarDatosPlan` exportada desde ahí. Block 4 depende de que `PlanesView.tsx` (Block 3) exista.
Orden de ejecución: 1 → 2 → 3 → 4.

## Block 1 — Capa de datos: api/planes.ts + usePlanes

**Files**
- `frontend/src/features/planes/api/planes.ts` (new) — cliente HTTP de planes
- `frontend/src/features/planes/api/planes.test.ts` (new)
- `frontend/src/features/planes/hooks/usePlanes.ts` (new) — hook de estado
- `frontend/src/features/planes/hooks/usePlanes.test.ts` (new)

**Logic**

`api/planes.ts` expone:
- `interface Plan { id: number; nombre: string; precio: number; duracion_dias: number }` — `id` es
  `number`, **no** `string` (a diferencia de `Cliente.id`); no copiar por inercia el tipo de
  `clientes.ts`.
- `listarPlanes(): Promise<ListarPlanesResult>` — `GET /api/v1/planes`. Éxito:
  `{ kind: 'ok', data: Plan[], total: number }` (mismo shape que `listarClientes`, aunque no haya
  paginación — el backend igual devuelve `total`).
- `crearPlan(datos: { nombre, precio, duracion_dias }): Promise<CrearPlanResult>` — `POST
  /api/v1/planes`. Éxito (201): `{ kind: 'ok', plan: Plan }`. Error 400: `{ kind:
  'validation_error', message }`.
- `actualizarPlan(id: number, datos): Promise<ActualizarPlanResult>` — `PUT
  /api/v1/planes/${encodeURIComponent(String(id))}`. Éxito (200): `{ kind: 'ok', plan: Plan }`.
  Error 400: `{ kind: 'validation_error', message }`. Error 404: `{ kind: 'not_found' }`.
- `eliminarPlan(id: number): Promise<EliminarPlanResult>` — `DELETE
  /api/v1/planes/${encodeURIComponent(String(id))}`. Éxito (200): `{ kind: 'ok' }`. Error 404:
  `{ kind: 'not_found' }`.
- Todas las funciones envuelven el `fetch` en `try/catch`: un error de red o una respuesta no
  parseable como JSON caen en `{ kind: 'network_error' }` o `{ kind: 'unknown_error' }` — nunca se
  lanza una excepción fuera de la función (mismo contrato que `clientes.ts`).
- **Mitigación R2 (threat model):** el `id` numérico se serializa con
  `encodeURIComponent(String(id))` en las cuatro llamadas que lo usan en la URL (`actualizarPlan`,
  `eliminarPlan`), defensa en profundidad aunque el origen del `id` sea siempre la propia API.

`hooks/usePlanes.ts` expone:
- Estado: `{ planes: Plan[], total: number, loading: boolean, error: string | null }`.
- `crear(datos)`, `actualizar(id, datos)`, `eliminar(id)`, `recargar()` — cada una llama a la
  función correspondiente de `api/planes.ts`, y en caso de `kind: 'ok'` **reemplaza el plan
  afectado (o la lista completa) con la respuesta del backend**, nunca con los datos que el
  formulario/fila tenían localmente — mitiga el riesgo documentado en el PRD de que el `id` quede
  desincronizado tras un update.
- En caso de `kind !== 'ok'`, setea `error` con un mensaje derivado del `kind` (sin filtrar detalles
  internos), sin lanzar excepciones ni romper el estado existente.

**API contract**

Ya implementado en FEAT-008 (`backend/internal/handlers/planes.go`, `backend/internal/router/router.go:44-47`). Este bloque solo consume:

| Method + path | Request | Response 2xx | Errores |
|---|---|---|---|
| `POST /api/v1/planes` | `{ nombre, precio, duracion_dias }` | 201 `{ data: Plan }` | 400 `VALIDATION_ERROR` |
| `GET /api/v1/planes` | — | 200 `{ data: Plan[], total: number }` | — |
| `PUT /api/v1/planes/:id` | `{ nombre, precio, duracion_dias }` | 200 `{ data: Plan }` | 400 `VALIDATION_ERROR`, 404 `PLAN_NOT_FOUND` |
| `DELETE /api/v1/planes/:id` | — | 200 | 404 `PLAN_NOT_FOUND` |

Auth: ninguna (riesgo aceptado R1 del threat model, heredado de FEAT-001/006/007/008).

**Input validation**

Este bloque no valida input de usuario directamente (eso vive en Block 2, `validarDatosPlan`); solo
serializa lo que recibe hacia la API.

**Error handling**

- 400 → `{ kind: 'validation_error', message }` con el mensaje del backend.
- 404 (solo `actualizarPlan`/`eliminarPlan`) → `{ kind: 'not_found' }`.
- Error de red / timeout / respuesta no JSON → `{ kind: 'network_error' }` o `{ kind:
  'unknown_error' }`, capturado en `try/catch`, nunca propagado como excepción.

**Required tests**

- [ ] `listarPlanes` devuelve `{ kind: 'ok', data, total }` con un listado no vacío — valida AC-02
- [ ] `crearPlan` devuelve `{ kind: 'ok', plan }` en 201 — valida AC-01
- [ ] `crearPlan` devuelve `{ kind: 'validation_error' }` en 400 — valida AC-05
- [ ] `actualizarPlan` devuelve `{ kind: 'ok', plan }` en 200 — valida AC-03
- [ ] `actualizarPlan`/`eliminarPlan` devuelven `{ kind: 'not_found' }` en 404 — valida AC-06
- [ ] `actualizarPlan`/`eliminarPlan` codifican el `id` con `encodeURIComponent` en la URL — valida NFR-04
- [ ] `eliminarPlan` devuelve `{ kind: 'ok' }` en 200 — valida AC-04
- [ ] cualquier función de `api/planes.ts` devuelve `{ kind: 'network_error' }` ante un fetch que
      rechaza — valida AC-07
- [ ] `usePlanes.crear/actualizar/eliminar` reemplazan el estado con la respuesta del backend, no
      con los datos locales del formulario/fila — valida el riesgo documentado en el PRD
- [ ] `usePlanes` setea `error` sin lanzar excepción ante un `kind` de error — sad path

**Completion criterion**

`planes.test.ts` y `usePlanes.test.ts` pasan en verde; `api/planes.ts` no importa nada de React ni
de los componentes; ninguna función lanza una excepción no capturada en sus tests.

## Block 2 — Formulario de alta

**Files**
- `frontend/src/features/planes/components/FormularioPlan.tsx` (new)
- `frontend/src/features/planes/components/FormularioPlan.module.css` (new)
- `frontend/src/features/planes/components/FormularioPlan.test.tsx` (new)

**Logic**

- Formulario controlado con tres campos: `nombre` (texto), `precio` (numérico, `> 0`),
  `duracion_dias` (entero, `> 0`).
- Exporta la función pura `export function validarDatosPlan(datos): string | null` (devuelve el
  mensaje de error o `null` si es válido) — **mismo patrón que `FormularioAltaCliente.tsx` exporta
  `validarDatosCliente`** — para que `FilaPlan.tsx` (Block 3) la reutilice en el modo de edición
  inline sin duplicar las reglas.
- Al enviar, llama a la prop `onCrear(datos)` (inyectada desde `PlanesView`, que a su vez llama a
  `usePlanes().crear`). Si la promesa resuelve con `kind: 'validation_error'`, muestra
  `message` y **conserva los valores ingresados en los inputs** (AC-05) — no limpia el formulario
  en ese caso.
- Si la creación resuelve con `kind: 'ok'`, limpia el formulario.
- **Mitigación R3 (threat model):** ningún dato se renderiza con `dangerouslySetInnerHTML`; todo
  pasa por JSX estándar (mensajes de error incluidos).

**Input validation**

- `nombre`: requerido, no vacío tras `trim()`.
- `precio`: requerido, numérico, `> 0`.
- `duracion_dias`: requerido, entero, `> 0`.
- La validación de `validarDatosPlan` corre en el cliente **antes** de llamar a `onCrear` (evita un
  round-trip innecesario), pero el backend sigue siendo la fuente de verdad — un 400 del backend se
  maneja igual que un error de validación local.

**Error handling**

- Error de validación local (client-side) → mensaje inline, no se envía la request.
- `validation_error` del backend → mensaje inline con el texto del backend, datos conservados.
- `network_error`/`unknown_error` → mensaje genérico ("No se pudo completar la operación"), datos
  conservados (mismo criterio que `validation_error`, para no forzar a retipear).

**Required tests**

- [ ] envía `onCrear` con los datos del formulario cuando son válidos — valida AC-01
- [ ] `validarDatosPlan` rechaza `nombre` vacío, `precio <= 0`, `duracion_dias <= 0` — sad path
- [ ] muestra el mensaje de error y conserva los datos ingresados cuando `onCrear` resuelve
      `validation_error` — valida AC-05
- [ ] limpia el formulario cuando `onCrear` resuelve `ok` — valida AC-01
- [ ] muestra un mensaje genérico y conserva los datos ingresados cuando `onCrear` resuelve
      `network_error` o `unknown_error` — sad path (AC-07)
- [ ] no usa `dangerouslySetInnerHTML` en ningún punto — valida mitigación R3

**Completion criterion**

`FormularioPlan.test.tsx` pasa en verde; `validarDatosPlan` está exportada y es una función pura
(sin efectos secundarios, sin acceso a `fetch` ni al DOM).

## Block 3 — Tabla, fila editable y vista contenedora

**Files**
- `frontend/src/features/planes/components/FilaPlan.tsx` (new)
- `frontend/src/features/planes/components/FilaPlan.module.css` (new)
- `frontend/src/features/planes/components/FilaPlan.test.tsx` (new)
- `frontend/src/features/planes/components/TablaPlanes.tsx` (new)
- `frontend/src/features/planes/components/TablaPlanes.module.css` (new)
- `frontend/src/features/planes/components/TablaPlanes.test.tsx` (new)
- `frontend/src/features/planes/components/PlanesView.tsx` (new)
- `frontend/src/features/planes/components/PlanesView.module.css` (new)
- `frontend/src/features/planes/components/PlanesView.test.tsx` (new)

**Logic**

`FilaPlan.tsx`:
- Modo lectura: muestra `nombre`, `precio`, `duracion_dias` como texto JSX (sin
  `dangerouslySetInnerHTML`), con botones "editar" y "eliminar".
- Modo edición inline: reutiliza `validarDatosPlan` (importada de `FormularioPlan.tsx`) para
  validar antes de llamar a `onActualizar(id, datos)`. Si `onActualizar` resuelve
  `validation_error`, muestra el mensaje del backend y **mantiene la fila en modo edición con los
  datos ingresados** — mismo criterio que `FormularioPlan` en creación (AC-05 aplica también al
  flujo de edición, no solo al de alta).
- Botón "eliminar": al hacer click, ejecuta `window.confirm('¿Eliminar el plan "{nombre}"?')`
  **antes** de llamar a `onEliminar(id)` — si el usuario cancela, no se emite ningún `DELETE`
  (AC-08, mitigación R5 del threat model).
- Si `onActualizar`/`onEliminar` resuelven `kind: 'not_found'`, muestra un mensaje de que el plan
  ya no existe y dispara `onRefrescar()` (prop inyectada desde `PlanesView`) para que la tabla se
  actualice (AC-06).

`TablaPlanes.tsx`:
- Sin paginación (a diferencia de `TablaClientes.tsx`) — recibe `planes: Plan[]` completo y
  renderiza un `FilaPlan` por cada uno.

`PlanesView.tsx`:
- Usa `usePlanes()` para obtener estado y operaciones.
- Compone `FormularioPlan` (pasa `onCrear={crear}`) + `TablaPlanes` (pasa `planes`, `onActualizar`,
  `onEliminar`, `onRefrescar={recargar}`).
- Tras cualquier `crear`/`actualizar`/`eliminar` exitoso, la tabla se refresca automáticamente
  porque `usePlanes` actualiza su propio estado con la respuesta del backend — no requiere recarga
  de página (AC-09).
- Si `error` del hook es `network_error`/`unknown_error`, muestra un mensaje genérico sin desmontar
  la tabla ni el formulario — la vista queda en un estado consistente (AC-07).
- Llama a `recargar()` (que invoca `listarPlanes`) al montarse (AC-02).

**Error handling**

- `not_found` en editar/eliminar → mensaje + refresco automático de la tabla (AC-06).
- `validation_error` en editar (`FilaPlan`) → mensaje del backend, fila permanece en modo edición
  con los datos ingresados, sin perder el cambio (AC-05, mismo criterio que Block 2 en creación).
- `network_error`/`unknown_error` en cualquier operación → mensaje genérico, vista no rota
  (AC-07).
- Cancelación de `window.confirm()` → no se emite el `DELETE`, no hay cambio de estado ni mensaje
  de error (es un flujo normal, no una falla).

**Required tests**

- [ ] `PlanesView` llama a `listarPlanes` (vía `usePlanes`) al montarse y muestra los planes
      devueltos — valida AC-02
- [ ] editar un plan y guardar llama a `onActualizar` con los datos correctos — valida AC-03
- [ ] muestra el mensaje de error y mantiene la fila en modo edición cuando `onActualizar`
      resuelve `validation_error` — valida AC-05 (flujo de edición)
- [ ] eliminar un plan pide confirmación vía `window.confirm` antes de llamar a `onEliminar` —
      valida AC-08
- [ ] si `window.confirm` devuelve `false`, no se llama a `onEliminar` — sad path de AC-08
- [ ] tras crear/actualizar/eliminar con éxito, la tabla refleja el cambio sin recarga de página —
      valida AC-09
- [ ] `not_found` en editar/eliminar muestra mensaje y refresca la tabla — valida AC-06
- [ ] `network_error`/`unknown_error` muestra mensaje genérico sin desmontar la vista — valida AC-07
- [ ] `TablaPlanes` no renderiza controles de paginación — valida FR-02 (sin paginación)
- [ ] ningún componente de este bloque usa `dangerouslySetInnerHTML` — valida mitigación R3

**Completion criterion**

Los tres archivos `.test.tsx` de este bloque pasan en verde; `TablaPlanes` no importa ni usa
ningún componente de paginación; `FilaPlan` importa `validarDatosPlan` desde `FormularioPlan.tsx`
en vez de reimplementarla.

## Block 4 — Integración en App.tsx

**Files**
- `frontend/src/App.tsx` (modified)
- `frontend/src/App.test.tsx` (modified)

**Logic**

- Extiende `type Tab = 'pagos' | 'clientes'` a `type Tab = 'pagos' | 'clientes' | 'planes'`.
- Agrega un tercer botón en el `<nav>` existente ("Planes"), con el mismo patrón `aria-pressed` que
  los dos botones actuales.
- Cambia el render condicional (hoy un ternario de 2 ramas) a un `if/else`/switch de 3 ramas que
  incluye `<PlanesView />` cuando `tab === 'planes'` — sin introducir `react-router` ni ninguna
  dependencia nueva (AC-10).

**Error handling**

No aplica — este bloque no maneja errores de red, solo composición de vistas ya validadas en los
bloques anteriores.

**Required tests**

- [ ] el botón "Planes" tiene `aria-pressed="true"` cuando `tab === 'planes'` y `"false"` en caso
      contrario — valida AC-10
- [ ] activar el tab "Planes" desmonta la vista previamente activa (pagos o clientes) y monta
      `PlanesView` — valida AC-10
- [ ] volver a "Clientes" o "Pagos" desde "Planes" desmonta `PlanesView` y monta la vista
      correspondiente — regresión sobre el comportamiento existente

**Completion criterion**

`App.test.tsx` pasa en verde con los 3 tabs cubiertos; `App.tsx` sigue sin importar `react-router`
ni ninguna librería de routing.

## Final verification

- Los 4 bloques implementados, con sus tests en verde (`npm run test` en `frontend/`).
- `tsc -b --noEmit` sin errores (TypeScript estricto, sin `any` en `features/planes/`).
- `daw-security-sast` en verde — sin `dangerouslySetInnerHTML`, sin URL sin `encodeURIComponent`
  para el `id`.
- Los 10 AC del PRD (AC-01 a AC-10) verificables manualmente contra la UI corriendo (`npm run dev`
  en `frontend/` + backend en Docker Compose).
- `App.tsx` renderiza los 3 tabs (Pagos, Clientes, Planes) sin router y sin dependencias nuevas.
