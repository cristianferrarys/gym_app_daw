# Verify — FEAT-005: Frontend — toggle de modo oscuro/claro con persistencia

| Field | Value |
|-------|-------|
| Ticket | FEAT-005 |
| Date | 2026-08-12 |
| PRD | docs/daw/prd/prd-FEAT-005.md |
| Spec | docs/daw/specs/spec-FEAT-005.md |
| Threat model | docs/daw/security/threat-FEAT-005.md |
| SAST | docs/daw/security/sast-FEAT-005.md |
| Rounds | 1 |

## Veredicto

**PASSED** — 24 checks, 0 FAILs, 1 WARN no bloqueante (resuelto en esta nota, ver abajo).

## Trazabilidad PRD → Spec → Código → Tests

| Requirement | Covered by | Estado | Evidencia |
|---|---|---|---|
| FR-01/AC-03 | Block 2, 3 | ✅ | `useTheme.ts:toggleTheme` + `ThemeToggle.tsx`; `ThemeToggle.test.tsx` hace click real y verifica el atributo `data-theme` del `<html>` después del click, no solo que se llamó un mock |
| FR-02/AC-01/AC-02 | Block 1, 2 | ✅ | `theme.ts:resolveInitialTheme`; `theme.test.ts` (null,true)→dark, (null,false)→light; `useTheme.test.ts` con matchMedia stubeado |
| FR-03/AC-04 | Block 2 | ✅ | `useTheme.ts:39` `localStorage.setItem`; test verifica clave y valor exactos con `toHaveBeenCalledWith` |
| FR-04/AC-05 | Block 1, 2 | ✅ | `useTheme.ts:readDomTheme` gana sobre `resolveInitialTheme`; test verifica que `matchMedia` NO se llama cuando ya hay atributo DOM — precedencia real, no solo el resultado final |
| FR-05/AC-08 | Block 1, 3 | ✅ | Grep independiente en VERIFY sobre todos los `*.module.css` del frontend (shell + historial-pagos): 0 literales de color |
| FR-06/AC-07 | Block 2 | ✅ | `ThemeToggle.tsx` `aria-pressed` + label distinto; test verifica ambos, no solo uno |
| AC-06 | Block 1, 2 | ✅ | `theme.test.ts` (valor inválido → fallback), `useTheme.test.ts` (setItem lanza → no throw; getItem+matchMedia lanzan → fallback a light), `index.html` try/catch |
| NFR-01 (sin FOUC) | Block 1 | ✅ | Script inline bloqueante en `<head>`, antes del `<script type="module">` — orden confirmado por lectura directa en VERIFY |
| NFR-02 (sin deps nuevas) | Todos | ✅ | `git diff` de `package.json`/`package-lock.json`: sin cambios |
| NFR-03 (contraste AA) | Block 1 | ✅ | 10 pares recalculados independientemente en VERIFY con la fórmula de luminancia relativa WCAG — coinciden exactamente con los documentados en `tokens.css`, todos ≥ 4.5:1 |

## Threat model / SAST

R-01 (whitelist `'light'|'dark'` antes de escribir el atributo DOM) y R-02 (try/catch en todo acceso
a `localStorage`/`matchMedia`) — ambos confirmados en el código real durante VERIFY, no solo en la
spec: `isTheme()` usado en los 3 puntos de narrowing (`theme.ts`, `useTheme.ts`, script inline de
`index.html`), cero casts `as Theme`. SAST (fase CODE) PASSED: 0 critical/high, 0 dependencias
nuevas, `npm audit` limpio.

## Calidad (evidencia fresca, recolectada en VERIFY)

- `npx vitest run`: 50/50 tests, 10/10 archivos, 0 fallos.
- `npx tsc -b --noEmit`: limpio.
- `npx eslint .`: 0 errores.
- `backend/`: sin cambios en el diff del ticket (feature 100% frontend).
- Algoritmo anti-FOUC comparado lado a lado entre `index.html` (script inline) y
  `theme.ts:resolveInitialTheme`: equivalentes hoy — mismo whitelist, misma prioridad
  storage > SO, mismo fallback. El comentario "MANTENER EN SINCRONÍA" es cierto, no aspiracional.

## Nota — cobertura cuantitativa (F-VER-03) y evidencia TDD

Este repo no tiene `@vitest/coverage-v8` instalado ni un umbral de cobertura declarado en
`AGENTS.md` → Stack (mismo estado que en FEAT-001 a FEAT-004): no hay un número de cobertura
lines/branches/functions que reportar. La completitud se evaluó cualitativamente — las 8 AC del PRD
tienen al menos un test que verifica su comportamiento real (no solo que un mock fue llamado), y los
sad-paths (localStorage inválido, localStorage/matchMedia lanzando excepción) están cubiertos
explícitamente.

Sobre evidencia TDD: el verificador de esta fase no tiene acceso a los reportes de los subagentes
`daw-implementer` de la fase CODE (no persisten en disco). Esa evidencia sí se generó y se revisó en
su momento: cada uno de los 3 bloques pasó por un `daw-module-verifier` scoped durante CODE que
reprodujo de forma independiente el error real ("Failed to resolve import...") que los tests
arrojaban antes de que el archivo de producción existiera, para los 3 bloques. No es una regresión
de este ticket — es una limitación de trazabilidad entre fases ya presente en tickets anteriores.

## Fuera de alcance (correctamente respetado)

Sin temas adicionales a claro/oscuro, sin sincronización entre dispositivos, sin personalización de
colores por el usuario, sin SSR — coherente con "Out of Scope" del PRD. `historial-pagos/` no sufrió
ningún cambio (`git diff --stat` vacío para ese path).

## Conclusión

Los 6 FR, 3 NFR y 8 AC del PRD tienen código real detrás, verificado de forma independiente (no solo
releyendo la spec) durante esta fase. Se recomienda avanzar a RELEASE.
