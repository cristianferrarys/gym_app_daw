# Spec FEAT-002: Reestructurar el repo en backend/ + frontend/

| Field | Value |
|-------|-------|
| Ticket | FEAT-002 |
| PRD | docs/daw/prd/prd-FEAT-002.md |
| Tier | FEATURE |
| Date | 2026-08-06 |
| Spec loops | 0 |

## Summary

Movimiento estructural puro: todo el código Go de FEAT-001 (`go.mod`, `go.sum`, `cmd/`,
`internal/`, `db/`) pasa a `backend/` vía `git mv` (preserva historial de rename), sin tocar
lógica ni tests. `docker-compose.yml` permanece en la raíz con su build context y volumen
apuntando a `backend/`. `AGENTS.md` documenta la nueva convención. Un hallazgo del threat model
(sin `.dockerignore`, `.env` podía terminar dentro de la imagen) se corrige de paso, ya que el
nuevo contexto acotado (`./backend`) lo resuelve estructuralmente y se agrega un `.dockerignore`
como defensa adicional.

## Coverage: PRD → blocks

| Requirement | Covered by |
|---|---|
| FR-01 | Block 1 |
| FR-02 | Block 1 |
| FR-03 | Block 1 |
| FR-04 | Block 1 |
| FR-05 | Block 1 |
| FR-06 | Block 1 |
| NFR-01 | Strategy: Block 1 — el movimiento no toca contenido de archivos Go (solo ubicación), el comportamiento es idéntico por construcción; se verifica empíricamente con AC-04 |
| NFR-02 | Strategy: Block 1 — `docker compose up` no cambia su forma de arrancar, solo el path del build context; se verifica empíricamente con AC-03 |

## Dependencies between blocks

Ninguna — bloque único, es una operación atómica (mover + actualizar referencias + verificar).

## Block 1 — Mover backend/ a su propio directorio

**Files**

Movidos con `git mv` (contenido sin modificar, solo ubicación):
- `go.mod` → `backend/go.mod`
- `go.sum` → `backend/go.sum`
- `cmd/api/main.go` → `backend/cmd/api/main.go`
- `internal/apierr/response.go` → `backend/internal/apierr/response.go`
- `internal/config/config.go` → `backend/internal/config/config.go`
- `internal/database/postgres.go` → `backend/internal/database/postgres.go`
- `internal/database/postgres_test.go` → `backend/internal/database/postgres_test.go`
- `internal/handlers/pagos.go` → `backend/internal/handlers/pagos.go`
- `internal/handlers/pagos_test.go` → `backend/internal/handlers/pagos_test.go`
- `internal/middleware/ratelimit.go` → `backend/internal/middleware/ratelimit.go`
- `internal/middleware/requestlog.go` → `backend/internal/middleware/requestlog.go`
- `internal/models/cliente.go` → `backend/internal/models/cliente.go`
- `internal/models/pago.go` → `backend/internal/models/pago.go`
- `internal/repository/clientes.go` → `backend/internal/repository/clientes.go`
- `internal/repository/clientes_test.go` → `backend/internal/repository/clientes_test.go`
- `internal/repository/pagos.go` → `backend/internal/repository/pagos.go`
- `internal/repository/pagos_test.go` → `backend/internal/repository/pagos_test.go`
- `internal/router/router.go` → `backend/internal/router/router.go`
- `internal/services/pagos.go` → `backend/internal/services/pagos.go`
- `internal/services/pagos_test.go` → `backend/internal/services/pagos_test.go`
- `db/init.sql` → `backend/db/init.sql`
- `db/init_test.sh` → `backend/db/init_test.sh`

Nuevos:
- `backend/.dockerignore` (new) — excluye `.env`, `*.env`, `.git` del build context (mitigación
  del threat model — defensa en profundidad además del acotamiento de contexto).

Modificados:
- `docker-compose.yml` — `api.build.context` pasa de `.` a `./backend`; el volumen de
  `init.sql` pasa de `./db/init.sql:...` a `./backend/db/init.sql:...`.
- `AGENTS.md` — sección "Architecture conventions" → "Folder structure": documenta la separación
  `backend/` (Go) / `frontend/` (React, todavía no existe).
- `.env.example` — el comentario que referencia `internal/config/config.go` pasa a
  `backend/internal/config/config.go`.

Sin cambios (verificado, no requieren modificación):
- `docs/`, `.daw/`, `CLAUDE.md`, `CHANGELOG.md`, `.gitignore` — `.gitignore`'s `.env` no está
  anclado a la raíz (`.env`, no `/.env`), sigue matcheando sin importar dónde se cree el archivo.
- `docs/daw/specs/spec-FEAT-001.md`, `docs/daw/reports/verify-FEAT-001.md`,
  `docs/daw/security/sast-FEAT-001.md` — quedan con las rutas de raíz que eran ciertas cuando se
  escribieron; son snapshots históricos de una fase ya cerrada, no se reescriben (decisión
  explícita, ver PRD).

**Logic**

1. `git mv` de cada archivo/directorio listado arriba — nunca borrar y recrear, para que Git
   detecte el rename y el historial (`git log --follow`) siga siendo legible.
2. Crear `backend/.dockerignore`.
3. Editar `docker-compose.yml`: `context: .` → `context: ./backend` en el servicio `api`; el
   volumen `./db/init.sql:/docker-entrypoint-initdb.d/init.sql:ro` →
   `./backend/db/init.sql:/docker-entrypoint-initdb.d/init.sql:ro`.
4. Editar `AGENTS.md` → "Folder structure" para reflejar el split `backend/`/`frontend/`.
5. Editar el comentario de `.env.example`.
6. Verificar que no queda ningún `.go`, `go.mod` o `go.sum` fuera de `backend/`.

**API contract**

N/A — no se crea ni modifica ningún endpoint. El contrato de
`GET /api/v1/socios/{codigo_acceso}/pagos` es exactamente el mismo (ver NFR-01).

**Data model**

N/A — sin cambios de esquema.

**Input validation**

N/A — sin código nuevo que reciba input.

**Error handling**

No hay errores en tiempo de ejecución nuevos (es una reubicación de archivos, no lógica). Los
"errores" relevantes son de build/verificación: si `go build ./...` falla dentro de `backend/`
después del movimiento, o si `docker compose build` falla por una ruta mal actualizada, el bloque
se considera incompleto — no hay manejo en código, hay un criterio de cierre verificable (abajo).

**Required tests**

*(Verificaciones ejecutadas por quien implementa, con evidencia en su reporte — no es código nuevo
bajo test, es la prueba de que el movimiento no rompió nada.)*

- [ ] `go build ./...` (dentro de `backend/`) sin errores — valida AC-01.
- [ ] `go test ./... -v -count=1` (dentro de `backend/`, con `docker compose up -d db` corriendo)
      — los mismos 17 tests de antes pasan — valida AC-02.
- [ ] `docker compose up -d --build` (desde la raíz) — `db` y `api` arrancan correctamente,
      confirma que el nuevo build context (`./backend`) resuelve bien — valida AC-03 y el WARN
      del arch-auditor sobre verificar el build tras el move.
- [ ] `curl http://127.0.0.1:8080/api/v1/socios/AAA111/pagos` — misma respuesta (200, mismos 2
      pagos) que antes del movimiento — valida AC-04.
- [ ] `find . -path ./.git -prune -o \( -name '*.go' -o -name go.mod -o -name go.sum \) -print`
      — todos los resultados están bajo `backend/` — valida AC-05.
- [ ] Lectura de `AGENTS.md` → "Architecture conventions" → "Folder structure" — menciona
      `backend/` y `frontend/` — valida AC-06.
- [ ] `ls` en la raíz del repo — `docs/`, `.daw/`, `AGENTS.md`, `CLAUDE.md`, `CHANGELOG.md`,
      `.env.example`, `.gitignore` presentes, sin cambios de contenido salvo lo ya documentado —
      valida AC-07.
- [ ] Confirmar que `backend/.dockerignore` existe y excluye `.env`/`*.env`/`.git` — valida la
      mitigación del threat model.

**Completion criterion**

Los 8 checks de arriba pasan; `git status`/`git diff --stat -M` muestra los archivos movidos como
renames (`R`), no como pares delete+add.

## Final verification

- `go build ./...`, `go vet ./...`, `gofmt -l .` limpios dentro de `backend/`.
- `go test ./...` (17 tests) verde dentro de `backend/`.
- `docker compose up -d --build` levanta el stack completo desde la raíz; `curl` reproduce AC-04.
- `AGENTS.md` y `.env.example` reflejan las rutas nuevas.
- Ningún archivo Go fuera de `backend/`.

## Rollback considerations

Trivial: `git revert` del commit del bloque restaura los archivos a sus ubicaciones originales
(son los mismos `git mv`, en reversa). No hay migración de datos ni estado persistente involucrado
— es un cambio puramente de árbol de archivos.
