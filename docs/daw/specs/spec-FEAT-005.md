# Spec FEAT-005: Toggle de modo oscuro/claro con persistencia

| Field | Value |
|-------|-------|
| Ticket | FEAT-005 |
| PRD | docs/daw/prd/prd-FEAT-005.md |
| Tier | FEATURE |
| Date | 2026-08-12T22:14:17Z |
| Spec loops | 0 |

## Summary

Se agrega una nueva "feature" transversal `frontend/src/features/shell/` (infraestructura de UI, no
un dominio del PRD maestro) que resuelve el tema claro/oscuro sin parpadeo (FOUC) mediante un script
inline síncrono en `index.html`, expone un hook `useTheme` con persistencia en `localStorage`, y
provee un `AppShell` — la primera barra superior global de la app — que envuelve `HistorialPagosView`
y aloja el control `ThemeToggle`. La paleta oscura se define como tokens de color adicionales en
`tokens.css`, sin tocar tipografía/espaciado. Cero dependencias nuevas.

## Coverage: PRD → blocks

| Requirement | Covered by |
|---|---|
| FR-01 (control de alternancia en barra superior global) | Block 2, Block 3 |
| FR-02 (default por `prefers-color-scheme` sin preferencia guardada) | Block 1, Block 2 |
| FR-03 (persistir elección en localStorage) | Block 2 |
| FR-04 (preferencia guardada tiene prioridad sobre el SO) | Block 1, Block 2 |
| FR-05 (paleta oscura solo como tokens, sin colores embebidos) | Block 1, Block 3 |
| FR-06 (control refleja visualmente el tema activo) | Block 2 |
| NFR-01 (sin FOUC) | Strategy: script inline bloqueante en `index.html` (Block 1), antes de `<script type="module" src="/src/main.tsx">` |
| NFR-02 (sin dependencias npm nuevas) | Strategy: CSS custom properties + `localStorage` + `window.matchMedia` nativos en todos los bloques |
| NFR-03 (contraste AA de la paleta oscura) | Strategy: valores de `--color-*` del bloque `:root[data-theme="dark"]` (Block 1) elegidos y verificados manualmente contra un ratio ≥ 4.5:1 antes de cerrar el ticket |

## Dependencies between blocks

Block 1 → Block 2 → Block 3, en ese orden. Block 2 depende de `theme.ts` (Block 1) para el fallback
de `resolveInitialTheme()` en `useTheme`. Block 3 depende de `ThemeToggle` (Block 2) para componer
`AppShell`.

## Decisiones de diseño (contexto para CODE)

- **`features/shell/` es infraestructura de UI transversal, no un dominio del PRD maestro**
  (`clientes`, `pagos`, `planes`, etc.). Es la ubicación sancionada para theming/layout compartido;
  ADR informal para que FEAT-006 en adelante no reinvente el criterio.
- **Sin `api/` en `features/shell/`**: la feature no hace ninguna llamada HTTP — se omite la
  subcarpeta en vez de crearla vacía.
- **`main.tsx` no se modifica**, aunque el PRD lo nombra como "el punto de entrada donde se debe
  resolver el tema antes del primer render". Esa frase describe el *momento arquitectónico*, no
  literalmente ese archivo: un módulo TS importado por `main.tsx` corre después de que el parser ya
  construyó el DOM/CSSOM, lo cual ya es tarde para evitar el flash (NFR-01). La resolución
  pre-pintado ocurre exclusivamente en el script inline de `index.html`, que bloquea el parseo del
  `<body>` — es la única ubicación que puede cumplir NFR-01.
- **Duplicación intencional y documentada** entre el script inline (JS plano, sin imports posibles)
  y `resolveInitialTheme()` (TS, importable y testeable). Es la técnica estándar anti-FOUC; ambos
  lados llevan un comentario cruzado (`// MANTENER EN SINCRONÍA CON …`) para blindar contra drift
  silencioso. `resolveInitialTheme()` no queda huérfana: `useTheme.ts` la invoca como fallback real
  cuando el atributo `data-theme` no está seteado en el DOM (tests, o si el script inline no corrió).
- **Narrowing con type guard, nunca cast**: tanto el script inline como `resolveInitialTheme()` y
  `useTheme.ts` validan el valor leído de `localStorage`/DOM contra un whitelist literal
  (`'light' | 'dark'`) mediante una función `isTheme(v): v is Theme`. Un cast `as Theme` está
  prohibido en este spec — perfora el chequeo estricto y es además la mitigación de seguridad R-01
  del threat model (ver `docs/daw/security/threat-FEAT-005.md`).
- **`ThemeToggle.module.css` y `AppShell.module.css` consumen exclusivamente `var(--token)`** — cero
  valores de color embebidos (hex/rgb/hsl literales), tal como ya hacen los `.module.css` de
  `historial-pagos`. Esto es lo que AC-08 audita.

## Block 1 — Tokens de tema + resolución sin FOUC

**Files**
- `frontend/src/styles/tokens.css` (modified) — agrega bloque `:root[data-theme="dark"] { ... }`
  redefiniendo únicamente los tokens de color (no tipografía/espaciado).
- `frontend/src/features/shell/theme.ts` (new) — `Theme`, `THEME_STORAGE_KEY`, `THEME_ATTRIBUTE`,
  `isTheme()`, `resolveInitialTheme()`.
- `frontend/src/features/shell/theme.test.ts` (new).
- `frontend/index.html` (modified) — script inline en `<head>`, antes del `<script type="module"
  src="/src/main.tsx">`.

**Logic**

`theme.ts`:
```ts
export type Theme = 'light' | 'dark'
export const THEME_STORAGE_KEY = 'gymapp-theme'
export const THEME_ATTRIBUTE = 'data-theme'

export function isTheme(value: string | null): value is Theme {
  return value === 'light' || value === 'dark'
}

// Pura: sin acceso a DOM/window — recibe valores ya leídos por el caller.
// MANTENER EN SINCRONÍA CON el script inline de frontend/index.html.
export function resolveInitialTheme(storedValue: string | null, prefersDark: boolean): Theme {
  if (isTheme(storedValue)) return storedValue
  return prefersDark ? 'dark' : 'light'
}
```

`tokens.css`: nuevo bloque después del `:root` existente (FEAT-004), redefiniendo
`--color-primary`, `--color-primary-hover`, `--color-primary-contrast`, `--color-canvas`,
`--color-surface`, `--color-border`, `--color-border-strong`, `--color-ink`, `--color-ink-muted`,
`--color-ink-subtle`, `--color-state-{loading,notice,error,success}` y sus variantes `-bg`, bajo el
selector `:root[data-theme="dark"]`. Valores elegidos manteniendo la misma identidad "panel de sala"
(NFR-03: verificar contraste ≥ 4.5:1 texto/fondo para cada par).

`index.html`: script inline, plano (sin `type="module"`, sin `defer`/`async`), colocado en `<head>`
antes de `<script type="module" src="/src/main.tsx">`:
```html
<script>
  // MANTENER EN SINCRONÍA CON frontend/src/features/shell/theme.ts:resolveInitialTheme
  (function () {
    try {
      var stored = window.localStorage.getItem('gymapp-theme');
      var theme = (stored === 'light' || stored === 'dark')
        ? stored
        : (window.matchMedia && window.matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light');
      document.documentElement.setAttribute('data-theme', theme);
    } catch (e) {
      document.documentElement.setAttribute('data-theme', 'light');
    }
  })();
</script>
```
El `try/catch` cubre R-02 del threat model (localStorage/matchMedia pueden lanzar). El whitelist
literal (`stored === 'light' || stored === 'dark'`) cubre R-01 — nunca se pasa el valor crudo de
`localStorage` a `setAttribute`.

**Error handling**
- `localStorage`/`matchMedia` no disponibles o lanzando excepción → fallback a `'light'` (script
  inline) o a `prefersDark` (función pura `resolveInitialTheme`, que nunca accede a `window`
  directamente — el caller le pasa valores ya resueltos con su propio `try/catch`).

**Required tests**
- [ ] `resolveInitialTheme` devuelve el valor guardado cuando es `'light'` o `'dark'` — valida AC-05.
- [ ] `resolveInitialTheme` ignora un valor guardado inválido (`'sepia'`, `''`, `null`) y usa
  `prefersDark` — valida AC-06.
- [ ] `resolveInitialTheme(null, true)` → `'dark'`; `resolveInitialTheme(null, false)` → `'light'` —
  valida AC-01, AC-02.
- [ ] `isTheme` acepta solo `'light'`/`'dark'`, rechaza cualquier otro string y `null`.
- [ ] Verificación manual (no automatizable con Vitest: el script inline vive fuera del grafo de
  módulos TS, no hay harness E2E en este proyecto): con `localStorage.setItem` parcheado para lanzar
  desde DevTools, recargar la página y confirmar que carga en modo claro sin error visible en
  consola — cubre el `catch` del script inline documentado en "Error handling".

**Completion criterion**
`theme.test.ts` pasa; `tokens.css` define un valor para cada `--color-*` existente bajo
`:root[data-theme="dark"]`; `index.html` aplica `data-theme` antes de que cargue `main.tsx`
(verificable inspeccionando el DOM justo después de `DOMContentLoaded` sin haber montado React); la
verificación manual del `catch` del script inline quedó confirmada.

## Block 2 — Hook `useTheme` + componente `ThemeToggle`

**Files**
- `frontend/src/features/shell/hooks/useTheme.ts` (new).
- `frontend/src/features/shell/hooks/useTheme.test.ts` (new).
- `frontend/src/features/shell/components/ThemeToggle.tsx` (new).
- `frontend/src/features/shell/components/ThemeToggle.module.css` (new).
- `frontend/src/features/shell/components/ThemeToggle.test.tsx` (new).

**Logic**

`useTheme.ts`:
```ts
import { useState } from 'react'
import { isTheme, resolveInitialTheme, THEME_ATTRIBUTE, THEME_STORAGE_KEY, type Theme } from '../theme'

function readDomTheme(): Theme | null {
  const attr = document.documentElement.getAttribute(THEME_ATTRIBUTE)
  return isTheme(attr) ? attr : null
}

function prefersDarkScheme(): boolean {
  try {
    return window.matchMedia?.('(prefers-color-scheme: dark)').matches ?? false
  } catch {
    return false
  }
}

function readStoredTheme(): string | null {
  try {
    return window.localStorage.getItem(THEME_STORAGE_KEY)
  } catch {
    return null
  }
}

export function useTheme(): { theme: Theme; toggleTheme: () => void } {
  const [theme, setTheme] = useState<Theme>(
    () => readDomTheme() ?? resolveInitialTheme(readStoredTheme(), prefersDarkScheme()),
  )

  const toggleTheme = () => {
    const next: Theme = theme === 'dark' ? 'light' : 'dark'
    document.documentElement.setAttribute(THEME_ATTRIBUTE, next)
    setTheme(next)
    try {
      window.localStorage.setItem(THEME_STORAGE_KEY, next)
    } catch {
      // localStorage no disponible (ej. navegación privada) — el tema se aplica igual
      // para esta sesión; no se muestra error al usuario (PRD AC-06, threat R-02).
    }
  }

  return { theme, toggleTheme }
}
```

Nota de diseño: el inicializador de `useState` primero confía en el atributo DOM (ya seteado por el
script inline del Block 1 en producción) y solo recurre a `resolveInitialTheme()` cuando ese atributo
no está presente o no es válido — esto le da a `resolveInitialTheme()` un call site real en
producción (no solo en su propio test) y evita que `useTheme.test.ts` dependa de que el script inline
de `index.html` se haya ejecutado (no corre en jsdom).

`ThemeToggle.tsx`: botón que consume `useTheme()`, con `aria-pressed={theme === 'dark'}` y un
icono/label que difiere por tema activo (ej. "🌙 Oscuro" / "☀️ Claro"). Estilos en
`ThemeToggle.module.css`, exclusivamente `var(--token)`.

**Error handling**
- Ídem Block 1: toda lectura/escritura de `localStorage`/`matchMedia` envuelta en `try/catch`, sin
  excepción visible al usuario.

**Required tests**
- [ ] `useTheme`, con `data-theme="dark"` ya seteado en `document.documentElement`, inicializa
  `theme: 'dark'` sin llamar a `matchMedia` — valida AC-05.
- [ ] `useTheme`, sin atributo DOM y con `localStorage` vacío, usa el fallback de
  `resolveInitialTheme` con `matchMedia` stubeado (`vi.stubGlobal('matchMedia', ...)`, mismo patrón
  que `HistorialPagosView.test.tsx` usa para `fetch`) — valida AC-01, AC-02.
- [ ] `toggleTheme()` invierte el valor, actualiza el atributo `data-theme` del DOM y llama a
  `localStorage.setItem` con la clave `gymapp-theme` — valida AC-03, AC-04.
- [ ] `toggleTheme()` no lanza ni deja la UI en estado inconsistente cuando `localStorage.setItem`
  lanza (stub que arroja) — valida AC-06.
- [ ] `useTheme` no lanza y cae al fallback `'light'` cuando `localStorage.getItem` o
  `window.matchMedia` lanzan durante la inicialización (stubs que arrojan en `readStoredTheme` /
  `prefersDarkScheme`) — cubre el `catch` de ambas lecturas documentado en "Error handling".
- [ ] `ThemeToggle` renderiza el ícono/label distinto según `theme === 'dark'` vs `'light'`, y llama
  a `toggleTheme` al hacer click — valida AC-07.
- [ ] `ThemeToggle.module.css` no contiene valores de color embebidos (revisión manual + grep en la
  verificación final) — contribuye a AC-08.

**Completion criterion**
`useTheme.test.ts` y `ThemeToggle.test.tsx` pasan; el toggle cambia el atributo `data-theme` del
`<html>` de forma verificable en un test de integración con Testing Library.

## Block 3 — `AppShell` (layout global) y wiring en `App`

**Files**
- `frontend/src/features/shell/components/AppShell.tsx` (new).
- `frontend/src/features/shell/components/AppShell.module.css` (new).
- `frontend/src/features/shell/components/AppShell.test.tsx` (new).
- `frontend/src/App.tsx` (modified).

**Logic**

`AppShell.tsx`: componente de layout con `children: ReactNode`, que renderiza una barra superior
(`<header>`) con el nombre de la app y `<ThemeToggle />`, seguida del contenido (`children`) en el
área principal. No depende de ninguna vista concreta — reutilizable por las features del roadmap
(FEAT-006 en adelante).

`App.tsx`:
```tsx
import { AppShell } from './features/shell/components/AppShell'
import { HistorialPagosView } from './features/historial-pagos/components/HistorialPagosView'

function App() {
  return (
    <AppShell>
      <HistorialPagosView />
    </AppShell>
  )
}

export default App
```

**Error handling**
No aplica — componente de presentación sin lógica de negocio ni I/O propio (delega en `ThemeToggle`).

**Required tests**
- [ ] `AppShell` renderiza su `children` dentro del layout — valida FR-01 (estructura de barra
  superior global).
- [ ] `AppShell` renderiza `<ThemeToggle />` en la barra superior — valida FR-01.
- [ ] `AppShell.module.css` no contiene valores de color embebidos — contribuye a AC-08.
- [ ] La suite existente de `historial-pagos/` (24 tests de FEAT-003/004) sigue pasando sin
  modificaciones tras envolver `App` en `AppShell` — regresión cero, confirmado por el impact scan:
  `HistorialPagosView.test.tsx` renderiza el componente de forma standalone, no a través de `App`.

**Completion criterion**
`AppShell.test.tsx` pasa; `App.tsx` renderiza `AppShell` envolviendo `HistorialPagosView`; la suite
completa del frontend (existente + nueva) pasa en verde.

## Final verification

- Los 8 AC del PRD (`docs/daw/prd/prd-FEAT-005.md`) quedan cubiertos por los tests de los 3 bloques.
- `npm run build` (incluye `tsc -b`) sin errores de tipos — sin `any`, sin casts `as Theme`.
- `npm run lint` sin errores nuevos.
- Contraste manual de la paleta oscura verificado (NFR-03) antes de cerrar CODE.
- SAST (`daw-security-sast`) sin hallazgos abiertos relacionados a R-01/R-02 del threat model.
