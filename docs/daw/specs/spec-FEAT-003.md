# Spec FEAT-003: Frontend — vista de historial de pagos del socio

| Field | Value |
|-------|-------|
| Ticket | FEAT-003 |
| PRD | docs/daw/prd/prd-FEAT-003.md |
| Tier | FEATURE |
| Date | 2026-08-12 |
| Spec loops | 0 |

## Summary

Tres bloques independientemente verificables. Block 1 agrega un middleware CORS mínimo al backend
(sin librerías nuevas) para que el navegador pueda llamar a la API desde otro origen. Block 2
bootstrapea `frontend/` desde cero (Vite + React + TypeScript + Vitest + React Testing Library +
ESLint + Prettier), sin funcionalidad de negocio. Block 3 construye la feature de historial de
pagos sobre ese bootstrap: un formulario para ingresar el código de acceso, una tabla paginada, y
los estados de carga/error/vacío, consumiendo `GET /api/v1/socios/{codigo_acceso}/pagos` sin
cambiar su contrato.

## Coverage: PRD → blocks

| Requirement | Covered by |
|---|---|
| FR-01 | Block 2 |
| FR-02 | Block 3 |
| FR-03 | Block 3 |
| FR-04 | Block 3 |
| FR-05 | Block 3 |
| FR-06 | Block 3 |
| FR-07 | Block 1 |
| NFR-01 | Strategy: Block 2 (`tsconfig.json` con `"strict": true`) + Block 3 (sin `any` en el código de la feature) — verificado por `tsc --noEmit` en CODE |
| NFR-02 | Strategy: Block 3 — `api/pagos.ts` es el único módulo que hace `fetch`; nunca se abre una conexión a Postgres desde el frontend (arquitectónicamente imposible: el frontend no tiene driver de DB) |
| NFR-03 | Strategy: Block 3 — `Paginacion.tsx` deriva `disabled` de `page`/`size`/`total`, sin estado propio desincronizado |

## Dependencies between blocks

Block 3 depende de Block 2 (necesita el proyecto `frontend/` bootstrapeado para existir). Block 1
es independiente de los otros dos — puede implementarse en cualquier momento, pero debe estar listo
antes de la verificación end-to-end final (Block 3 lo necesita para probar contra la API real desde
un navegador). Orden sugerido: Block 1 → Block 2 → Block 3.

## Block 1 — Backend: middleware CORS

**Files**

- `backend/internal/middleware/cors.go` (new) — middleware Gin custom.
- `backend/internal/config/config.go` (modified) — nuevo campo `CorsAllowedOrigins []string`.
- `backend/internal/router/router.go` (modified) — `router.New` recibe el middleware CORS.
- `backend/cmd/api/main.go` (modified, línea ~57) — construye el middleware desde
  `cfg.CorsAllowedOrigins` y lo pasa a `router.New`.
- `backend/internal/handlers/pagos_test.go` (modified, líneas 101/277/302) — actualiza los 3 call
  sites de `router.New` a la nueva firma; agrega casos de test de CORS (origen permitido / origen
  rechazado / preflight `OPTIONS`).
- `.env.example` (modified) — documenta `CORS_ALLOWED_ORIGINS`.
- `docker-compose.yml` (modified) — propaga `CORS_ALLOWED_ORIGINS` al servicio `api`.

**Logic**

1. `config.Load()` lee `CORS_ALLOWED_ORIGINS` con `getEnvDefault("CORS_ALLOWED_ORIGINS",
   "http://localhost:3000")` (mismo patrón que `POSTGRES_HOST`/`API_PORT`), y lo separa por comas
   en `Config.CorsAllowedOrigins []string` (`strings.Split` + `strings.TrimSpace` por elemento).
2. `middleware.CORS(allowedOrigins []string) gin.HandlerFunc` — mismo patrón de firma que
   `middleware.RateLimit(...)`/`middleware.RequestLog()`:
   - Lee el header `Origin` de la request entrante.
   - Compara **por igualdad exacta de string** contra `allowedOrigins` (nunca regex, nunca
     wildcard, nunca reflejar el `Origin` recibido sin validar — mitigación R1 del threat model).
   - Si matchea: setea `Access-Control-Allow-Origin: <origin>`, `Access-Control-Allow-Methods: GET,
     OPTIONS`, `Access-Control-Allow-Headers: Content-Type`. **Nunca** setea
     `Access-Control-Allow-Credentials` (no hace falta — no hay cookies/sesión).
   - Si el método es `OPTIONS` (preflight): responde `204 No Content` inmediatamente, sin pasar al
     siguiente handler.
   - Si no matchea: no setea ningún header CORS (el navegador bloquea la lectura de la respuesta
     del lado del cliente; el request igual llega al backend, que responde normal — CORS no es
     control de acceso, ver nota de seguridad abajo).
3. `router.New` monta `middleware.CORS(cfg.CorsAllowedOrigins)` con `engine.Use(...)` antes del
   grupo `/api/v1`, para que aplique también a un eventual preflight sobre cualquier ruta.
4. `main.go` construye `cfg.CorsAllowedOrigins` desde `config.Load()` y lo pasa a `router.New`.

**API contract**

No se crea ni modifica ningún endpoint. Se agregan únicamente headers CORS a las respuestas del
endpoint existente (`GET /api/v1/socios/{codigo_acceso}/pagos`, sin cambios en su contrato) y se
maneja `OPTIONS` como preflight genérico.

**Data model**

N/A — sin cambios de esquema.

**Input validation**

- El header `Origin` recibido se compara por igualdad exacta contra la allowlist — no se interpola
  en ningún lugar (SQL, shell, HTML), así que no hay superficie de injection nueva.

**Error handling**

- Un `Origin` no reconocido no es un error del servidor — la request se procesa normalmente; es el
  navegador del cliente quien bloquea la lectura de la respuesta. No hay body de error especial que
  devolver.
- `CORS_ALLOWED_ORIGINS` vacío o mal formado (ej. con espacios) se sanea con `strings.TrimSpace` por
  elemento; un valor vacío tras el trim se descarta, nunca se interpreta como wildcard.

**Required tests**

- [ ] `TestCORS_AllowsConfiguredOrigin` — request con `Origin: http://localhost:3000` (allowlist
      default) recibe `Access-Control-Allow-Origin: http://localhost:3000` — valida FR-07/AC-07.
- [ ] `TestCORS_RejectsUnlistedOrigin` — request con `Origin: http://evil.example` no recibe ningún
      header `Access-Control-Allow-Origin` — valida AC-07 y la mitigación R1 del threat model.
- [ ] `TestCORS_PreflightOptionsReturns204` — request `OPTIONS` con `Origin` permitido responde
      `204` sin llegar al handler de pagos.
- [ ] `TestCORS_NeverSetsAllowOriginWildcard` — assertion explícita de que ningún header de
      respuesta es `Access-Control-Allow-Origin: *`, ni con la allowlist default ni con una
      allowlist custom — valida la prohibición de `AGENTS.md` (RNF-04).
- [ ] `TestConfig_CorsAllowedOrigins_TrimsAndDropsEmpty` — `CORS_ALLOWED_ORIGINS` con espacios
      (`" http://a.com , http://b.com "`) y con elementos vacíos (`"http://a.com,,http://b.com"`)
      produce `["http://a.com", "http://b.com"]`, sin strings vacíos ni espacios — valida el saneo
      documentado en "Error handling".
- [ ] Los 3 call sites existentes de `router.New` en `pagos_test.go` (líneas 101/277/302)
      actualizados y compilando con la nueva firma, sin romper ningún test ya verde de FEAT-001.

**Completion criterion**

Los 4 tests nuevos pasan, los tests preexistentes de `pagos_test.go` siguen en verde con la nueva
firma de `router.New`, y `go build ./...` compila sin errores dentro de `backend/`.

## Block 2 — Frontend: bootstrap del proyecto

**Files**

- `frontend/package.json` (new) — scripts `dev`, `build`, `test`, `lint`; dependencias: `react`,
  `react-dom`; devDependencies: `vite`, `@vitejs/plugin-react`, `typescript`, `vitest`,
  `@testing-library/react`, `@testing-library/jest-dom`, `@testing-library/user-event`, `jsdom`,
  `eslint` + config de TypeScript/React, `prettier`. Sin `axios`, sin `react-router` (decisión
  explícita — ver más abajo), sin `gin-contrib`-equivalentes ni ninguna dependencia fuera de esta
  lista.
- `frontend/package-lock.json` (new) — generado por `npm install`, committeado (mitigación R5 del
  threat model — versiones exactas fijadas).
- `frontend/vite.config.ts` (new) — plugin de React; configuración de test de Vitest
  (`environment: "jsdom"`, `setupFiles`); `server.host` **sin setear** (default `localhost` —
  mitigación R2 del threat model, nunca `--host`/`0.0.0.0`).
- `frontend/tsconfig.json` + `frontend/tsconfig.app.json` + `frontend/tsconfig.node.json` (new) —
  **`"strict": true` explícito** en `tsconfig.app.json` (no delegar al default del scaffolding —
  observación del arch-auditor), consistente con NFR-01 del PRD (sin `any`).
- `frontend/index.html` (new) — punto de entrada de Vite.
- `frontend/src/main.tsx` (new) — monta `<App />` en el DOM.
- `frontend/src/App.tsx` (new) — placeholder (`<div>GymApp</div>`) hasta que Block 3 lo reemplace.
- `frontend/src/setupTests.ts` (new) — importa `@testing-library/jest-dom`.
- `frontend/.env.example` (new) — `VITE_API_BASE_URL=http://localhost:8080`.
- `frontend/.gitignore` (new) — `node_modules/`, `dist/`, `.env`.
- `frontend/.eslintrc.cjs` (new) — reglas de TypeScript + React, `no-explicit-any` como error
  (refuerza NFR-01).
- `frontend/.prettierrc` (new) — configuración estándar (sin opiniones nuevas más allá de lo que ya
  usa el resto del repo).

**Logic**

1. `npm create vite@latest` (template `react-ts`) como base, ajustado a mano según lo listado
   arriba — no se ejecuta el wizard interactivo, se escriben los archivos directamente.
2. **Sin router:** `App.tsx` en Block 3 va a renderizar `HistorialPagosView` directamente, sin
   `react-router` — el PRD (`Out of Scope`) confirma que ninguna otra vista entra en este ticket, y
   una sola vista no justifica la dependencia (observación explícita del arch-auditor, ahora
   registrada aquí para que quede como decisión documentada, no como omisión).
3. `vite.config.ts` deja `server.host` sin definir — el default de Vite es `localhost`, no
   `0.0.0.0` — y el script `dev` en `package.json` es `"vite"` a secas, sin `--host`.

**API contract**

N/A — este bloque no consume la API todavía (eso es Block 3).

**Data model**

N/A.

**Input validation**

N/A — sin inputs de usuario en este bloque (solo scaffolding).

**Error handling**

N/A.

**Required tests**

- [ ] `npm run test` (Vitest) corre sin tests (0 suites) sin fallar — confirma que la config de
      Vitest/jsdom/RTL está bien armada, listo para que Block 3 agregue tests reales.
- [ ] `npm run build` genera `dist/` sin errores de TypeScript — confirma `strict: true` real, no
      solo declarado.
- [ ] `npm run lint` pasa sin errores sobre el scaffolding (App.tsx, main.tsx).
- [ ] `npm run dev` levanta el servidor y responde en `http://localhost:3000` (verificado con un
      `curl -sf http://localhost:3000` contra el proceso levantado, o revisando el log de Vite que
      confirma el puerto) — valida AC-01.

**Completion criterion**

`npm run dev` levanta el servidor en `http://localhost:3000` (o el puerto que Vite loguea, a
confirmar contra AC-01), `npm run build` y `npm run lint` terminan en 0 errores.

## Block 3 — Frontend: feature de historial de pagos

**Files**

- `frontend/src/features/historial-pagos/api/pagos.ts` (new) — cliente HTTP.
- `frontend/src/features/historial-pagos/api/pagos.test.ts` (new).
- `frontend/src/features/historial-pagos/hooks/useHistorialPagos.ts` (new) — el nombre del archivo
  sigue el nombre de su export (`use*`, camelCase), como excepción documentada a "resto de archivos
  en kebab-case" de `AGENTS.md` — convención estándar de hooks de React, señalada explícitamente
  por el arch-auditor para que no quede a interpretación.
- `frontend/src/features/historial-pagos/hooks/useHistorialPagos.test.ts` (new).
- `frontend/src/features/historial-pagos/components/BuscadorSocio.tsx` (new).
- `frontend/src/features/historial-pagos/components/BuscadorSocio.test.tsx` (new).
- `frontend/src/features/historial-pagos/components/TablaPagos.tsx` (new).
- `frontend/src/features/historial-pagos/components/TablaPagos.test.tsx` (new).
- `frontend/src/features/historial-pagos/components/Paginacion.tsx` (new).
- `frontend/src/features/historial-pagos/components/Paginacion.test.tsx` (new).
- `frontend/src/features/historial-pagos/components/HistorialPagosView.tsx` (new).
- `frontend/src/features/historial-pagos/components/HistorialPagosView.test.tsx` (new).
- `frontend/src/App.tsx` (modified) — reemplaza el placeholder, renderiza
  `<HistorialPagosView />` directamente (sin router).

**Logic**

1. `api/pagos.ts` expone `fetchHistorialPagos(codigoAcceso: string, page: number): Promise<HistorialPagosResult>`:
   - Construye la URL como
     `` `${import.meta.env.VITE_API_BASE_URL}/api/v1/socios/${encodeURIComponent(codigoAcceso)}/pagos?page=${page}` ``
     — `encodeURIComponent` es obligatorio (mitigación R3 del threat model), tamaño de página fijo
     en el default de la API (sin parámetro `size` — FR-04/Out of Scope).
   - `fetch` nativo, sin `axios`.
   - Si `response.status === 404` → retorna un resultado tipado `{ kind: "not_found" }` (no lanza
     excepción genérica — el 404 es un caso de negocio esperado, no un error de red).
   - Si `response.status === 200` → parsea `{ data: Pago[], total: number }` y retorna
     `{ kind: "ok", data, total }`.
   - Cualquier otro status, o un error de red (`fetch` rechaza la promesa) → retorna
     `{ kind: "error" }` (estado de error genérico, distinto de `not_found`).
2. `hooks/useHistorialPagos.ts` — hook que encapsula el estado:
   - Estado: `status: "idle" | "loading" | "not_found" | "empty" | "error" | "success"`, `pagos:
     Pago[]`, `total: number`, `page: number`, `codigoAcceso: string | null`.
   - `buscar(codigoAcceso: string)`: resetea `page` a 1, llama a `fetchHistorialPagos`, mapea el
     resultado a `status` (`ok` con `data.length === 0` → `"empty"`; `ok` con datos → `"success"`;
     `not_found` → `"not_found"`; `error` → `"error"`).
   - `irAPagina(page: number)`: reusa el `codigoAcceso` actual, llama a `fetchHistorialPagos` con el
     nuevo `page`.
   - Es el **único** consumidor de `api/pagos.ts` — ningún componente hace `fetch` directo (mitiga
     el hallazgo de layer separation del arch-auditor).
3. `components/BuscadorSocio.tsx` — input controlado + botón "Buscar"; deshabilitado mientras
   `status === "loading"` (AC-06); en submit llama a `props.onBuscar(codigoAcceso)`.
4. `components/TablaPagos.tsx` — recibe `pagos: Pago[]`, renderiza filas con monto, `fecha_pago`,
   `metodo_pago`, `fecha_vencimiento`, y `` `Plan #${plan_id}` `` (FR-03, sin resolver a nombre).
   Todo el contenido se renderiza como texto JSX — **sin `dangerouslySetInnerHTML`** en ningún caso
   (mitigación R4 del threat model).
5. `components/Paginacion.tsx` — recibe `page`, `total`, `size` (el default de la API, hardcodeado
   como constante compartida con `api/pagos.ts`), `onAnterior`, `onSiguiente`. Calcula
   `disabledSiguiente = page * size >= total` y `disabledAnterior = page === 1` (NFR-03) — sin
   estado propio, deriva todo de las props.
6. `components/HistorialPagosView.tsx` — orquesta todo vía `useHistorialPagos` (nunca hace `fetch`
   directo):
   - `status === "loading"` → `BuscadorSocio` deshabilitado + indicador de carga (AC-06).
   - `status === "not_found"` → mensaje "No se encontró ningún socio con ese código de acceso"
     (AC-03), sin tabla.
   - `status === "empty"` → mensaje "Este socio todavía no tiene pagos registrados" (AC-04), sin
     tabla — mensaje distinto del anterior.
   - `status === "success"` → `TablaPagos` + `Paginacion` (AC-02, AC-05).
   - `status === "error"` → mensaje genérico de error de red/servidor.
7. `App.tsx` importa y renderiza `<HistorialPagosView />` como único contenido — sin router.

**API contract**

Sin cambios — este bloque es exclusivamente cliente de
`GET /api/v1/socios/{codigo_acceso}/pagos` (FEAT-001), documentado en `prd-FEAT-001.md`. Parámetros
usados: `page` (el frontend nunca envía `size`, usa el default de 20 de la API). Respuesta esperada:
`{ data: [{ id, monto, fecha_pago, metodo_pago, fecha_vencimiento, plan_id }], total }`.

**Data model**

N/A — sin schema propio; `Pago` es un tipo TypeScript que espeja la forma de la respuesta de la API
(`id: string`, `monto: number`, `fecha_pago: string`, `metodo_pago: string`, `fecha_vencimiento:
string`, `plan_id: number`).

**Input validation**

- El código de acceso se codifica con `encodeURIComponent` antes de ir a la URL (R3). No se aplica
  validación de formato en el cliente (ej. regex de 6 caracteres) porque el backend ya es la fuente
  de verdad (404 si no existe) — validar el formato en el frontend sería una regla de negocio
  duplicada sin un requisito del PRD que la pida; se deja fuera a propósito.

**Error handling**

- Los 4 estados (`not_found`, `empty`, `error`, `success`) son mutuamente excluyentes y están
  tipados como una unión discriminada (`HistorialPagosResult["kind"]`) — TypeScript fuerza a
  manejar los 4 casos en `HistorialPagosView`, sin `default` silencioso que esconda un caso no
  contemplado.
- Un error de red (`fetch` rechaza la promesa, ej. backend caído) cae en `status === "error"`, con
  mensaje distinto de `not_found`/`empty` — no se confunde "no hay pagos" con "no se pudo conectar".

**Required tests**

- [ ] `api/pagos.test.ts`: `fetchHistorialPagos` devuelve `{kind:"ok", ...}` con 200 y body válido;
      `{kind:"not_found"}` con 404; `{kind:"error"}` con 500 y con un `fetch` que rechaza — mockeando
      `fetch` con `vi.stubGlobal`, sin red real. Incluye un test que verifica que el código de
      acceso va URL-encoded (ej. probando con un código que contenga `/` o espacios).
- [ ] `hooks/useHistorialPagos.test.ts`: `buscar` transiciona por los 4 estados según la respuesta
      mockeada de `api/pagos.ts`; `irAPagina` reusa el `codigoAcceso` de la búsqueda anterior.
- [ ] `components/BuscadorSocio.test.tsx`: el input actualiza su valor; el submit llama a
      `onBuscar` con el valor tipeado; el botón está deshabilitado cuando `loading=true` — valida
      AC-06.
- [ ] `components/TablaPagos.test.tsx`: renderiza una fila por pago con las 5 columnas esperadas,
      incluyendo `Plan #<id>` — valida AC-02/FR-03.
- [ ] `components/Paginacion.test.tsx`: "Siguiente" deshabilitado cuando `page*size >= total`;
      "Anterior" deshabilitado en `page=1`; ambos habilitados en un caso intermedio — valida AC-05.
- [ ] `components/HistorialPagosView.test.tsx` (integración con RTL, `fetch` mockeado): flujo
      completo por cada AC —
      - AC-02: búsqueda con código válido y pagos → tabla visible con los datos correctos.
      - AC-03: búsqueda con código inexistente (404 mockeado) → mensaje de "no encontrado", sin
        tabla.
      - AC-04: búsqueda con código válido sin pagos (200, `data: []`) → mensaje de "sin pagos",
        distinto del de AC-03, sin tabla.
      - AC-06: mientras la promesa del fetch mockeado está pendiente, el indicador de carga es
        visible y el formulario está deshabilitado.
      - Error genérico (documentado en "Error handling"): con `fetch` mockeado para rechazar la
        promesa (ej. backend caído), se muestra el mensaje de error genérico, distinto de los
        mensajes de AC-03 y AC-04, sin tabla.
- [ ] Ningún test usa `dangerouslySetInnerHTML` ni verifica su ausencia indirectamente rompiendo si
      apareciera — se agrega un test explícito en `TablaPagos.test.tsx` que confirma que el HTML
      renderizado no contiene el pago crudo sin escapar (defensa contra que alguien lo introduzca
      después).

**Completion criterion**

Los 6 archivos de test pasan, cubriendo las 7 ACs del PRD; `npm run build` sin errores de
TypeScript; `npm run lint` sin errores; verificación manual end-to-end: con `docker compose up -d
--build` (backend, con Block 1 aplicado) y `npm run dev` (frontend) corriendo en paralelo, buscar
un código de acceso real del seed (`init.sql`) y ver la tabla de pagos poblada en el navegador.

## Final verification

- `go build ./...`, `go vet ./...`, `gofmt -l .` limpios dentro de `backend/` (Block 1).
- `go test ./...` — toda la suite (incluyendo los tests nuevos de CORS) en verde dentro de
  `backend/`.
- `npm run build`, `npm run lint` limpios dentro de `frontend/` (Blocks 2 y 3).
- `npm run test` — toda la suite de Vitest en verde dentro de `frontend/`.
- `docker compose up -d --build` (backend) + `npm run dev` (frontend) corriendo en paralelo:
  búsqueda end-to-end de un socio del seed devuelve su historial real en el navegador, sin errores
  de CORS en la consola.
- Ningún `AllowOrigins: "*"` ni `Access-Control-Allow-Credentials: true` en el código.
- Ningún `dangerouslySetInnerHTML` en `frontend/src/features/historial-pagos/`.
- `frontend/package-lock.json` committeado.

## Rollback considerations

Block 1 (CORS) es reversible con `git revert` — restaura `router.New` a su firma anterior y elimina
el middleware; no hay estado persistente ni migración de datos involucrada. Blocks 2 y 3 son
enteramente aditivos (un directorio `frontend/` nuevo): revertirlos es borrar el directorio o hacer
`git revert` de sus commits, sin impacto en `backend/` más allá de Block 1.
