# SAST FEAT-005: Toggle de modo oscuro/claro

| Field | Value |
|-------|-------|
| Ticket | FEAT-005 |
| Date | 2026-08-12T22:56:20Z |
| Scope | `frontend/index.html`, `frontend/src/styles/tokens.css`, `frontend/src/features/shell/**` (theme.ts, useTheme.ts, ThemeToggle.tsx, AppShell.tsx + tests/CSS) |

## Secretos (F-SAST-01)

✅ `git diff master...feat/FEAT-005-toggle-modo-oscuro` sobre `frontend/` sin patrones de API
key/password/token/connection string. Único match de "token" es el identificador
`THEME_STORAGE_KEY`, no un secreto.

## Inyección (F-SAST-02/03/05)

✅ No aplica — sin SQL/NoSQL, sin `exec`/`spawn`/`system`, sin paths de archivo derivados de input de
usuario. Esta feature no hace ninguna llamada de red ni toca el backend.

## XSS (F-SAST-06)

✅ `grep -rn "dangerouslySetInnerHTML\|innerHTML" frontend/src/features/shell frontend/index.html` →
0 resultados. El único DOM write manual es
`document.documentElement.setAttribute('data-theme', theme)`, donde `theme` está restringido por
comparación estricta a `'light' | 'dark'` antes de escribirse (whitelist, mitigación R-01 del threat
model) — nunca se refleja HTML ni se interpola texto de usuario.

## Funciones inseguras / crypto débil (F-SAST-04/08/17)

✅ `grep -rn "eval(" frontend/src/features/shell frontend/index.html` → 0 resultados. Sin
deserialización insegura, sin crypto (la feature no maneja credenciales ni PII — ver clasificación
de datos del threat model).

## Resto de categorías obligatorias (F-SAST-07/09/10/11/12/14/15)

✅ SSRF: N/A, sin llamadas de red.
✅ Debug mode en producción: sin `console.log`/`debugger` en los archivos nuevos (confirmado en
`daw-validate-arch` de cada bloque).
✅ Logging de datos sensibles: N/A, la única "data" es la preferencia de tema, clasificada como
pública/no sensible.
✅ Upload sin restricciones: N/A.
✅ CSRF: N/A, sin formularios ni mutaciones de servidor.
✅ Validación de input incompleta (F-SAST-14): el input real de esta feature (el valor leído de
`localStorage`) se valida con whitelist estricto (`isTheme`) antes de usarse, tanto en `theme.ts`
como en el script inline de `index.html` — sin excepciones.
✅ Manejo de errores que filtra internos (F-SAST-15): todos los `catch` (script inline, `useTheme.ts`)
caen a un valor por defecto sin exponer stack traces ni mensajes de error al usuario.

## Dependencias (F-SAST-13/16)

✅ `git diff` de `frontend/package.json`/`package-lock.json` entre `master` y esta rama: sin cambios
— cero dependencias nuevas (NFR-02 del PRD).
✅ `npm audit --omit=dev`: **0 vulnerabilidades encontradas**.

## Suppressions

Ninguna — no hubo hallazgos Medium que requirieran supresión documentada.

## Resultado

```
┌─────────────────────────────────────────────────────────────┐
│  /daw-security-sast — PASSED                                 │
├─────────────────────────────────────────────────────────────┤
│                                                                │
│  Secrets:      ✅ F-SAST-01: sin hardcoded secrets            │
│  Injection:    ✅ F-SAST-02/03/05: N/A, sin backend en juego  │
│  XSS/unsafe:   ✅ F-SAST-04/06/08/17: sin sinks peligrosos     │
│  Dependencies: ✅ F-SAST-13/16: 0 nuevas, 0 vulnerabilidades   │
│                (npm audit)                                     │
│                                                                │
│  Suppressions: 0                                               │
│                                                                │
│  ────────────────────────────────────────────────────────────  │
│  Total: 12 clean, 0 vulnerabilities (0 critical, 0 high)       │
│  Report: docs/daw/security/sast-FEAT-005.md                    │
│  Next: gates.sast = true → transición a VERIFY                 │
└─────────────────────────────────────────────────────────────┘
```
