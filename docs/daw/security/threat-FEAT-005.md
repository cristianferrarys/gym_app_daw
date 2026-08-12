# Threat Model FEAT-005: Toggle de modo oscuro/claro

| Field | Value |
|-------|-------|
| Ticket | FEAT-005 |
| Date | 2026-08-12T22:13:37Z |
| Scope | Frontend puro — sin backend, sin llamadas de red, sin dependencias nuevas |

## Componentes analizados

1. **Script inline en `frontend/index.html`** (`<head>`, bloqueante, sin módulos): resuelve el tema
   antes del primer render y setea `document.documentElement.setAttribute('data-theme', theme)`.
2. **`frontend/src/features/shell/theme.ts`** — `resolveInitialTheme()`, función pura, sin acceso a
   DOM/`window`.
3. **`frontend/src/features/shell/hooks/useTheme.ts`** — lee el atributo DOM y `localStorage`,
   persiste con `localStorage.setItem`, expone `{ theme, toggleTheme }`.
4. **`frontend/src/features/shell/components/ThemeToggle.tsx` / `AppShell.tsx`** — componentes React
   de UI, sin `dangerouslySetInnerHTML`, sin texto de usuario sin escapar.
5. **`frontend/src/styles/tokens.css`** — bloque `:root[data-theme="dark"]` con valores estáticos.

## Trust boundaries

- **TB-01: `localStorage` (escribible por cualquier script del mismo origen) ↔ lógica de
  aplicación.** `localStorage` no es un canal confiable por definición: cualquier XSS futura en este
  origen, o una extensión de navegador maliciosa, puede escribir un valor arbitrario en la clave
  `gymapp-theme`. La app hoy no renderiza HTML no confiable ni tiene inputs de usuario en esta
  feature, pero el diseño no debe asumir que el valor leído de `localStorage` es siempre `'light'` o
  `'dark'`.
- **TB-02: `window.matchMedia` (señal del SO/navegador del usuario) ↔ aplicación.** Canal de solo
  lectura, no manipulable por un actor remoto; el peor caso es un valor booleano inesperado, sin
  superficie de ataque real.
- Sin boundary hacia backend: esta feature no hace `fetch` ni toca `/api/v1/*` — no hay cruce hacia
  el dominio de confianza del servidor.

## Clasificación de datos sensibles (F-TM-05)

El único dato que maneja esta feature es la preferencia de tema (`'light' | 'dark'`), persistida en
`localStorage`. Clasificación: **Pública / no sensible** — no es PII, no es credencial, no es dato
financiero. No aplica cifrado en tránsito ni en reposo (F-TM-07 no aplica: no hay PII ni
credenciales en juego).

## STRIDE por componente

| Componente | S | T | R | I | D | E |
|---|---|---|---|---|---|---|
| Script inline (index.html) | N/A — sin identidad en juego | Ver R-01 | N/A — no hay acción auditable | N/A — nada sensible expuesto | Ver R-02 | N/A — sin privilegios en juego |
| `theme.ts` (`resolveInitialTheme`) | N/A | N/A — función pura, sin estado mutable | N/A | N/A | N/A | N/A |
| `useTheme.ts` | N/A | Ver R-01 | N/A | N/A | Ver R-02 | N/A |
| `ThemeToggle.tsx` / `AppShell.tsx` | N/A | N/A — sin `dangerouslySetInnerHTML`, sin input de usuario | N/A | N/A | N/A | N/A |
| `tokens.css` (bloque oscuro) | N/A | N/A — valores estáticos, no derivados de input | N/A | N/A | N/A | N/A |

## Riesgos identificados

| ID | Riesgo | STRIDE | Likelihood | Impact | Mitigación |
|----|--------|--------|------------|--------|------------|
| R-01 | Un valor arbitrario en `localStorage['gymapp-theme']` (escrito por una XSS futura en este origen, o por una extensión de navegador) se propaga sin validar hacia `document.documentElement.setAttribute('data-theme', ...)`. | Tampering | Low (requiere una XSS que hoy no existe en la app, o una extensión maliciosa) | Low (el peor caso es un atributo `data-theme` con un string arbitrario; como el CSS solo define reglas para `[data-theme="dark"]` y `:root` por defecto, un valor no reconocido simplemente no matchea ninguna regla oscura y la app queda con la paleta clara — no hay ejecución de código ni fuga de datos) | **Whitelist explícito antes de escribir el atributo DOM**: tanto `resolveInitialTheme()` (theme.ts) como el script inline de `index.html` SOLO aceptan el valor leído de `localStorage` si es literalmente `'light'` o `'dark'`; cualquier otro valor (incluido `null`, cadenas vacías, JSON inválido, valores inyectados) cae al fallback de `prefers-color-scheme`. `useTheme.ts` aplica el mismo whitelist (type guard `isTheme`, no un cast `as Theme`) antes de confiar en el atributo DOM leído al montar. Esto ya es parte del diseño funcional (PRD AC-06); este threat model lo formaliza como control de seguridad, no solo de robustez. |
| R-02 | `localStorage.setItem`/`getItem` puede lanzar (storage lleno, modo privado con storage bloqueado, política de cookies restrictiva) y dejar la UI en un estado roto o con un error visible. | Denial of Service (degradación local, no remota) | Low | Low (afecta solo a la sesión del propio usuario, no hay impacto para terceros ni para el servidor) | Toda lectura/escritura a `localStorage` en `useTheme.ts` y en el script inline va envuelta en `try/catch`; ante una excepción se usa el fallback de `prefers-color-scheme` sin mostrar error al usuario (PRD AC-06). |

No se identificaron riesgos CRITICAL ni HIGH. Ambos riesgos LOW quedan mitigados por el propio diseño
funcional del PRD (AC-06) — no requieren aceptación de riesgo residual ni cambios de arquitectura.

## Resultado

```
┌─────────────────────────────────────────────────────────┐
│  /daw-threat-modeling — PASSED                            │
├─────────────────────────────────────────────────────────┤
│  Attack surfaces identified: 2 (localStorage, matchMedia) │
│  Trust boundaries declared: 2                              │
│                                                            │
│  Risks:                                                    │
│    🟢 LOW: R-01 valor no confiable en localStorage         │
│       — Mitigación: whitelist 'light'|'dark' antes de      │
│         escribir el atributo DOM (type guard, no cast)     │
│    🟢 LOW: R-02 excepción de localStorage                  │
│       — Mitigación: try/catch con fallback silencioso      │
│                                                            │
│  Mitigations to fold into the spec:                        │
│    1. Type guard `isTheme(v: string | null): v is Theme`   │
│       reutilizado en resolveInitialTheme() y useTheme.ts,  │
│       nunca un cast `as Theme`.                             │
│    2. try/catch en toda lectura/escritura de localStorage, │
│       sin excepción visible al usuario.                     │
│                                                            │
│  ─────────────────────────────────────────────────────     │
│  Risks: C:0 H:0 M:0 L:2                                    │
│  Report: docs/daw/security/threat-FEAT-005.md              │
└─────────────────────────────────────────────────────────┘
```
