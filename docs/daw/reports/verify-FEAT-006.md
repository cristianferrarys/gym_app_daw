# Verify — FEAT-006: Backend — CRUD de clientes

| Field | Value |
|-------|-------|
| Ticket | FEAT-006 |
| Date | 2026-08-13 |
| PRD | docs/daw/prd/prd-FEAT-006.md |
| Spec | docs/daw/specs/spec-FEAT-006.md |
| Threat model | docs/daw/security/threat-FEAT-006.md |
| SAST | docs/daw/security/sast-FEAT-006.md |
| Rounds | 2 |

## Veredicto

**Round 1: BLOCKED** — 2 FAILs, 1 WARN no bloqueante. Ver detalle abajo.

**Round 2: PASSED** — 0 FAILs, 2 WARNs no bloqueantes (`gates.verify = true`). Ver "Round 2" al final
de este documento.

## Trazabilidad PRD → Spec → Código → Tests

Las 12 AC del PRD (AC-01 a AC-12) tienen al menos un test pasante verificando su comportamiento real
(no solo status code — body, conteo de invocaciones al fake, ausencia explícita de la clave `id` en
`perfilSocioResponse`, aislamiento por `codigo_acceso`). Detalle completo por AC en el reporte del
subagente `daw-module-verifier` (round 1). Las 36 tests requeridos por el spec (10 Block 1 + 11
Block 2 + 15 Block 3) están presentes y en verde. `router.New` y sus 5 call sites (`main.go` + 4 en
`pagos_test.go`) compilan con la firma nueva. Regresión cero sobre `PagoHandler` (sus tests
existentes siguen pasando sin modificar aserciones).

## FAIL 1 — F-VER-03: cobertura de `internal/handlers/clientes.go` por debajo del mínimo

`go test -p 1 -coverprofile=... ./internal/handlers/...` → **73.7%** de statements del paquete
(mínimo del proyecto: 80% lines/branches/functions, `.daw/rules/testing.instructions.md`). Desglose
por función (`go tool cover -func`), específico del archivo nuevo de este ticket:

| Función | Coverage |
|---|---|
| `CrearCliente` | 82.4% |
| `ListarClientes` | 72.7% |
| `ActualizarCliente` | 60.0% |
| `CambiarEstado` | 52.9% |
| `GetPerfil` | 70.0% |

El subagente de verificación clasificó esto como WARN (razonando que el spec solo exige "al menos 1
de los 5 endpoints nuevos" para el caso de error genérico 500, ya cubierto por `CrearCliente`). Se
revisó y se corrige acá: F-VER-03 no tiene excepción por lo que el spec pidió explícitamente — aplica
sobre **todo** el código nuevo/modificado, y varias ramas de `ActualizarCliente`/`CambiarEstado` (los
caminos 404/409/500 individuales de cada handler, no solo el ejemplo genérico de `CrearCliente`)
quedan sin test propio. Esto es lo que arrastra la función a 52.9%–60%.

**Acción:** volver a CODE a agregar los tests sad-path faltantes por handler (no uno genérico
compartido) hasta que las 5 funciones nuevas superen el 80% individualmente.

## FAIL 2 — Rule #-1: evidencia TDD no provista

Ninguno de los 3 bloques (`007d1bc`, `9243c48`, `65f3079`) tiene un reporte de `daw-implementer`
adjunto ni una nota en `.daw-state.json.history` registrando qué test falló antes de que el código de
producción existiera. La sesión de CODE para FEAT-006 se retomó en curso (Blocks 1 y 2 ya estaban
committeados de una sesión anterior; Block 3 se encontró ya implementado en el working tree al
retomar el ticket) — no hay evidencia recuperable de que el ciclo red→green se haya respetado para
ninguno de los 3 bloques, a diferencia de FEAT-005 donde el verificador de esta fase pudo reproducir
independientemente el fallo original.

**Acción:** este FAIL no es corregible retroactivamente sin reescribir historia. Queda documentado
como gap de proceso — no bloquea por evidencia de código (la suite es real y pasa), pero sí queda
registrado como incumplimiento de Rule #-1 de `testing.instructions.md` para este ticket.

**Decisión del usuario (2026-08-13):** aceptar como deuda documentada, sin reconstruir evidencia
equivalente. No bloquea el paso a RELEASE una vez resuelto el FAIL de cobertura.

## WARN — golangci-lint no verificable

No está instalado en este entorno. El spec lo marca "si está disponible" (no bloqueante). `go vet` y
`gofmt -l .` sí se corrieron y están limpios.

## Threat model / SAST

Confirmado en código real durante VERIFY: `uuid.Parse` antes de tocar el service en
`ActualizarCliente`/`CambiarEstado` (mitigación R-05), `crypto/rand.Int` sin sesgo de módulo en
`generateCodigoAcceso` (relacionado a R-04), tabla sentinel→HTTP del spec respetada literalmente,
mensajes de error 500 genéricos verificados por test (detalle real solo en `log.Printf`). SAST (fase
CODE, `docs/daw/security/sast-FEAT-006.md`): PASSED, 0 critical/high, 0 dependencias nuevas.

## Determinismo de la suite

`go test ./...` (paralelismo default) es flaky por diseño: `internal/repository` e
`internal/handlers` son binarios de test separados que escriben ambos sobre `clientes` en el mismo
Postgres compartido. Confirmado reproduciendo el fallo (`TestListarClientes_ExplicitPageSize`
esperando total=5, obteniendo 6). `go test -p 1 ./...` corrido 2 veces consecutivas: 100% verde,
sin filas huérfanas (solo el seed `AAA111`/`BBB222`/`CCC333` sobrevive). Documentado en `AGENTS.md`.

## Conclusión (round 1)

La lógica de negocio (repository, service, handler, router, main.go) implementa exactamente lo que
especifica `docs/daw/specs/spec-FEAT-006.md`, sin desviaciones, y las 12 AC del PRD están cubiertas
funcionalmente. No se aprueba el paso a RELEASE todavía: se vuelve a CODE a cerrar el FAIL de
cobertura (accionable) antes de reintentar VERIFY. El FAIL de evidencia TDD queda documentado como
deuda de proceso de este ticket, a criterio del usuario si amerita una acción adicional.

---

## Round 2 — corrective loop cerrado

**Fecha:** 2026-08-13. **Commit del fix:** `a53b5d3` (solo `backend/internal/handlers/clientes_test.go`
+ `docs/daw/security/sast-FEAT-006.md`, sin cambios en código de producción).

### Fix aplicado

9 tests sad-path nuevos en `clientes_test.go` sobre las ramas de error individuales que arrastraban
la cobertura: `CrearCliente`/`ErrCodigoAccesoExhausted`→500, `ListarClientes`/error genérico→500,
`ActualizarCliente`/{body inválido→400, `ErrEmailTaken`→409, error genérico→500}, `CambiarEstado`/
{UUID inválido→400, `ErrClienteNotFound`→404, error genérico→500}, `GetPerfil`/error genérico→500.

### Verificación independiente (F-VER-03)

`daw-module-verifier` re-corrió `go test -p 1 -count=1 -coverprofile=... ./internal/handlers/...`
por su cuenta (no confió en los números reportados) y cruzó con `go tool cover -func`:

| Función | Round 1 | Round 2 |
|---|---|---|
| `internal/handlers` (paquete) | 73.7% | **99.0%** |
| `CrearCliente` | 82.4% | 100.0% |
| `ListarClientes` | 72.7% | 100.0% |
| `ActualizarCliente` | 60.0% | 100.0% |
| `CambiarEstado` | 52.9% | 100.0% |
| `GetPerfil` | 70.0% | 100.0% |

Confirmado también con `git diff a53b5d3~1 a53b5d3 --stat` que el fix no tocó código de producción —
solo tests y el reporte SAST.

### Re-verificación completa (no solo el punto que falló)

Las 12 AC, los 3 bloques del spec (ahora 50 tests: 12 repository + 15 service + 23 handlers) y la
regresión sobre `PagoHandler` se re-confirmaron desde cero en este round, no solo el punto de
cobertura. `go test -p 1 -count=1 ./...` completo: verde 2 veces consecutivas, sin filas huérfanas.
`go vet`/`gofmt -l .`: limpios. SAST round 2: PASSED, 0 critical/high, sin cambios de superficie de
ataque (solo tests).

### TDD evidence — deuda de proceso, no bloqueante

Confirmado en round 2 que sigue siendo el mismo gap ya documentado en round 1 y aceptado
explícitamente por el usuario: no se re-flagea como FAIL bloqueante.

## Conclusión (round 2)

**Verdict: PASSED — 0 FAILs, 2 WARNs no bloqueantes** (golangci-lint no disponible en este entorno;
evidencia TDD aceptada como deuda documentada). `gates.verify = true`. Se recomienda avanzar a
RELEASE.
