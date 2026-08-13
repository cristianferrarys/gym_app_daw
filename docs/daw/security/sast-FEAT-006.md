# SAST FEAT-006: Backend — CRUD de clientes

| Field | Value |
|-------|-------|
| Ticket | FEAT-006 |
| Date | 2026-08-13T17:05:00Z |
| Scope | `backend/internal/repository/clientes.go`, `backend/internal/services/clientes.go`, `backend/internal/handlers/clientes.go` (+ sus tests), `backend/internal/router/router.go`, `backend/cmd/api/main.go`, stubs `fakeClienteRepo` en `pagos_test.go` (services/handlers) |
| Rounds | 2 (round 2: +9 tests sad-path agregados en el corrective loop de VERIFY para cerrar F-VER-03, sin cambios en código de producción) |

## Secretos (F-SAST-01)

✅ `git diff` sobre el scope sin patrones de API key/password/token/connection string. `.env` está en
`.gitignore` (línea 13) y no aparece en `git status`.

## Inyección (F-SAST-02/03/05)

✅ `internal/repository/clientes.go`: las 5 queries nuevas (`Create`, `List` ×2, `UpdateDatos`,
`UpdateEstado`) usan exclusivamente placeholders `$1..$N` de pgx — cero concatenación/interpolación
de strings de usuario en SQL. Ningún dato de usuario llega a `exec`/`spawn`/`system` ni se usa para
construir un path de archivo.
✅ `:id` de path (`PUT/PATCH /clientes/:id`) se valida con `uuid.Parse` antes de tocar el service o el
repositorio (`internal/handlers/clientes.go:127,160`) — mitigación R-05 del threat model.

## XSS (F-SAST-06)

✅ N/A — API JSON pura vía `apierr.Success`/`apierr.Error` (Gin `c.JSON`), sin renderizado HTML ni
`innerHTML` en juego.

## Funciones inseguras / crypto débil (F-SAST-04/08/17)

✅ Sin `eval`/deserialización insegura. `generateCodigoAcceso` (`internal/services/clientes.go:150`)
usa `crypto/rand.Int` por carácter — no `math/rand`, sin sesgo de módulo (evita `% len(alphabet)`
sobre bytes crudos). Confirmado como elección correcta en PLAN.

## Resto de categorías obligatorias (F-SAST-07/09/10/11/12/14/15)

✅ SSRF: N/A, sin llamadas HTTP salientes.
✅ Debug mode en producción: sin endpoint `/debug` agregado; `router.go` no reintroduce
`/accesos/debug` (RNF-03).
✅ Logging de datos sensibles (F-SAST-10): `log.Printf` en los 5 handlers loguea solo el error
interno (`err`), nunca el body de la request (nombre/email/teléfono no son secretos, pero tampoco se
loguean) — mismo patrón que `GetHistorial` (FEAT-001).
✅ Upload sin restricciones: N/A.
✅ CSRF: N/A — API sin cookies de sesión (auth fuera de alcance, riesgo ya aceptado en threat model
FEAT-006).
✅ Validación de input incompleta (F-SAST-14): tags `binding:"required,max=N"`/`email`/
`oneof=activo inactivo moroso` en los 3 DTOs de request cubren longitud, formato y whitelist —
verificado con tests (`nombre` vacío, `email` inválido, `estado` fuera de whitelist → 400).
✅ Manejo de errores que filtra internos (F-SAST-15): los 5 handlers devuelven siempre un mensaje
genérico (`"ocurrió un error interno"`) en el 500; el detalle real (incluido cualquier mensaje de pgx)
solo va a `log.Printf`, nunca al body de la respuesta HTTP — verificado por
`TestHandler_RepositoryFailure_Returns500`-equivalente sobre los endpoints nuevos.

## Dependencias (F-SAST-13/16)

✅ `git diff backend/go.mod backend/go.sum` entre el estado previo y esta rama: sin cambios — cero
dependencias nuevas. `validator/v10` usado para los tags `binding` ya era dependencia indirecta de
Gin antes de este ticket (confirmado en PLAN).

## Round 2 — tests sad-path agregados (corrective loop de VERIFY)

`git diff backend/internal/handlers/clientes_test.go` (9 tests nuevos: cobertura de las ramas de
error individuales de `ListarClientes`/`ActualizarCliente`/`CambiarEstado`/`GetPerfil`/
`CrearCliente` que faltaban para F-VER-03). Sin cambios en código de producción. Sin secretos, sin
queries nuevas (usan `fakeClienteRepo`, no Postgres), sin nuevos endpoints ni superficie de ataque.
Los mensajes de error verificados siguen siendo genéricos (`assert.Equal(t, "INTERNAL_ERROR", ...)`),
consistente con F-SAST-15 ya confirmado en round 1.

## Suppressions

Ninguna — no hubo hallazgos Medium que requirieran supresión documentada.

## Resultado

```
┌─────────────────────────────────────────────────────────────┐
│  /daw-security-sast — PASSED                                 │
├─────────────────────────────────────────────────────────────┤
│                                                                │
│  Secrets:      ✅ F-SAST-01: sin hardcoded secrets            │
│  Injection:    ✅ F-SAST-02/03/05: queries parametrizadas,    │
│                   :id validado como UUID antes del service    │
│  XSS/unsafe:   ✅ F-SAST-04/06/08/17: API JSON pura,           │
│                   crypto/rand sin sesgo de módulo              │
│  Dependencies: ✅ F-SAST-13/16: 0 nuevas dependencias          │
│                                                                │
│  Suppressions: 0                                               │
│                                                                │
│  ────────────────────────────────────────────────────────────  │
│  Total: 16 clean, 0 vulnerabilities (0 critical, 0 high)       │
│  Report: docs/daw/security/sast-FEAT-006.md                    │
│  Next: gates.sast = true → reintentar VERIFY                   │
└─────────────────────────────────────────────────────────────┘
```
