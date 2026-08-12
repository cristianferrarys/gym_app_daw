# SAST — FEAT-003: Frontend — vista de historial de pagos del socio

| Field | Value |
|-------|-------|
| Ticket | FEAT-003 |
| Date | 2026-08-12 |
| Scope | Los 3 bloques del ticket: middleware CORS (backend), bootstrap del frontend, feature de historial de pagos |

## Resultado

```
┌─────────────────────────────────────────────────────────────┐
│  /daw-security-sast — PASSED                                 │
├─────────────────────────────────────────────────────────────┤
│                                                              │
│  Secrets (F-SAST-01):                                        │
│    ✅ .env sigue en .gitignore; ningún valor real en el diff │
│       del ticket (grep de password/api_key/secret sobre todo │
│       el diff master...FEAT-003 — solo placeholders          │
│       "changeme" en .env.example y frontend/.env.example)    │
│    ✅ frontend/.env.example solo contiene                    │
│       VITE_API_BASE_URL=http://localhost:8080 (no es un      │
│       secreto)                                                │
│                                                              │
│  Injection (F-SAST-02/03/05):                                 │
│    ✅ Sin queries SQL nuevas ni cambios en las existentes     │
│       (siguen parametrizadas, ya auditado en sast-FEAT-001)   │
│    ✅ Sin comandos de shell/exec nuevos (grep de               │
│       child_process/exec.Command sobre el diff → sin           │
│       resultados)                                              │
│    N/A path traversal — sin manejo de rutas de archivo         │
│       basadas en input de usuario                              │
│                                                              │
│  XSS y funciones inseguras (F-SAST-04/06/08/17):               │
│    ✅ F-SAST-06: grep de `dangerouslySetInnerHTML` en todo     │
│       `frontend/src/` → 0 usos reales (solo aparece en un      │
│       comentario que documenta su prohibición y en el nombre   │
│       de un test que confirma su ausencia). Verificado además  │
│       por `daw-arch-auditor` y `daw-module-verifier` en la      │
│       revisión del Block 3, incluyendo un test que inyecta un  │
│       payload `<img onerror=...>` y confirma que se escapa.     │
│    ✅ Sin `eval()`, sin deserialización insegura, sin           │
│       crypto débil (sin código de crypto en este ticket)        │
│                                                              │
│  Resto de categorías obligatorias (F-SAST-07/09/10/11/12/       │
│  14/15):                                                          │
│    ✅ F-SAST-09 (CSRF): endpoint de solo lectura (GET), sin       │
│       mutación de estado — CSRF no aplica                          │
│    ✅ AllowOrigins nunca "*" — grep sobre                          │
│       `backend/internal/middleware/cors.go` → sin coincidencias    │
│       de `"*"`; confirmado también en vivo por 3 rondas de          │
│       revisión (daw-arch-auditor x2, daw-module-verifier x2) con    │
│       tests dedicados (`TestCORS_NeverSetsAllowOriginWildcard`)      │
│    ✅ `Access-Control-Allow-Credentials` nunca seteado — mismo       │
│       nivel de verificación que el punto anterior                    │
│    ✅ Comparación de `Origin` por igualdad exacta contra allowlist,  │
│       nunca regex/wildcard/reflejo sin validar                        │
│    ✅ F-SAST-14 (input validation): código de acceso codificado con  │
│       `encodeURIComponent` antes de ir a la URL, comentado             │
│                                                                        │
│  Dependencies (F-SAST-13/16):                                          │
│    ✅ Go: `go.mod`/`go.sum` sin cambios de dependencias en este         │
│       ticket (0 líneas nuevas de requires) — nada que auditar           │
│       más allá de lo ya cubierto en sast-FEAT-001/002                    │
│    ⚠️ npm: `npm audit` en `frontend/` reporta 2 vulnerabilidades         │
│       (1 moderate: esbuild GHSA-67mh-4wv8-2f99; 1 high: vite,             │
│       agrupa 3 CVEs — GHSA-4w7w-66w2-5vf9, GHSA-v6wh-96g9-6wx3,           │
│       GHSA-fx2h-pf6j-xcff). 0 críticas — la crítica original             │
│       (GHSA-5xrq-8626-4rwp, Vitest UI server, CVSS 9.8) ya se             │
│       corrigió durante CODE con el bump de `vitest` a `^3.2.7`            │
│       (verificado en vivo por `daw-arch-auditor` en la re-auditoría       │
│       del Block 2: confirmado con `npm audit --json` que ya no            │
│       aparece). Las 2 restantes son exclusivas del dev server HTTP de    │
│       Vite (puerto 3000) — mitigadas por `server.host` sin setear         │
│       (bind a `localhost`, nunca `0.0.0.0`/`--host`), verificado con      │
│       `ss -ltnp` en 2 rondas de revisión independientes. No afectan al    │
│       build de producción (`vite build` genera assets estáticos sin      │
│       esbuild-en-runtime). Ver disposición abajo.                         │
│                                                                        │
│  Suppressions: 1 (Medium, ver abajo)                                    │
│                                                                        │
│  ────────────────────────────────────────────────────────────│
│  Total: 15 clean, 1 suppressed (Medium), 0 vulnerabilities (0 critical, 0 high sin mitigar) │
│  Report: docs/daw/security/sast-FEAT-003.md                   │
│  Next: gates.sast = true, avanzar a cierre de CODE             │
└─────────────────────────────────────────────────────────────┘
```

## Suppression — 2 vulnerabilidades npm del dev server de Vite (Medium)

Formato de 7 campos exigido por F-SAST-18:

| Campo | Valor |
|---|---|
| File | `frontend/package.json` (dependencia `vite@^5.4.10`, transitivas `esbuild`, `launch-editor`) |
| Category | Dependencia vulnerable (npm audit): GHSA-67mh-4wv8-2f99 (esbuild, moderate), GHSA-4w7w-66w2-5vf9 + GHSA-v6wh-96g9-6wx3 + GHSA-fx2h-pf6j-xcff (vite, high) |
| Disposition | Riesgo aceptado (Medium tras aplicar la mitigación de diseño; no es Critical/High no-suprimible porque el vector requiere alcanzar el dev server, acotado a localhost) |
| Reviewer | Usuario del proyecto (dueño del producto), confirmado en el threat model de PLAN (`threat-FEAT-003.md`, Riesgos R1/R2) y reconfirmado acá en el gate de SAST de CODE |
| Date | 2026-08-12 |
| Justification | Las 4 CVEs afectan exclusivamente al dev server HTTP de Vite (`npm run dev`, puerto 3000), nunca al build de producción (`vite build` genera assets estáticos servidos por un servidor HTTP genérico, sin esbuild ni el dev server de Vite en el path de ejecución). `vite.config.ts` no setea `server.host` (default `localhost`, nunca `0.0.0.0`), verificado en vivo con `ss -ltnp` en dos rondas de revisión independientes — el vector de red queda acotado a la propia máquina de quien corre `npm run dev`. Arreglarlas de raíz implica saltar a Vite 6/7 (breaking change no evaluado por el arch-auditor en PLAN), fuera de alcance de este ticket. |
| Compensating control / review-by | Control compensatorio: `server.host` sin setear (mitigación de diseño ya implementada y verificada). Revisar antes de: (a) cualquier `npm run dev` expuesto fuera de `localhost` (ej. `--host` manual, contenedor con port-forward a `0.0.0.0`), o (b) la próxima vez que se actualicen dependencias de frontend — evaluar entonces el upgrade a Vite 6/7 en un ticket de mantenimiento dedicado. Re-evaluar en 6 meses (2027-02-12) por F-SAST-19 si sigue sin resolverse. |

## Notas

- La CVE crítica (GHSA-5xrq-8626-4rwp, Vitest UI server) que apareció durante la implementación del Block 2 **no llega a este gate**: se corrigió en el propio bloque (bump de `vitest`), verificada en 2 rondas de `daw-arch-auditor` con evidencia en vivo (`npm audit --json`, inspección de `node_modules/@vitest/` confirmando que el paquete `@vitest/ui` nunca estuvo instalado). Ver `docs/daw/specs/spec-FEAT-003.md` y el historial de revisión del Block 2 para el detalle completo.
- El middleware CORS (Block 1) fue el componente con más superficie de seguridad nueva del ticket; quedó cubierto por 5 tests dedicados y 2 rondas de revisión (module-verifier + arch-auditor), ambas PASSED sin FAILs.
- Ningún hallazgo Critical o High queda sin mitigar. El único Medium está formalmente suprimido con los 7 campos requeridos.
