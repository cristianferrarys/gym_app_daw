# SAST FEAT-007: Frontend — CRUD de clientes

| Field | Value |
|-------|-------|
| Ticket | FEAT-007 |
| Date | 2026-08-13 |
| Scope | `frontend/src/features/clientes/**`, `frontend/src/App.tsx`, `frontend/src/App.module.css`, `frontend/src/App.test.tsx` |

## Secretos

- ✅ F-SAST-01: sin patrones de API key/password/token/connection string hardcodeados en el scope
  (`grep` sobre `(api[_-]?key|secret|password|token)\s*[:=]\s*['"]...` → sin resultados).
- ✅ `.env` está en `.gitignore` (raíz y `frontend/.gitignore`).

## Injection

- ✅ F-SAST-02 (SQL/NoSQL injection): no aplica — este ticket es 100% frontend, sin queries a base
  de datos.
- ✅ F-SAST-03 (command injection): sin `exec`/`spawn`/`system` en el scope.
- ✅ F-SAST-05 (path traversal): sin manejo de rutas de archivo en el scope.

## XSS y funciones inseguras

- ✅ F-SAST-06 (XSS): `grep -rn "dangerouslySetInnerHTML"` sobre el scope → 0 usos reales, solo 2
  comentarios que documentan la prohibición (`TablaClientes.tsx:21`, `FilaCliente.tsx:31`). Sin
  `.innerHTML` tampoco. Todo el contenido (incluidos mensajes de error del backend) se renderiza
  como texto JSX, que React escapa por defecto.
- ✅ F-SAST-04/F-SAST-17 (funciones inseguras / deserialización insegura): sin `eval()`, `new
  Function()`, ni deserialización de datos no confiables — `response.json()` de `fetch` es el único
  parseo, tipado, sin `eval` de por medio.
- ✅ F-SAST-08 (crypto débil): no aplica — sin operaciones criptográficas en este ticket.

## Resto de categorías obligatorias

- ✅ F-SAST-07 (SSRF): las cuatro funciones de `api/clientes.ts` construyen la URL a partir de
  `import.meta.env.VITE_API_BASE_URL` (config del build, no input de usuario) + `encodeURIComponent(id)`
  donde `id` es un UUID devuelto por la propia API (`clientes.ts:100-103,146-147`) — ningún input de
  usuario determina el host de destino.
- ✅ F-SAST-09 (debug mode en producción): sin flags de debug ni endpoints de diagnóstico agregados.
- ✅ F-SAST-10 (logging de datos sensibles): `grep -rn "console\."` sobre el scope → 0 resultados;
  ningún dato de cliente (PII) se loguea.
- ✅ F-SAST-11 (upload sin restricciones): no aplica — sin funcionalidad de carga de archivos.
- ✅ F-SAST-12 (CSRF): no aplica — sin cookies de sesión ni autenticación (fuera de alcance del
  proyecto, riesgo ya aceptado y documentado en `threat-FEAT-007.md`).
- ✅ F-SAST-14 (validación de input incompleta): `FormularioAltaCliente.tsx`/`FilaCliente.tsx`
  validan `nombre`/`telefono` (no vacíos) y `email` (regex) en cliente antes de enviar, reflejando
  las mismas reglas que el backend ya aplica vía `binding` de Gin — validación duplicada
  intencionalmente (defensa en profundidad + UX), no ausente.
- ✅ F-SAST-15 (error handling que filtra internals): los mensajes de error mostrados al usuario son
  siempre el `message` genérico que el backend ya devuelve en `error.message` (NFR-03 del PRD) —
  ningún componente construye ni expone detalle interno (stack trace, SQL, etc.).

## Dependencias

- ✅ F-SAST-13/F-SAST-16: `npm audit --production` → **0 vulnerabilities**. Ninguna dependencia
  nueva agregada en este ticket (confirmado por `git diff` sobre `package.json`/`package-lock.json`
  durante la auditoría de arquitectura del Block 4).

## Suppressions

Ninguna — no hubo hallazgos Medium que requieran supresión documentada.

## Resultado

```
┌─────────────────────────────────────────────────────────────┐
│  /daw-security-sast — PASSED                                  │
├─────────────────────────────────────────────────────────────┤
│  Secrets: ✅ F-SAST-01                                         │
│  Injection: ✅ F-SAST-02/03/05                                  │
│  XSS y funciones inseguras: ✅ F-SAST-04/06/08/17               │
│  Resto de categorías: ✅ F-SAST-07/09/10/11/12/14/15             │
│  Dependencias: ✅ F-SAST-13/16 (npm audit: 0 vulnerabilities)    │
│  Suppressions: 0                                                 │
│                                                                   │
│  Total: 19 categorías limpias, 0 vulnerabilidades (0 critical,    │
│  0 high, 0 medium)                                                 │
│  Report: docs/daw/security/sast-FEAT-007.md                        │
│  Next: gates.tests + gates.sast completos → listo para cerrar CODE  │
└─────────────────────────────────────────────────────────────┘
```
