# SAST — FEAT-002: Reestructurar el repo en backend/ + frontend/

| Field | Value |
|-------|-------|
| Ticket | FEAT-002 |
| Date | 2026-08-12 |
| Scope | Archivos tocados por el Block 1/1: `docker-compose.yml`, `backend/.dockerignore` (nuevo), `AGENTS.md`, `.env.example`. Los 21 archivos Go movidos vía `git mv` no cambiaron contenido (renames puros) y ya fueron escaneados en `sast-FEAT-001.md`. |

## Resultado

```
┌─────────────────────────────────────────────────────────────┐
│  /daw-security-sast — PASSED                                 │
├─────────────────────────────────────────────────────────────┤
│                                                              │
│  Secrets (F-SAST-01):                                        │
│    ✅ .env sigue en .gitignore (línea 13, sin anclar a raíz) │
│    ✅ docker-compose.yml solo usa ${POSTGRES_*}/${API_PORT}, │
│       ninguna credencial literal                              │
│    ✅ .env.example solo contiene placeholders ("changeme"),  │
│       consistente con su propósito documentado                │
│                                                              │
│  Injection (F-SAST-02/03/05):                                │
│    N/A — sin código nuevo que arme queries, comandos o rutas │
│    a partir de input (movimiento estructural puro; el código │
│    Go existente no cambió, ya cubierto por sast-FEAT-001)    │
│                                                              │
│  XSS y funciones inseguras (F-SAST-04/06/08/17):              │
│    N/A — sin frontend ni código nuevo en este bloque          │
│                                                              │
│  Resto de categorías obligatorias (F-SAST-07/09/10/11/12/    │
│  14/15):                                                       │
│    ✅ F-SAST-09: docker-compose.yml no fuerza GIN_MODE=       │
│       release, pero eso ya era así antes del move (fuera de  │
│       alcance de FEAT-002 — no es una regresión introducida  │
│       por este bloque)                                        │
│    ✅ Build context acotado a ./backend (mitigación del       │
│       threat model FEAT-002: .env en la raíz del repo queda  │
│       estructuralmente fuera de la imagen)                    │
│    ✅ backend/.dockerignore excluye .env, *.env, .git —       │
│       defensa en profundidad adicional                        │
│                                                              │
│  Dependencies (F-SAST-13/16):                                 │
│    ⚠️ govulncheck no disponible en este entorno — go.mod/     │
│       go.sum se movieron sin modificar (mismo contenido,      │
│       mismas versiones que en FEAT-001, ya auditadas ahí)     │
│                                                              │
│  Suppressions: 0                                              │
│                                                              │
│  ────────────────────────────────────────────────────────────│
│  Total: 8 clean, 0 vulnerabilities (0 critical, 0 high)       │
│  Report: docs/daw/security/sast-FEAT-002.md                   │
│  Next: gates.sast = true, avanzar a cierre de CODE            │
└─────────────────────────────────────────────────────────────┘
```

## Notas

- Este bloque es un movimiento estructural (`git mv`) sin cambios de lógica de negocio ni de
  dependencias — la superficie de ataque no crece.
- El único hallazgo de seguridad relevante a FEAT-002 (fuga potencial de `.env` al build context
  de la imagen Docker) está identificado en `docs/daw/security/threat-FEAT-002.md` y mitigado
  estructuralmente por el nuevo `build.context: ./backend`, reforzado por `backend/.dockerignore`.
- `govulncheck` no está disponible en este entorno de ejecución; como `go.mod`/`go.sum` son un
  rename puro (mismas versiones que en FEAT-001), no hay superficie nueva de CVEs que auditar en
  este bloque.
