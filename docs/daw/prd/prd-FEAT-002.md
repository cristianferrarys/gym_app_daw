# PRD FEAT-002: Reestructurar el repo en backend/ + frontend/

| Field | Value |
|-------|-------|
| Ticket | FEAT-002 |
| Tracker | none |
| Date | 2026-08-06 |
| PRD loops | 0 |

## Context and Problem

FEAT-001 construyó el backend Go directamente en la raíz del repo (`go.mod`, `cmd/`, `internal/`,
`db/`). Esa decisión se tomó a propósito para no bloquear el primer ticket con una discusión de
layout, con el acuerdo explícito de reestructurar apenas cerrara ese ticket y antes de arrancar el
frontend (React + Vite, ya declarado en `AGENTS.md` → Stack).

Mezclar el proyecto Go y el futuro proyecto de frontend en la misma raíz genera fricción real: los
comandos de cada stack (`go test`, `npm run dev`) necesitan correrse desde directorios distintos,
las herramientas de cada editor infieren mal la raíz del proyecto, y `.gitignore` termina con
patrones que tienen que discriminar entre ambos ecosistemas en vez de vivir cada uno en el suyo.

Este ticket mueve el código existente a `backend/` y deja `frontend/` como el lugar donde el
próximo ticket empieza a trabajar — no crea ningún archivo de frontend todavía.

## Goals

Que el código Go de FEAT-001 quede en `backend/` sin ningún cambio de comportamiento observable
(mismos tests pasando, mismo endpoint respondiendo igual), con `docker-compose.yml` en la raíz
apuntando a `backend/` como build context, y `AGENTS.md` documentando la convención resultante.

## Functional Requirements

- FR-01: El sistema debe mover el código Go existente (`go.mod`, `go.sum`, `cmd/`, `internal/`,
  `db/`) a `backend/`, preservando el mismo import path del módulo (`github.com/gymapp/backend`) y
  todo el comportamiento actual.
- FR-02: `docker-compose.yml` debe permanecer en la raíz del repo, con el build context del
  servicio `api` apuntando a `./backend` y el volumen de `init.sql` apuntando a
  `./backend/db/init.sql`.
- FR-03: El resto de los archivos del proyecto (`docs/`, `.daw/`, `AGENTS.md`, `CLAUDE.md`,
  `CHANGELOG.md`, `.env.example`, `.gitignore`) debe permanecer en la raíz, sin cambios de
  contenido salvo los estrictamente necesarios para reflejar las nuevas rutas.
- FR-04: `AGENTS.md`, sección "Architecture conventions" → "Folder structure", debe actualizarse
  para documentar la separación `backend/` + `frontend/`.
- FR-05: Los 17 tests existentes deben seguir pasando después de la reestructuración, sin
  modificar su lógica — solo su ubicación en disco.
- FR-06: `docker compose up`, ejecutado desde la raíz del repo, debe seguir levantando el stack
  completo (`db` + `api`) con un solo comando, igual que antes de este ticket.

## Non-Functional Requirements

- NFR-01: La reestructuración no debe introducir ningún cambio de comportamiento observable en
  `GET /api/v1/socios/{codigo_acceso}/pagos` — mismos códigos de respuesta y mismo shape JSON para
  las mismas peticiones que antes del ticket.
- NFR-02: `docker compose up` debe dejar el stack operativo en menos de 2 minutos desde un entorno
  limpio (heredado de RNF-06 del PRD madre / NFR-03 de `prd-FEAT-001.md`).

## Acceptance Criteria

- AC-01 (FR-01): WHEN se ejecuta `go build ./...` dentro de `backend/`, THE sistema SHALL
  compilar sin errores.
- AC-02 (FR-01, FR-05): WHEN se ejecuta `go test ./...` dentro de `backend/` con la base de datos
  dockerizada corriendo, THE sistema SHALL pasar los mismos 17 tests que pasaban antes de la
  reestructuración.
- AC-03 (FR-02, FR-06): WHEN se ejecuta `docker compose up -d --build` desde la raíz del repo, THE
  sistema SHALL levantar `db` y `api` correctamente, con `api` sirviendo en el puerto configurado.
- AC-04 (FR-01, NFR-01): WHEN se hace `curl` contra `GET /api/v1/socios/AAA111/pagos` con el stack
  levantado tras la reestructuración, THE sistema SHALL devolver la misma respuesta (200, los
  mismos 2 pagos) que devolvía antes de mover los archivos.
- AC-05 (FR-01): IF queda algún archivo `.go`, `go.mod` o `go.sum` fuera de `backend/` después de
  la reestructuración, THEN THE sistema SHALL considerar la migración incompleta — no debe quedar
  código Go disperso entre la raíz y `backend/`.
- AC-06 (FR-04): WHEN se lee `AGENTS.md` → "Architecture conventions" → "Folder structure", THE
  sistema SHALL describir la separación `backend/` / `frontend/` vigente.
- AC-07 (FR-03): WHEN se lista el contenido de la raíz del repo tras la reestructuración, THE
  sistema SHALL mostrar `docs/`, `.daw/`, `AGENTS.md`, `CLAUDE.md`, `CHANGELOG.md`,
  `.env.example` y `.gitignore` en el mismo lugar que antes, sin cambios de contenido salvo las
  rutas que FR-02 exige actualizar.

## Out of Scope

- Crear `frontend/` o cualquier código de frontend — es trabajo de un ticket futuro, este ticket
  solo deja el lugar preparado.
- Cambiar el import path del módulo Go (`github.com/gymapp/backend` se mantiene igual).
- Cualquier cambio de comportamiento funcional del endpoint existente (eso ya lo prohíbe NFR-01).
- Agregar nuevas dependencias de Go.
- Resolver la ambigüedad "layer-first vs domain-first" dentro de `internal/` — quedó pendiente por
  separado en `AGENTS.md` y no es parte de este ticket.
- Cualquier cambio a la lógica de negocio, esquema de base de datos o tests de FEAT-001 — este
  ticket es un movimiento de archivos, no una reimplementación.

## Risks and Mitigations

- Riesgo: romper referencias relativas al mover archivos — `docker-compose.yml` (build context,
  volumen de `init.sql`), y `db/init_test.sh` (que puede asumir rutas relativas a su propia
  ubicación). Mitigación: correr la suite completa de tests y levantar el stack Docker después de
  mover, no solo revisar visualmente los paths.
- Riesgo: `.gitignore` con patrones que dejen de matchear tras el movimiento (por ejemplo, si algún
  patrón asumiera una ruta relativa a la raíz que ahora corresponde a `backend/`). Mitigación:
  revisar `.gitignore` explícitamente como parte de este ticket y confirmar que `.env` sigue
  ignorado correctamente.
- Riesgo: perder historial de `git log`/`git blame` legible en los archivos movidos si el
  movimiento no se hace de forma que Git detecte el rename. Mitigación: usar `git mv` en vez de
  borrar y recrear archivos.

## Dependencies

- Depende de que FEAT-001 ya esté integrado en la rama base — está mergeado en `master`.
- PRD madre: `docs/daw/prd/PRD.md` (RNF-06, entorno operativo con un solo comando).
- `docs/daw/prd/prd-FEAT-001.md` (NFR-03) — el requisito que este ticket preserva sin cambios.
- Sin dependencias nuevas de terceros.
