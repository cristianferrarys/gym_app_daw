# SAST FEAT-001: Socio consulta su propio historial de pagos

| Field | Value |
|-------|-------|
| Ticket | FEAT-001 |
| Date | 2026-08-06 |
| Scope | Todo el código de los 3 bloques (infra, repositorios, capa HTTP) |

## Secrets

- ✅ F-SAST-01: sin secretos hardcodeados — grep sobre `*.go`/`*.yml`/`*.sql` sin resultados
  (excluyendo interpolación `${POSTGRES_*}` desde `.env`, nunca literales).
- ✅ `.env` está en `.gitignore`; `.env.example` solo tiene placeholders.

## Injection

- ✅ F-SAST-02 (SQL injection): las 4 queries de `internal/repository/` usan placeholders
  parametrizados (`$1`, `$2`, `$3`) — sin concatenación de strings ni `fmt.Sprintf` con input de
  usuario.
- ✅ F-SAST-03 (command injection): sin `os/exec` en el código de producción.
- N/A F-SAST-05/06/07/11/12 (path traversal, XSS, SSRF, upload, CSRF): no aplican — API JSON de
  solo lectura, sin filesystem, sin proxy a terceros, sin formularios.

## Unsafe functions / crypto

- ✅ F-SAST-04/08/17: sin `eval`, deserialización insegura, MD5/SHA1 para passwords, ni funciones
  inseguras sin justificar.

## Debug mode / logging

- 🟢 WARNING (no bloqueante): Gin corre en modo `debug` por defecto (no se llama
  `gin.SetMode(gin.ReleaseMode)` ni se lee `GIN_MODE`). En este proyecto **no** equivale a
  F-SAST-09 tal como lo define el catálogo (que describe stack traces/consolas de debug expuestas
  al cliente): `gin.Recovery()` ya está registrado explícitamente en `internal/router/router.go` y
  devuelve un 500 genérico sin filtrar detalle interno — verificado en
  `TestHandler_RepositoryFailure_Returns500`. El modo debug de Gin solo agrega logging de
  registro de rutas en el arranque (server-side, stdout), no cambia el comportamiento observable
  por un cliente. Recomendación no bloqueante: setear `GIN_MODE=release` en
  `docker-compose.yml` para producción — queda anotado para un ticket de hardening, no bloquea
  este gate.
- ✅ F-SAST-10 (logging de datos sensibles): `internal/middleware/requestlog.go` enmascara
  `codigo_acceso` a sus últimos 2 caracteres antes de loguear — verificado en la salida real de
  los tests (`path=/api/v1/socios/****11/pagos`).

## Dependencias (F-SAST-13/16) — `govulncheck`

**Primera corrida** (con el toolchain local, go1.26.1) encontró 13 vulnerabilidades alcanzables.
Repetida contra el toolchain **real de producción** (`golang:1.24-alpine`, go1.24.13, el que
`docker-compose.yml` usaba en ese momento) confirmó las mismas 13, con dos categorías distintas:

1. **3 vulnerabilidades en módulos de terceros** (independientes de la versión de Go):
   - 🔴 **GO-2026-5004 — SQL injection por confusión de placeholders con dollar-quoted strings**
     en `github.com/jackc/pgx/v5@v5.7.6` (alcanzable desde
     `internal/repository/pagos.go:46`). **Crítico.** Corregido subiendo a `pgx/v5@v5.9.2`.
   - 🟠 **GO-2026-5970 — loop infinito con input inválido** en `golang.org/x/text@v0.34.0`
     (alcanzable vía `pgxpool.NewWithConfig`). DoS. Corregido subiendo a `x/text@v0.40.0`.
   - 🟠 **GO-2026-5676 — agotamiento de memoria vía QPACK HTTP/3** en
     `github.com/quic-go/quic-go@v0.59.0` (dependencia transitiva de `gin`, alcanzable en el
     grafo de llamadas aunque el proyecto no usa HTTP/3 explícitamente). Corregido subiendo a
     `quic-go@v0.61.0`.

2. **11 CVEs de la librería estándar de Go**, todas "Fixed in: go1.25.x" — **ninguna con backport
   a la rama 1.24**, porque Go solo mantiene parches de seguridad para las 2 últimas versiones
   mayores, y 1.24 ya quedó fuera de esa ventana. Entre las alcanzables desde nuestro código:
   `crypto/tls` (DoS por retención de conexión con KeyUpdate no autenticado, y leak de privacidad
   en Encrypted Client Hello), `crypto/x509` (parseo ineficiente de hostname, validación de
   políticas ineficiente — vectores DoS en la verificación de certificados que hace
   `http.ListenAndServe`), `net/url` (parseo incorrecto de literales IPv6, alcanzable desde
   `pgxpool.ParseConfig`), `net/textproto`, `os`, `net`, `html/template`.

   **Mitigación:** subir el toolchain de Go de 1.24 a 1.26 en `go.mod` (`go 1.26.0`) y en
   `docker-compose.yml` (`golang:1.26-alpine`, imagen flotante — siempre trae el último parche de
   la rama 1.26). Re-verificado con `govulncheck` corriendo dentro del contenedor real
   `golang:1.26-alpine`: **0 vulnerabilidades alcanzables.**

- ⚠️ Informational (no bloqueante, sin código propio afectado): `golang.org/x/crypto@v0.54.0`
  incluye el paquete `openpgp`, marcado como no mantenido y "unsafe by design" por el propio
  equipo de Go (`GO-2026-5932`, sin fix disponible). `govulncheck` confirma que nuestro código no
  llama a ese paquete — es una dependencia transitiva de una funcionalidad no utilizada. Nada que
  corregir; queda documentado.

## Verificación post-fix

- `go build ./...`, `go vet ./...`, `gofmt -l .` — limpios.
- `go test ./...` — 17 tests, todos verdes, sin regresión.
- `docker compose up -d --build` (stack completo, imagen `golang:1.26-alpine`) — arranca
  correctamente; `curl` contra `AAA111` devuelve 200 con los 2 pagos esperados; contra `ZZZ999`
  devuelve 404 `SOCIO_NOT_FOUND`.
- `govulncheck` contra el toolchain real de producción (`golang:1.26-alpine`) — **0
  vulnerabilidades alcanzables.**

## Resumen

```
┌─────────────────────────────────────────────────────────────┐
│  /daw-security-sast — PASSED                                  │
├─────────────────────────────────────────────────────────────┤
│  Secrets:        ✅ F-SAST-01                                  │
│  Injection:       ✅ F-SAST-02, F-SAST-03                       │
│  Unsafe/crypto:   ✅ F-SAST-04, F-SAST-08, F-SAST-17             │
│  Debug/logging:   🟢 WARN (Gin debug mode, no bloqueante)         │
│                   ✅ F-SAST-10 (logging enmascarado)              │
│  Dependencias:    ✅ F-SAST-13 — 3 CVEs de módulos corregidas     │
│                     (pgx, x/text, quic-go) + toolchain Go         │
│                     1.24→1.26 (11 CVEs de stdlib sin backport)    │
│                     — 0 alcanzables tras el fix                    │
│                                                                │
│  ────────────────────────────────────────────────────────────│
│  Total: 0 Critical, 0 High abiertas, 1 Low/Informational       │
│    documentada (openpgp no alcanzable, sin fix disponible)      │
│  Report: docs/daw/security/sast-FEAT-001.md                     │
│  Next: gates.sast = true, cerrar CODE                            │
└─────────────────────────────────────────────────────────────┘
```
