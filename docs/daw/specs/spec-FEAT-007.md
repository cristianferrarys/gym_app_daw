# Spec FEAT-007: Frontend — CRUD de clientes

| Field | Value |
|-------|-------|
| Ticket | FEAT-007 |
| PRD | docs/daw/prd/prd-FEAT-007.md |
| Tier | FEATURE |
| Date | 2026-08-13 |
| Spec loops | 0 |

## Summary

Se agrega la feature `frontend/src/features/clientes/`, con la misma subestructura que
`historial-pagos/` (`api/`, `hooks/`, `components/`). Un único módulo `api/clientes.ts` habla con
los cuatro endpoints ya existentes del backend (FEAT-006); un único hook `useClientes` consume ese
módulo y expone estado + acciones; los componentes (formulario de alta, tabla con edición/cambio de
estado inline por fila, paginación) son consumidores puros del hook. `App.tsx` gana un estado local
de tabs (sin router) para alternar entre `HistorialPagosView` y la nueva `ClientesView`, ambas
montadas dentro del mismo `AppShell`. No se toca el backend en ningún bloque.

## Coverage: PRD → blocks

| Requirement | Covered by |
|---|---|
| FR-01 | Block 1, Block 2 |
| FR-02 | Block 2 |
| FR-03 | Block 1, Block 3 |
| FR-04 | Block 1, Block 3 |
| FR-05 | Block 1, Block 3 |
| FR-06 | Block 1, Block 3 |
| FR-07 | Block 2 |
| FR-08 | Block 1, Block 3 |
| NFR-01 | Strategy: cada bloque crea archivos únicamente bajo `frontend/src/features/clientes/{api,hooks,components}/`, replicando la estructura de `historial-pagos/`. |
| NFR-02 | Strategy: `tsconfig.json` del frontend ya tiene `strict: true` (heredado de FEAT-003); ningún archivo nuevo declara `any` — los tipos de request/response de Block 1 tipan todo el árbol. |
| NFR-03 | Strategy: el hook nunca construye su propio texto de error — cuando la API responde `error.message`, ese string se guarda tal cual en el estado y es lo único que los componentes muestran (Block 1, Block 3). |
| NFR-04 | Strategy: el CSS de Block 2 y Block 3 consume únicamente `var(--token)` de `frontend/src/styles/tokens.css` (mismo mecanismo que `historial-pagos`), aplicado durante CODE con la skill `frontend-design`. |
| NFR-05 | Strategy: `api/clientes.ts` (Block 1) reusa literalmente el patrón de `api/pagos.ts` — `import.meta.env.VITE_API_BASE_URL`, `fetch` nativo, sin cliente HTTP nuevo. |

## Dependencies between blocks

- Block 2 y Block 3 dependen de Block 1 (consumen `useClientes` y los tipos de `api/clientes.ts`).
- Block 3 depende de Block 2 (`ClientesView` monta `FormularioAltaCliente` y `Paginacion`, ambos
  construidos en Block 2).
- Block 4 depende de Block 3 (`App.tsx` monta `ClientesView`).
- Orden de ejecución: Block 1 → Block 2 → Block 3 → Block 4.

## Block 1 — API client + hook (capa de datos)

**Files**
- `frontend/src/features/clientes/api/clientes.ts` (new)
- `frontend/src/features/clientes/api/clientes.test.ts` (new)
- `frontend/src/features/clientes/hooks/useClientes.ts` (new)
- `frontend/src/features/clientes/hooks/useClientes.test.ts` (new)

**Logic**

`api/clientes.ts` es el único módulo de la feature que llama a `fetch` (mismo principio que
`historial-pagos/api/pagos.ts`). Expone:

```ts
export interface Cliente {
  id: string
  nombre: string
  email: string
  telefono: string
  codigo_acceso: string
  estado: 'activo' | 'inactivo' | 'moroso'
}

export const PAGE_SIZE = 20

// POST /api/v1/clientes
export type CrearClienteResult =
  | { kind: 'ok'; data: Cliente }
  | { kind: 'validation_error'; message: string }
  | { kind: 'email_duplicado'; message: string }
  | { kind: 'error' }
export async function crearCliente(datos: { nombre: string; email: string; telefono: string }): Promise<CrearClienteResult>

// GET /api/v1/clientes?page=&size=
export type ListarClientesResult =
  | { kind: 'ok'; data: Cliente[]; total: number }
  | { kind: 'error' }
export async function listarClientes(page: number): Promise<ListarClientesResult>

// PUT /api/v1/clientes/:id
export type ActualizarClienteResult =
  | { kind: 'ok'; data: Cliente }
  | { kind: 'validation_error'; message: string }
  | { kind: 'not_found' }
  | { kind: 'email_duplicado'; message: string }
  | { kind: 'error' }
export async function actualizarCliente(id: string, datos: { nombre: string; email: string; telefono: string }): Promise<ActualizarClienteResult>

// PATCH /api/v1/clientes/:id/estado
export type CambiarEstadoResult =
  | { kind: 'ok'; data: Cliente }
  | { kind: 'not_found' }
  | { kind: 'error' }
export async function cambiarEstadoCliente(id: string, estado: Cliente['estado']): Promise<CambiarEstadoResult>
```

Cada función: construye la URL con `${import.meta.env.VITE_API_BASE_URL}/api/v1/clientes...`,
usa `encodeURIComponent(id)` en las rutas con `:id`, envuelve el `fetch` en `try/catch` (nunca deja
escapar una excepción — igual que `fetchHistorialPagos`), y mapea el `status` HTTP + `error.code`
del envelope a la variante de resultado correspondiente. `data: Cliente` (objeto único) para
`crearCliente`/`actualizarCliente`/`cambiarEstadoCliente`; `data: Cliente[]` + `total` real solo
para `listarClientes` — el `total: 0` que el backend devuelve en los otros tres endpoints se
descarta explícitamente (no se propaga al llamador, para que nadie lo confunda con un total real).

`hooks/useClientes.ts` es el único consumidor de `api/clientes.ts` — ningún componente hace `fetch`
directo. Estado como objeto único:

```ts
export type ClientesStatus = 'idle' | 'loading' | 'empty' | 'success' | 'error'

interface ClientesState {
  status: ClientesStatus
  clientes: Cliente[]
  total: number
  page: number
  errorMessage: string | null
}
```

Acciones expuestas, todas memoizadas con `useCallback`:
- `cargar(page = 1)`: llama a `listarClientes`, actualiza `clientes`/`total`/`page`/`status`.
- `irAPagina(page)`: alias de `cargar(page)` (no hay búsqueda previa que recordar, a diferencia de
  `useHistorialPagos` — el listado se carga completo desde el montaje).
- `crear(datos)`: llama a `crearCliente`; en `ok`, vuelve a llamar a `cargar(state.page)` para
  refrescar el listado (FR-08) y retorna `{ok: true}`; en cualquier variante de error retorna
  `{ok: false, message}` sin tocar el listado en pantalla (el formulario decide qué hacer con el
  mensaje — Block 2).
- `editar(id, datos)`: llama a `actualizarCliente`; en `ok`, reemplaza ese cliente dentro de
  `state.clientes` in place (sin refetch completo) y retorna `{ok: true}`; en `not_found`, lo quita
  de `state.clientes` (AC-07) y retorna `{ok: false, message: 'not_found'}`; en cualquier otro error
  retorna `{ok: false, message}` sin modificar la lista.
- `cambiarEstado(id, estado)`: mismo patrón que `editar` — `ok` reemplaza la fila, `not_found` la
  quita, otro error no toca la lista.

`crear`/`editar`/`cambiarEstado` devuelven una promesa con el resultado (no lo guardan solo en
estado interno) para que los componentes de Block 2/3 puedan decidir su propio flujo de UI (limpiar
formulario, cerrar modo edición, etc.) sin tener que inspeccionar el estado global del hook.

**API contract (consumido, no modificado)**

- `POST /api/v1/clientes` → body `{nombre, email, telefono}` → `201 {data: Cliente, total: 0}` |
  `400 {error:{code:"VALIDATION_ERROR", message}}` | `409
  {error:{code:"EMAIL_DUPLICADO", message}}` | `500 {error:{code:"INTERNAL_ERROR", message}}`.
- `GET /api/v1/clientes?page=&size=` → `200 {data: Cliente[], total: N}` |
  `500 {error:{code:"INTERNAL_ERROR", message}}`. El frontend siempre envía `size=20` explícito
  (`PAGE_SIZE`) y nunca envía valores fuera de rango — el clamping del backend
  (`defaultPage=1, defaultSize=20, maxSize=100`) es una red de seguridad, no algo que el frontend
  dependa de disparar.
- `PUT /api/v1/clientes/:id` → body `{nombre, email, telefono}` → `200 {data: Cliente, total: 0}` |
  `400 VALIDATION_ERROR` (incl. id no-UUID) | `404 CLIENTE_NOT_FOUND` | `409 EMAIL_DUPLICADO` |
  `500 INTERNAL_ERROR`.
- `PATCH /api/v1/clientes/:id/estado` → body `{estado}` → `200 {data: Cliente, total: 0}` |
  `400 VALIDATION_ERROR` (incl. id no-UUID o estado fuera de whitelist) | `404 CLIENTE_NOT_FOUND` |
  `500 INTERNAL_ERROR`.
- Auth: ninguna — fuera de alcance del proyecto (ver `AGENTS.md`).

**Input validation**

- Esta capa no valida — reenvía tal cual lo que le pasan los componentes. La validación de formato
  (email, campos requeridos) vive en Block 2 (FR-07), antes de invocar `crear`/`editar`.

**Error handling**

- Cualquier `fetch` que arroja (red caída, DNS, CORS) → `{kind: 'error'}` en las cuatro funciones,
  sin detalle interno.
- `400` con `code: "VALIDATION_ERROR"` → `{kind: 'validation_error', message}` (crear/editar) — se
  espera que sea infrecuente porque Block 2 ya valida en cliente, pero puede ocurrir igual (ej.
  backend más estricto que el frontend en algún borde).
- `409` con `code: "EMAIL_DUPLICADO"` → `{kind: 'email_duplicado', message}` (crear/editar).
- `404` con `code: "CLIENTE_NOT_FOUND"` → `{kind: 'not_found'}` (editar/cambiar estado).
- `500` o cualquier otro status no contemplado → `{kind: 'error'}`.

**Required tests**

- [ ] `crearCliente` devuelve `{kind:'ok', data}` en 201 — valida AC-01.
- [ ] `crearCliente` devuelve `{kind:'email_duplicado', message}` en 409 — valida AC-02.
- [ ] `crearCliente` devuelve `{kind:'validation_error', message}` en 400.
- [ ] `crearCliente` devuelve `{kind:'error'}` en 500 y en fallo de red — valida AC-10.
- [ ] `listarClientes` devuelve `{kind:'ok', data, total}` en 200 con `page`/`size=20` en la URL —
      valida AC-04.
- [ ] `listarClientes` devuelve `{kind:'error'}` en 500 y en fallo de red.
- [ ] `actualizarCliente` devuelve `{kind:'ok', data}` en 200 — valida AC-06.
- [ ] `actualizarCliente` devuelve `{kind:'not_found'}` en 404 — valida AC-07.
- [ ] `actualizarCliente` devuelve `{kind:'email_duplicado', message}` en 409.
- [ ] `actualizarCliente` devuelve `{kind:'validation_error', message}` en 400.
- [ ] `actualizarCliente` devuelve `{kind:'error'}` en 500 y en fallo de red.
- [ ] `cambiarEstadoCliente` devuelve `{kind:'ok', data}` en 200 — valida AC-08.
- [ ] `cambiarEstadoCliente` devuelve `{kind:'not_found'}` en 404 — valida AC-07.
- [ ] `cambiarEstadoCliente` devuelve `{kind:'error'}` en 500 y en fallo de red.
- [ ] las cuatro funciones aplican `encodeURIComponent` al `id` que reciben.
- [ ] `useClientes().cargar(1)` transiciona `idle → loading → success` y guarda `clientes`/`total`
      — valida AC-04.
- [ ] `useClientes().cargar(1)` transiciona a `status: 'empty'` cuando `data` viene vacío.
- [ ] `useClientes().irAPagina(2)` llama a `listarClientes` con `page=2` y reemplaza `clientes` —
      valida AC-05.
- [ ] `useClientes().crear(datos)` en éxito dispara un refetch de la página actual — valida FR-08.
- [ ] `useClientes().crear(datos)` en error devuelve `{ok:false, message}` sin modificar `clientes`.
- [ ] `useClientes().editar(id, datos)` en éxito reemplaza esa fila en `clientes` sin refetch
      completo — valida AC-06.
- [ ] `useClientes().editar(id, datos)` en `not_found` quita esa fila de `clientes` — valida AC-07.
- [ ] `useClientes().cambiarEstado(id, estado)` en éxito reemplaza esa fila — valida AC-08.
- [ ] `useClientes().cambiarEstado(id, estado)` en `not_found` quita esa fila — valida AC-07.

**Completion criterion**

Los 21 tests listados arriba pasan (`npm test -- clientes`); `tsc -b --noEmit` no reporta errores
en los cuatro archivos nuevos.

---

## Block 2 — Formulario de alta y paginación

**Files**
- `frontend/src/features/clientes/components/FormularioAltaCliente.tsx` (new)
- `frontend/src/features/clientes/components/FormularioAltaCliente.module.css` (new)
- `frontend/src/features/clientes/components/FormularioAltaCliente.test.tsx` (new)
- `frontend/src/features/clientes/components/Paginacion.tsx` (new)
- `frontend/src/features/clientes/components/Paginacion.module.css` (new)
- `frontend/src/features/clientes/components/Paginacion.test.tsx` (new)

**Logic**

`FormularioAltaCliente` recibe una prop `onSubmit: (datos: {nombre, email, telefono}) =>
Promise<{ok: boolean; message?: string}>` (inyectada por `ClientesView` en Block 3, atada a
`useClientes().crear`) — el componente no importa el hook directamente, para poder testearlo con un
mock trivial. Maneja su propio estado local de campos + errores de validación de cliente. Al
confirmar:
1. Valida en cliente (FR-07): `nombre` y `telefono` no vacíos, `email` con formato válido
   (regex simple `/^[^\s@]+@[^\s@]+\.[^\s@]+$/`, consistente con lo que el backend exige vía
   `binding:"email"`). Si falla, bloquea el envío y muestra el error debajo del campo — no llama a
   `onSubmit` (AC-03).
2. Si pasa, llama a `onSubmit(datos)`. En `{ok: true}`: limpia el formulario y muestra una
   confirmación de éxito **genérica, sin `codigo_acceso`** (FR-02, AC-01) — el texto es del tipo
   "Cliente creado correctamente", nunca incluye el DTO de respuesta.
3. En `{ok: false, message}`: muestra `message` (el texto que ya viene del backend, sin adornarlo —
   NFR-03) y **mantiene los datos tipeados** en los campos (AC-02) para que el administrador pueda
   corregir sin volver a escribir todo.

`Paginacion` es una copia literal, sin estado propio, del componente ya existente en
`historial-pagos/components/Paginacion.tsx` (mismas props: `page`, `total`, `size`,
`onAnterior`, `onSiguiente`; mismo cálculo de `disabled`). **Decisión de diseño:** se duplica en
vez de importarse cruzando features, porque el proyecto no tiene hoy ninguna carpeta
`shared/`/`common/` — introducirla para un componente de 25 líneas sería una abstracción nueva no
pedida por ningún requisito (ver "no diseñar para necesidades hipotéticas", `AGENTS.md`); si un
tercer consumidor apareciera en un ticket futuro, ahí se justificaría extraerlo.

**Input validation**

- `nombre`: requerido, no vacío tras `trim()`.
- `telefono`: requerido, no vacío tras `trim()`.
- `email`: requerido, debe matchear `/^[^\s@]+@[^\s@]+\.[^\s@]+$/`.
- Los tres se validan antes de llamar a `onSubmit` — nunca se dispara la petición con datos
  inválidos conocidos en cliente (AC-03).

**Error handling**

- Error de validación de cliente (campo vacío o email mal formado) → mensaje inline debajo del
  campo correspondiente, formulario no se envía.
- `onSubmit` resuelve `{ok:false, message}` (viene de `EMAIL_DUPLICADO`, `VALIDATION_ERROR` o
  `error` genérico de Block 1) → mensaje mostrado arriba del formulario, campos NO se limpian
  (AC-02, AC-10).

**Required tests**

- [ ] `FormularioAltaCliente`: completar los tres campos válidos y confirmar llama a `onSubmit` con
      el payload exacto — valida AC-01.
- [ ] `FormularioAltaCliente`: confirmar con `onSubmit` resolviendo `{ok:true}` limpia los campos y
      muestra la confirmación de éxito, sin ningún texto de `codigo_acceso` en el DOM — valida
      FR-02/AC-01.
- [ ] `FormularioAltaCliente`: confirmar con `onSubmit` resolviendo `{ok:false, message:"..."}`
      muestra ese mensaje y NO limpia los campos — valida AC-02.
- [ ] `FormularioAltaCliente`: email con formato inválido bloquea el envío y `onSubmit` no se
      llama — valida AC-03.
- [ ] `FormularioAltaCliente`: `nombre`/`telefono` vacíos bloquean el envío y `onSubmit` no se
      llama.
- [ ] `Paginacion`: botón "Anterior" deshabilitado cuando `page === 1`.
- [ ] `Paginacion`: botón "Siguiente" deshabilitado cuando `page * size >= total`.
- [ ] `Paginacion`: click en "Siguiente"/"Anterior" invoca `onSiguiente`/`onAnterior`.

**Completion criterion**

Los 8 tests listados pasan; ambos componentes renderizan usando únicamente `var(--token)` del
stylesheet global (ninguna clase con color/tamaño hardcodeado).

---

## Block 3 — Tabla de clientes (edición y cambio de estado inline) + vista orquestadora

**Files**
- `frontend/src/features/clientes/components/FilaCliente.tsx` (new)
- `frontend/src/features/clientes/components/FilaCliente.module.css` (new)
- `frontend/src/features/clientes/components/FilaCliente.test.tsx` (new)
- `frontend/src/features/clientes/components/TablaClientes.tsx` (new)
- `frontend/src/features/clientes/components/TablaClientes.module.css` (new)
- `frontend/src/features/clientes/components/TablaClientes.test.tsx` (new)
- `frontend/src/features/clientes/components/ClientesView.tsx` (new)
- `frontend/src/features/clientes/components/ClientesView.module.css` (new)
- `frontend/src/features/clientes/components/ClientesView.test.tsx` (new)

**Logic**

`FilaCliente` renderiza una `<tr>` con dos modos, controlados por un `useState<boolean>` local
(`editando`) — es el único componente de la feature con estado propio, y es puramente de
presentación de modo UI (no de datos de negocio):
- **Modo lectura:** muestra `nombre`, `email`, `telefono`, `codigo_acceso`, `estado`; un botón
  "Editar" (activa `editando`); un `<select>` de estado con exactamente las tres `<option>`
  `activo`/`inactivo`/`moroso` (AC-09) que, al cambiar, llama directo a
  `onCambiarEstado(cliente.id, nuevoEstado)` — sin paso de confirmación adicional, ya que el propio
  `<select>` es la confirmación (RF-08 del PRD original agrupa esto como una acción rápida).
- **Modo edición:** reemplaza `nombre`/`email`/`telefono` por inputs editables + botones
  "Guardar"/"Cancelar". "Guardar" llama a `onGuardar(cliente.id, {nombre, email, telefono})`; si la
  promesa resuelve `{ok:true}`, vuelve a modo lectura; si resuelve `{ok:false, message}`, muestra el
  mensaje inline en la fila y permanece en modo edición (AC-02, aplicado a edición). "Cancelar"
  descarta los cambios locales y vuelve a modo lectura sin llamar a nada.
- Igual que `TablaPagos`, todo el contenido va como texto JSX — prohibido `dangerouslySetInnerHTML`
  (mismo threat model heredado de `historial-pagos`).

`TablaClientes` es el shell de la tabla: recibe `clientes: Cliente[]`, `onGuardar`,
`onCambiarEstado` y mapea cada `Cliente` a un `<FilaCliente key={cliente.id} .../>`. No tiene
estado propio.

`ClientesView` es el orquestador (equivalente a `HistorialPagosView`): consume `useClientes()`,
llama a `cargar(1)` en un `useEffect` de montaje, y renderiza condicionalmente por `status`
(`loading` → indicador de carga; `error` → mensaje genérico con opción de reintentar llamando a
`cargar(state.page)` de nuevo — AC-10; `empty` → mensaje "no hay clientes registrados"; `success` →
`FormularioAltaCliente` + `TablaClientes` + `Paginacion`). Nunca hace `fetch` directo. Pasa
`useClientes().crear` como `onSubmit` a `FormularioAltaCliente`, y `editar`/`cambiarEstado` como
`onGuardar`/`onCambiarEstado` a `TablaClientes`.

**Input validation**

- Ya cubierta en Block 2 para el alta. Para edición inline, `FilaCliente` aplica la misma validación
  de cliente antes de invocar `onGuardar` (mismo regex de email, mismos campos requeridos) —
  reutiliza la lógica de validación como una función pura exportada desde
  `FormularioAltaCliente.tsx` (`validarDatosCliente`) en vez de reimplementarla.

**Error handling**

- `onGuardar` (`editar`) resuelve `{ok:false, message:'not_found'}` → la fila ya fue quitada de
  `clientes` por el hook (Block 1); `FilaCliente` no necesita manejar este caso porque deja de
  existir en el próximo render.
- `onGuardar` resuelve `{ok:false, message}` (validación/email duplicado/error genérico) → mensaje
  inline en la fila, sigue en modo edición (AC-02/AC-10).
- `onCambiarEstado` resuelve `{ok:false, ...}` → mismo tratamiento: si es `not_found` la fila
  desaparece; si es otro error, se muestra un mensaje inline breve junto al `<select>` (AC-10) y el
  `<select>` vuelve a mostrar el estado anterior (controlado por `cliente.estado`, no por un estado
  local optimista).
- `ClientesView` en `status:'error'` (falla la carga inicial o un refetch) → banner de error con
  botón "Reintentar" (AC-10).

**Required tests**

- [ ] `FilaCliente`: en modo lectura, el `<select>` de estado ofrece exactamente `activo`,
      `inactivo`, `moroso` — valida AC-09.
- [ ] `FilaCliente`: cambiar el `<select>` invoca `onCambiarEstado` con el id y el nuevo valor —
      valida AC-08.
- [ ] `FilaCliente`: click en "Editar" muestra inputs editables con los valores actuales.
- [ ] `FilaCliente`: "Guardar" con datos válidos llama a `onGuardar` con el payload correcto y, en
      éxito, vuelve a modo lectura — valida AC-06.
- [ ] `FilaCliente`: "Guardar" con `onGuardar` resolviendo error muestra el mensaje y permanece en
      modo edición — valida AC-02 (aplicado a edición), AC-10.
- [ ] `FilaCliente`: "Cancelar" descarta cambios y no llama a `onGuardar`.
- [ ] `TablaClientes`: renderiza una `FilaCliente` por cada elemento de `clientes` — y si
      `clientes` cambia (por ejemplo, tras un `not_found` que el hook ya filtró), el número de
      filas se actualiza en consecuencia — valida AC-07 a nivel de tabla.
- [ ] `FilaCliente`: cambiar el `<select>` con `onCambiarEstado` resolviendo un error genérico (no
      `not_found`) muestra un mensaje inline y el `<select>` vuelve a reflejar `cliente.estado` —
      valida AC-10.
- [ ] `ClientesView`: al montar, llama a `cargar(1)` y renderiza la tabla en `success` — valida
      AC-04.
- [ ] `ClientesView`: en `status:'loading'` muestra el indicador de carga.
- [ ] `ClientesView`: en `status:'error'` muestra el banner con "Reintentar", y click en
      "Reintentar" vuelve a llamar a `cargar` — valida AC-10.
- [ ] `ClientesView`: en `status:'empty'` muestra el mensaje de lista vacía.
- [ ] `ClientesView`: click en "Siguiente" de `Paginacion` invoca `irAPagina(page+1)` — valida
      AC-05.
- [ ] `ClientesView`: un alta exitosa desde `FormularioAltaCliente` deja el nuevo cliente visible
      en la tabla sin recargar la página completa — valida FR-08.

**Completion criterion**

Los 15 tests listados pasan; `ClientesView` no importa `fetch` ni `api/clientes.ts` directamente
(solo a través de `useClientes`).

---

## Block 4 — Integración en App.tsx (tabs)

**Files**
- `frontend/src/App.tsx` (modified)
- `frontend/src/App.module.css` (new)
- `frontend/src/App.test.tsx` (new)

**Logic**

`App.tsx` gana un `useState<'pagos' | 'clientes'>('pagos')` local. Renderiza dos botones tipo tab
("Historial de pagos" / "Clientes") dentro de `AppShell` — **no se modifica `AppShell`**, los tabs
van en el propio `App.tsx` como parte de lo que le pasa como `children`, montados antes de la vista
activa. Según el tab activo, renderiza `<HistorialPagosView />` o `<ClientesView />` — la vista
inactiva se desmonta (no ambas montadas a la vez), así cada una dispara su propia carga inicial
recién cuando se activa. Sin `react-router` ni ninguna dependencia nueva (decisión de diseño
confirmada con el usuario en PLAN).

**Input validation**

- No aplica — no hay input de usuario nuevo en este bloque, solo dos botones con dos valores fijos.

**Error handling**

- No aplica — este bloque no introduce ninguna llamada de red ni operación que pueda fallar; los
  errores de cada vista ya están manejados dentro de `HistorialPagosView`/`ClientesView`
  respectivamente.

**Required tests**

- [ ] `App`: monta con el tab "Historial de pagos" activo por default y `HistorialPagosView`
      visible, `ClientesView` no.
- [ ] `App`: click en el tab "Clientes" desmonta `HistorialPagosView` y monta `ClientesView`.
- [ ] `App`: volver a clickear el tab "Historial de pagos" restaura esa vista.

**Completion criterion**

Los 3 tests pasan; `npm run build` (o `tsc -b --noEmit` + `vite build`) del frontend no reporta
errores.

## Final verification

- Los 4 bloques implementados, con sus tests (45 checkboxes en total) en verde.
- `npm test` (Vitest) completo del frontend pasa, incluyendo la suite existente de
  `historial-pagos` y `shell` sin regresiones.
- `tsc -b --noEmit` sin errores en todo `frontend/`.
- Ningún archivo de `backend/` modificado.
- Recorrido manual: dar de alta un cliente, verlo aparecer en el listado sin refrescar, editarlo
  inline, cambiarle el estado a `moroso`, navegar a la página siguiente del listado, y alternar
  entre ambos tabs sin perder el estado de cada vista mientras están montadas.
