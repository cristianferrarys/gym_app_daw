# Verify — FEAT-002: Reestructurar el repo en backend/ + frontend/

| Field | Value |
|-------|-------|
| Ticket | FEAT-002 |
| Date | 2026-08-12 |
| PRD | docs/daw/prd/prd-FEAT-002.md |
| Spec | docs/daw/specs/spec-FEAT-002.md |
| Rounds | 1 |

## Veredicto

**PASSED** — 20 checks, 0 FAILs, 1 WARN no bloqueante.

## Trazabilidad PRD → Spec → Código

| Requirement | Covered by | Estado | Evidencia |
|---|---|---|---|
| FR-01 | Block 1 | ✅ | 21 archivos Go movidos con `git mv` (commit `53578f6`), renames al 100% detectados, historial preservado (`git log --follow` llega hasta el commit original de FEAT-001) |
| FR-02 | Block 1 | ✅ | `docker-compose.yml`: `api.build.context: ./backend`, volumen `./backend/db/init.sql:...` |
| FR-03 | Block 1 | ✅ | `docs/`, `.daw/`, `AGENTS.md`, `CLAUDE.md`, `CHANGELOG.md`, `.env.example`, `.gitignore` sin cambios fuera de lo documentado |
| FR-04 | Block 1 | ✅ | `AGENTS.md` → "Folder structure" documenta el split `backend/`/`frontend/` |
| FR-05 | Block 1 | ✅ | Suite completa corrida en fresco: 16 funciones de test top-level / 20 con subtests, 0 fallos |
| FR-06 | Block 1 | ✅ | `docker compose ps` — `api`+`db` up, `db` healthy, `api` en 127.0.0.1:8080 |
| NFR-01 | Block 1 | ✅ | `curl GET /api/v1/socios/AAA111/pagos` → HTTP 200, mismos 2 pagos que antes del movimiento |
| NFR-02 | Block 1 | ✅ | Mismo Dockerfile inline, solo cambia el build context — sin cambio estructural que degrade el arranque |

## Acceptance Criteria

| AC | Estado | Evidencia |
|---|---|---|
| AC-01 | ✅ | `go build ./...` en `backend/` — limpio |
| AC-02 | ✅ | `go test ./... -v -count=1` en `backend/` con `docker compose up -d db` — 16/20 tests, 0 fallos |
| AC-03 | ✅ | `docker compose ps` — `api` y `db` up, `db` healthy |
| AC-04 | ✅ | `curl` fresco → 200, mismos 2 pagos |
| AC-05 | ✅ | Ningún `.go`/`go.mod`/`go.sum` fuera de `backend/` |
| AC-06 | ✅ | `AGENTS.md` → Folder structure menciona `backend/` y `frontend/` |
| AC-07 | ✅ | Raíz del repo intacta salvo lo documentado (`AGENTS.md`, `.env.example`) |

## Threat model

Hallazgo (`.env` filtrable al build context de la imagen Docker) — mitigado estructuralmente por
`build.context: ./backend` + `backend/.dockerignore` (excluye `.env`, `*.env`, `.git`). Confirmado
en disco.

## SAST

`docs/daw/security/sast-FEAT-002.md` — PASSED, 8 clean, 0 critical/high. Coherente con el diff real
del commit (solo `docker-compose.yml`, `backend/.dockerignore`, `AGENTS.md`, `.env.example` con
contenido nuevo; el resto son renames puros ya auditados en `sast-FEAT-001.md`).

## TDD evidence

N/A, justificado: bloque de movimiento estructural puro (`git mv`), sin comportamiento nuevo que
testear. El propio AC-05 exige lo contrario de lo habitual — que ningún archivo cambie de
contenido, solo de ubicación. El spec lo declara explícitamente: las "Required tests" son
verificaciones, no tests nuevos bajo TDD.

## Calidad

- `go build ./...`: limpio
- `go vet ./...`: limpio
- `gofmt -l .`: sin salida
- Sin imports/código muerto introducidos (0% de diff de contenido en el código Go — renames al 100%)

## Warnings

- ⚠️ **Discrepancia documental de conteo de tests:** el PRD (FR-05, AC-02) y la spec dicen "17
  tests"; el conteo real fresco da 16 funciones de test top-level (20 con subtests). Esta
  discrepancia ya existía en `verify-FEAT-001.md` ("17 tests, 0 fallos" en el resumen final, vs. "16
  tests nombrados" en `spec-FEAT-001.md`) — no es una regresión introducida por FEAT-002. La
  sustancia del criterio (los mismos tests que pasaban antes del movimiento siguen pasando, sin
  tocar lógica) se cumple por construcción del `git mv` puro y por evidencia fresca. No bloqueante,
  no requiere corrección en este ticket.

## Conclusión

Todos los FR (01–06), ambos NFR y los 7 AC del PRD tienen fila en la tabla de cobertura de la spec
y evidencia real implementada en el repo. La mitigación del threat model está en disco y
confirmada. El SAST reportado es coherente con el diff real. Se recomienda avanzar a RELEASE.
