# SAST FEAT-008: CRUD de planes de membresía

| Field | Value |
|-------|-------|
| Ticket | FEAT-008 |
| Date | 2026-08-19T23:10:00Z |
| Scope | `internal/repository/planes.go`, `internal/services/planes.go`, `internal/handlers/planes.go`, `internal/router/router.go`, `cmd/api/main.go`, `db/init.sql`, `db/init_test.sh`, y los ajustes mecánicos en `internal/handlers/clientes_test.go`/`pagos_test.go` |

```
┌─────────────────────────────────────────────────────────────┐
│  /daw-security-sast — PASSED                                  │
├─────────────────────────────────────────────────────────────┤
│                                                              │
│  Secrets:                                                    │
│    ✅ F-SAST-01: sin secretos hardcodeados en el código nuevo.│
│       El DSN de Postgres se arma desde variables de entorno   │
│       (internal/config/config.go, sin cambios en este ticket).│
│       `.env` está en `.gitignore` (línea 13).                 │
│                                                              │
│  Injection:                                                  │
│    ✅ F-SAST-02: todas las queries de planes.go parametrizadas│
│       ($1, $2, $3, $4) vía pgx — sin concatenación de strings.│
│       Verificado en Create, List, Update, Delete.              │
│    N/A F-SAST-03 (command injection): no hay llamadas a       │
│       exec/spawn/system en el código de este ticket.           │
│    N/A F-SAST-05 (path traversal): sin manejo de rutas de      │
│       archivo en este ticket.                                  │
│                                                              │
│  XSS y funciones inseguras:                                   │
│    N/A F-SAST-06: backend puro, sin renderizado HTML.          │
│    ✅ F-SAST-04/17: sin eval/exec/deserialización insegura.     │
│    N/A F-SAST-08 (crypto débil): este ticket no maneja          │
│       contraseñas ni hashing — precio/nombre/duración no son    │
│       credenciales.                                             │
│                                                              │
│  Otras categorías obligatorias:                                │
│    N/A F-SAST-07 (SSRF): sin llamadas salientes a URLs           │
│       controladas por el usuario.                                │
│    N/A F-SAST-09 (debug mode): sin flags de debug nuevos.        │
│    ✅ F-SAST-10 (logging de datos sensibles): `log.Printf` solo   │
│       registra el error interno (nunca precio/nombre de un        │
│       socio — planes no maneja PII), y nunca viaja al body de      │
│       la respuesta (planes.go:63-64, 76-77, 110-111, 131-132).      │
│    N/A F-SAST-11 (upload sin restricciones): sin manejo de         │
│       archivos.                                                    │
│    N/A F-SAST-12 (CSRF): API stateless sin cookies de sesión        │
│       (sin auth en esta versión, decisión de alcance ya aceptada    │
│       — ver threat-FEAT-008.md).                                    │
│    ✅ F-SAST-14 (validación de input incompleta): nombre            │
│       (required, max=80), precio (required, gt=0), duracion_dias    │
│       (required, gt=0) vía binding de Gin + CHECK en DB —            │
│       doble capa, igual criterio que clientes.                       │
│    ✅ F-SAST-15 (manejo de errores que filtra internals): todos      │
│       los 500 devuelven "ocurrió un error interno" genérico;          │
│       el detalle real solo va a log.Printf server-side.                │
│       Verificado además por TestPlanHandler_RepositoryFailure_         │
│       Returns500 (asserts que el detalle no está en el body).          │
│                                                              │
│  Dependencies:                                                │
│    ✅ F-SAST-13/16: sin dependencias nuevas (go.mod/go.sum sin   │
│       cambios en este ticket — confirmado con git diff).          │
│    ⚠️ govulncheck no está instalado en este entorno — mismo       │
│       WARN no bloqueante que en FEAT-006/FEAT-007 (no hay          │
│       dependencias nuevas que auditar de todas formas).            │
│                                                              │
│  Suppressions: 0 (ningún Medium a suprimir — no hubo hallazgos     │
│  Medium/Critical/High)                                          │
│                                                              │
│  ────────────────────────────────────────────────────────────│
│  Total: 12 clean, 0 vulnerabilities (0 critical, 0 high, 0 medium)│
│  Report: docs/daw/security/sast-FEAT-008.md                    │
│  Next: gates.sast = true, avanzar a VERIFY                     │
└─────────────────────────────────────────────────────────────┘
```
