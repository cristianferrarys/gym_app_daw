# Spec FEAT-011: Frontend de pagos administrados

| Field | Value |
|-------|-------|
| Ticket | FEAT-011 |
| PRD | docs/daw/prd/prd-FEAT-011.md |
| Tier | FEATURE |
| Date | 2026-08-26T22:40:00Z |
| Spec loops | 0 |

## Summary

Se agrega `frontend/src/features/pagos/` (nueva feature) que consume
`POST/GET /api/v1/pagos` y `DELETE /api/v1/pagos/:id` (FEAT-010). El
formulario de alta y el filtro de listado reutilizan `listarClientes`
(`features/clientes/api/clientes.ts`, extendida con un `size` opcional) y
`listarPlanes` (`features/planes/api/planes.ts`, sin cambios) para poblar
selects y para resolver `cliente_id`/`plan_id` a nombre en la tabla. Se
resuelve la colisión de nombre `Tab` en `App.tsx` (el literal `'pagos'` ya lo
usa el historial de socio) y se agrega una cuarta tab "Pagos".

## Coverage: PRD → blocks

| Requirement | Covered by |
|---|---|
| FR-01 | Block 2 |
| FR-02 | Block 1, Block 2 |
| FR-03 | Block 1, Block 3 |
| FR-04 | Block 1, Block 3 |
| FR-05 | Block 3 |
| FR-06 | Block 1, Block 3 |
| FR-07 | Block 1 |
| FR-08 | Block 4 |
| NFR-01 | Strategy: `api/pagos.ts` sigue el patrón de result types de `api/planes.ts` (el más reciente de los dos precedentes) — nunca lanza excepciones |
| NFR-02 | Strategy: TypeScript estricto en los 4 bloques, `tsc -b --noEmit` sin errores como parte de cada completion criterion |
| NFR-03 | Strategy: PascalCase para componentes, kebab-case para el resto, `usePagos.ts` para el hook — igual que `features/planes/` |
| NFR-04 | Block 1 (`eliminarPago`/`listarPagos` con filtro usan `encodeURIComponent`) |
| NFR-05 | Strategy: sin dependencias nuevas — `<input type="date">`, `<select>` y `window.confirm` nativos en los 4 bloques |
| NFR-06 | Block 1 (`listarClientes`/`listarPlanes` extendidas/reusadas, cero `fetch` nuevos fuera de `api/pagos.ts`) |

## Dependencies between blocks

Block 1 → Block 2, Block 3 (ambos consumen el hook `usePagos` y los tipos de
`api/pagos.ts`). Block 2 y Block 3 son independientes entre sí. Block 4
depende de que Block 3 exporte `PagosView`. Orden de ejecución: 1 → 2 → 3 → 4.

## Block 1 — API client + hook

**Files**
- `frontend/src/features/pagos/api/pagos.ts` (new) — cliente HTTP de pagos
  administrados.
- `frontend/src/features/pagos/hooks/usePagos.ts` (new) — único consumidor
  de `api/pagos.ts`, y orquestador de las cargas de clientes/planes para
  selects y lookups.
- `frontend/src/features/clientes/api/clientes.ts` (modified) — agrega un
  segundo parámetro opcional `size` a `listarClientes`.

**Logic**

`api/pagos.ts` define:

```ts
export interface Pago {
  id: string
  cliente_id: string
  plan_id: number
  monto: number
  fecha_pago: string
  metodo_pago: string
  fecha_vencimiento: string
}

export const PAGE_SIZE = 20
// Tope real del backend (services/pagos.go: maxSize) — usado también para
// pedir "todos" los clientes al poblar el select (NFR-06 del PRD).
export const CLIENTES_PLANES_SIZE = 100

export type ListarPagosResult =
  | { kind: 'ok'; data: Pago[]; total: number }
  | { kind: 'network_error' }
  | { kind: 'unknown_error' }

export async function listarPagos(
  page: number,
  clienteId?: string,
): Promise<ListarPagosResult>

export type RegistrarPagoResult =
  | { kind: 'ok'; pago: Pago }
  | { kind: 'validation_error'; message: string }
  | { kind: 'network_error' }
  | { kind: 'unknown_error' }

export async function registrarPago(datos: {
  cliente_id: string
  plan_id: number
  monto: number
  fecha_pago: string
  metodo_pago: 'efectivo' | 'tarjeta' | 'transferencia'
  fecha_vencimiento: string
}): Promise<RegistrarPagoResult>

export type EliminarPagoResult =
  | { kind: 'ok' }
  | { kind: 'not_found' }
  | { kind: 'network_error' }
  | { kind: 'unknown_error' }

export async function eliminarPago(id: string): Promise<EliminarPagoResult>
```

`listarPagos` construye la URL con `page`, `size=${PAGE_SIZE}` y, si
`clienteId` está presente, `cliente_id=${encodeURIComponent(clienteId)}`
(NFR-04). `eliminarPago` usa `encodeURIComponent(id)` en la URL, mismo
patrón que `planUrl`/`actualizarCliente`.

`usePagos.ts` es el único componente de la feature que llama a
`listarClientes`/`listarPlanes` además de `api/pagos.ts` — ningún componente
de Block 2/3 hace `fetch` directo. Al montarse (`cargarSelects`, invocado por
`PagosView` en un único `useEffect`), pide en paralelo
`listarClientes(1, CLIENTES_PLANES_SIZE)` y `listarPlanes()`, y guarda:

- `clientes: Cliente[]`, `planes: Plan[]` — para poblar los `<select>`.
- `clienteNombrePorId: Record<string, string>` y
  `planNombrePorId: Record<number, string>` — mapas derivados con
  `Object.fromEntries`, para que `FilaPago` (Block 3) resuelva nombres sin
  recibir los arrays completos. Un `cliente_id`/`plan_id` no encontrado en el
  mapa (cliente fuera de los primeros 100, riesgo ya aceptado en el PRD)
  resuelve a `` `#${id.slice(0, 8)}` `` en vez de romper la fila.
- `selectsError: string | null` y `selectsLoading: boolean` — AC-11: mientras
  `selectsLoading` es `true` o `selectsError` no es `null`, `FormularioPago`
  recibe `deshabilitado=true`.

Estado de pagos: `pagos: Pago[]`, `total: number`, `page: number`,
`clienteFiltro: string | null`, `loading: boolean`, `error: string | null`.
Acciones: `cargarPagina(page)` (recarga con el `clienteFiltro` actual),
`cambiarFiltro(clienteId: string | null)` (fija el filtro y recarga desde
`page=1`), `registrar(datos)` (FR-01, recarga la página actual al tener
éxito — AC-12) y `eliminar(id)` (FR-06, recarga al tener éxito o si
`not_found`, mismo criterio que `usePlanes.eliminar`).

`listarClientes` en `api/clientes.ts` cambia su firma a
`listarClientes(page: number, size: number = PAGE_SIZE)`, y el segundo
`fetch` usa `size` en vez de la constante fija. El único caller existente
(`useClientes.ts:46`, `listarClientes(page)`) sigue compilando sin cambios —
cambio aditivo, no rompe FEAT-006/007.

**API contract**

- `GET /api/v1/pagos?page={page}&size=20[&cliente_id={uuid}]` → 200
  `{ data: Pago[], total: number }` (Pago con `cliente_id`, distinto del DTO
  del historial de socio).
- `POST /api/v1/pagos` body `{ cliente_id, plan_id, monto, fecha_pago,
  metodo_pago, fecha_vencimiento }` → 201 `{ data: Pago }` | 400
  `VALIDATION_ERROR` (payload inválido O `cliente_id`/`plan_id` inexistente,
  mismo código — AC-08 del PRD).
- `DELETE /api/v1/pagos/{id}` → 200 (sin body relevante) | 404
  `PAGO_NOT_FOUND`.
- `GET /api/v1/clientes?page=1&size=100` → 200 `{ data: Cliente[], total }`
  (reuso, sin endpoint nuevo).
- `GET /api/v1/planes` → 200 `{ data: Plan[], total }` (reuso, sin endpoint
  nuevo).

**Error handling**

Falla de red (`fetch` lanza) → `network_error`. Status inesperado o body no
parseable → `unknown_error`. 400 con body `{error:{code,message}}` →
`validation_error` con el `message` del backend. 404 → `not_found`. El hook
nunca deja `pagos`/`clientes`/`planes` en un estado a medio actualizar: solo
reemplaza el estado cuando el fetch fue exitoso.

**Required tests**

- [ ] `pagos.test.ts`: `listarPagos` ok (sin filtro), ok (con
      `cliente_id`), `network_error`, `unknown_error` — valida AC-03/AC-04.
- [ ] `pagos.test.ts`: `registrarPago` 201 ok, 400 `validation_error`,
      `network_error`, `unknown_error` — valida AC-02/AC-08/AC-10.
- [ ] `pagos.test.ts`: `eliminarPago` 200 ok, 404 `not_found`,
      `network_error`, `unknown_error` — valida AC-06/AC-09/AC-10.
- [ ] `clientes.test.ts` (actualizado): `listarClientes(page, size)` envía
      el `size` explícito recibido, y `listarClientes(page)` sin segundo
      argumento sigue enviando `20` (regresión de FEAT-006/007) — valida
      NFR-06 sin romper el contrato existente.
- [ ] `usePagos.test.ts`: al montarse carga pagos + clientes + planes;
      `clienteNombrePorId`/`planNombrePorId` resuelven correctamente, y un
      id ausente cae al fallback `#xxxxxxxx` — valida FR-02/FR-03.
- [ ] `usePagos.test.ts`: `cambiarFiltro` resetea a `page=1` y vuelve a
      llamar `listarPagos` con el `cliente_id` nuevo — valida FR-04.
- [ ] `usePagos.test.ts`: `registrar`/`eliminar` recargan la página actual
      al tener éxito — valida AC-12.
- [ ] `usePagos.test.ts`: si `listarClientes` o `listarPlanes` fallan,
      `selectsError` queda seteado y `selectsLoading` en `false` — valida
      AC-11.

**Completion criterion**

`go`... n/a (frontend). `npx vitest run features/pagos/api features/pagos/hooks features/clientes/api` pasa sin fallos, y `npx tsc -b --noEmit` no reporta errores en los archivos nuevos/modificados.

## Block 2 — Formulario de registro

**Files**
- `frontend/src/features/pagos/components/FormularioPago.tsx` (new)
- `frontend/src/features/pagos/components/FormularioPago.module.css` (new)
- `frontend/src/features/pagos/components/FormularioPago.test.tsx` (new)

**Logic**

Consumidor puro de props (spec Block 1, mismo criterio que
`FormularioPlan`): no importa `usePagos` directamente.

```ts
interface FormularioPagoProps {
  clientes: Cliente[]
  planes: Plan[]
  deshabilitado: boolean // AC-11: true mientras selectsLoading o selectsError
  onRegistrar: (datos: DatosPago) => Promise<{ ok: boolean; message?: string }>
}
```

Campos: `<select>` de cliente (`option` por cada `Cliente`, value=`id`,
label=`nombre`), `<select>` de plan (`option` por cada `Plan`, value=`id`
como string, label=`nombre`), `<input type="number">` monto,
`<input type="date">` fecha de pago, `<select>` método de pago (efectivo /
tarjeta / transferencia), `<input type="date">` fecha de vencimiento.

`validarDatosPago` (función pura exportada, igual que `validarDatosPlan`):
monto > 0, `cliente_id`/`plan_id` no vacíos, `fecha_pago`/`fecha_vencimiento`
con formato `YYYY-MM-DD` (el `<input type="date">` ya lo garantiza en
navegadores modernos, pero se valida igual por si el valor llega vacío).
Éxito → limpia el formulario (mismo criterio que `FormularioPlan`). Fallo
(`validation_error`, `network_error`, `unknown_error`) → muestra
`resultado.message` y conserva los datos ingresados (AC-08/AC-10).

**Input validation**

- `monto`: número > 0 (mismo criterio que `validarDatosPlan.precio`).
- `cliente_id`/`plan_id`: no vacíos (el `<select>` sin `option` vacía por
  default fuerza una selección, pero se valida igual como defensa en
  profundidad).
- `fecha_pago`/`fecha_vencimiento`: no vacíos.

**Error handling**

- Validación local fallida (`validarDatosPago`) → mensaje inline, no se
  envía la request.
- `validation_error` (400 del backend) → mensaje del backend, datos
  conservados (AC-08).
- `network_error`/`unknown_error` → mensaje genérico ("No se pudo conectar
  con el servidor..." / "Ocurrió un error inesperado..."), datos
  conservados (AC-10). Mismo criterio que `FormularioPlan`.

**Required tests**

- [ ] `FormularioPago.test.tsx`: envía `onRegistrar` con los datos
      correctos (incluyendo `plan_id` como `number`, no string) al
      completar el formulario — valida AC-02.
- [ ] `FormularioPago.test.tsx`: `deshabilitado=true` deshabilita el botón
      de submit y los campos — valida AC-11.
- [ ] `FormularioPago.test.tsx`: `validation_error`/`network_error` muestran
      el mensaje y conservan los datos ingresados — valida AC-08/AC-10.
- [ ] `FormularioPago.test.tsx`: éxito limpia el formulario.

**Completion criterion**

`npx vitest run features/pagos/components/FormularioPago.test.tsx` pasa sin
fallos; `npx tsc -b --noEmit` sin errores.

## Block 3 — Tabla, filtro, paginación y vista contenedora

**Files**
- `frontend/src/features/pagos/components/FilaPago.tsx` (new)
- `frontend/src/features/pagos/components/TablaPagos.tsx` (new)
- `frontend/src/features/pagos/components/Paginacion.tsx` (new — copia
  literal de `features/clientes/components/Paginacion.tsx`, mismo criterio
  ya documentado ahí: sin carpeta `shared/` en el proyecto)
- `frontend/src/features/pagos/components/PagosView.tsx` (new)
- `frontend/src/features/pagos/components/*.module.css` (new, uno por
  componente con estilos propios)
- `frontend/src/features/pagos/components/{FilaPago,TablaPagos,PagosView}.test.tsx` (new)

**Logic**

`FilaPago` recibe un `Pago`, `clienteNombrePorId`, `planNombrePorId` y
`onEliminar`. Renderiza fecha de pago, monto, método de pago, fecha de
vencimiento, y los nombres resueltos de cliente/plan (fallback
`` `#${id.slice(0,8)}` `` si no están en el mapa). El botón "Eliminar" pide
`window.confirm` antes de invocar `onEliminar(pago.id)` (AC-07, mismo
patrón que `FilaPlan`/`FilaCliente`).

`TablaPagos` recibe `pagos: Pago[]`, los mapas de nombres, y `onEliminar`;
itera `FilaPago`. Si `pagos.length === 0`, muestra un mensaje ("No hay pagos
para este filtro" / "No hay pagos registrados").

Filtro por cliente: un `<select>` en `PagosView` (no un componente aparte —
un solo uso no justifica extraer uno), poblado con el mismo array
`clientes` del hook, con una opción "Todos los clientes" (`value=""`) que
llama `cambiarFiltro(null)`.

`PagosView` orquesta `usePagos()`: `useEffect` inicial dispara
`cargarSelects()` + `cargarPagina(1)`; renderiza `selectsError` y `error`
(el de listar/eliminar pagos) como mensajes visibles al tope de la vista —
mismo criterio que `PlanesView` — antes del filtro, `FormularioPago`,
`TablaPagos`, `Paginacion` (con `page`, `total`, `size=PAGE_SIZE`,
`onAnterior`/`onSiguiente` llamando `cargarPagina(page ± 1)`) y el resumen
`{total} pagos registrados`.

**Error handling**

- `eliminar` con `network_error`/`unknown_error` (fila de `FilaPago`) → el
  hook setea `error` (AC-10); `PagosView` lo muestra al tope de la vista sin
  desmontar la tabla ni el formulario — el pago que falló al borrarse sigue
  visible en la fila.
- `not_found` en `eliminar` → mismo tratamiento que `usePlanes`: el pago se
  quita igual de la tabla local (ya no existe en el backend) sin mostrar
  error.
- `listarPagos` con `network_error`/`unknown_error` → mismo `error` de
  arriba; la tabla anterior se conserva en pantalla (no se vacía) hasta el
  próximo `cargarPagina` exitoso.

**Required tests**

- [ ] `FilaPago.test.tsx`: renderiza los nombres resueltos vía los mapas, y
      el fallback `#xxxxxxxx` cuando el id no está en el mapa.
- [ ] `FilaPago.test.tsx`: "Eliminar" pide `window.confirm` y solo llama
      `onEliminar` si se confirma — valida AC-07.
- [ ] `TablaPagos.test.tsx`: renderiza una fila por pago, y el mensaje de
      vacío cuando `pagos=[]`.
- [ ] `PagosView.test.tsx`: al montarse llama `cargarSelects` y
      `cargarPagina(1)` — valida AC-01/AC-03.
- [ ] `PagosView.test.tsx`: seleccionar un cliente en el filtro llama
      `cambiarFiltro` con ese id — valida AC-04.
- [ ] `PagosView.test.tsx`: `Paginacion` deshabilita "Anterior" en la
      página 1 y "Siguiente" cuando `page*size >= total` — valida AC-05.
- [ ] `PagosView.test.tsx`: tras eliminar con éxito, el pago desaparece de
      la tabla sin recarga manual — valida AC-12.
- [ ] `PagosView.test.tsx`: si eliminar falla con `network_error`, se
      muestra el mensaje de error al tope de la vista y el pago sigue
      presente en la tabla — valida AC-10.

**Completion criterion**

`npx vitest run features/pagos/components` pasa sin fallos; `npx tsc -b
--noEmit` sin errores.

## Block 4 — Integración en App.tsx

**Files**
- `frontend/src/App.tsx` (modified)
- `frontend/src/App.test.tsx` (modified)

**Logic**

`type Tab = 'pagos' | 'clientes' | 'planes'` → `type Tab = 'historial' |
'pagos-admin' | 'clientes' | 'planes'`. El `useState<Tab>` inicial pasa de
`'pagos'` a `'historial'` (mismo tab activo por default que hoy — ningún
cambio de comportamiento visible en el arranque). El botón "Historial de
pagos" pasa a comparar contra `'historial'`. Se agrega un botón "Pagos"
(cuarto, entre "Historial de pagos" y "Clientes" — orden: Historial, Pagos,
Clientes, Planes) que compara contra `'pagos-admin'` y monta `<PagosView
/>`. La cadena `if/else if` de `vistaActiva` gana una rama más.

**Error handling**

N/A — este bloque es integración pura (routing por `useState`, sin fetch ni
input propio); todo manejo de error ya está resuelto dentro de `PagosView`
(Block 3).

**Required tests**

- [ ] `App.test.tsx`: el botón "Historial de pagos" sigue activo por
      default (`aria-pressed="true"`) — regresión de FEAT-005/007/009.
- [ ] `App.test.tsx`: el botón "Pagos" tiene `aria-pressed="true"` cuando
      está activo y `"false"` en los demás casos, mismo patrón que el test
      ya existente para "Planes" — valida AC-13.
- [ ] `App.test.tsx`: clickear "Pagos" monta `PagosView` (o un
      `data-testid`/texto que la identifique) y desmonta la vista anterior.

**Completion criterion**

`npx vitest run src/App.test.tsx` pasa sin fallos; `npx tsc -b --noEmit` sin
errores en todo el proyecto (no solo `features/pagos/`).

## Final verification

- Suite completa del frontend (`npx vitest run`) en verde, sin regresiones
  en `clientes`/`planes`/`historial-pagos`/`shell`.
- `npx tsc -b --noEmit` y `npx eslint src` sin errores.
- Cobertura ≥80% líneas/branches/funciones sobre todo `features/pagos/**` y
  sobre la firma extendida de `listarClientes`.
- Los 13 AC del PRD trazables a un test concreto (tabla de Coverage arriba +
  los tests listados por bloque).
- `/daw-security-sast` en verde antes de cerrar CODE.
