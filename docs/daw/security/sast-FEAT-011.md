# SAST FEAT-011: Frontend de pagos administrados

| Field | Value |
|-------|-------|
| Ticket | FEAT-011 |
| Date | 2026-08-26 |
| Scope | `frontend/src/features/pagos/**` (nuevo), `frontend/src/App.tsx` (modificado), `frontend/src/features/clientes/api/clientes.ts` (modificado) — 4 bloques |

## Resultado

```
┌─────────────────────────────────────────────────────────────┐
│  /daw-security-sast — PASSED                                 │
├─────────────────────────────────────────────────────────────┤
│                                                              │
│  Secrets:                                                    │
│    ✅ F-SAST-01: sin API keys/passwords/tokens/connection     │
│       strings hardcodeados (grep de patrones sobre             │
│       features/pagos/**, App.tsx, clientes/api/clientes.ts    │
│       — sin resultados)                                        │
│                                                              │
│  Injection:                                                  │
│    ✅ F-SAST-02: N/A — frontend puro sin acceso a base de      │
│       datos                                                    │
│    ✅ F-SAST-03: sin ejecución de comandos                     │
│    ✅ F-SAST-05: N/A — sin paths de filesystem                 │
│                                                              │
│  XSS y funciones inseguras:                                  │
│    ✅ F-SAST-04/17: sin eval()/new Function()/deserialización  │
│       insegura                                                 │
│    ✅ F-SAST-06: sin dangerouslySetInnerHTML en ningún          │
│       componente nuevo — confirmado con tests explícitos en    │
│       FilaPago.test.tsx, TablaPagos.test.tsx y                 │
│       FormularioPago.test.tsx (mitigación R3 del threat model  │
│       heredado, `threat-FEAT-011.md`, mitigación #2)            │
│                                                              │
│  Resto de categorías obligatorias:                            │
│    ✅ F-SAST-07 (SSRF): no aplica — sin llamadas salientes a    │
│       URLs derivadas de input de usuario                        │
│    ✅ F-SAST-09 (debug en producción): sin flags de debug        │
│    ✅ F-SAST-10 (logging de datos sensibles): sin                │
│       `console.log`/`debug`/`info` en ningún archivo de          │
│       producción del scope                                        │
│    ✅ F-SAST-11/12 (upload sin restricción / CSRF): no aplica     │
│    ✅ F-SAST-14 (validación de input incompleta):                 │
│       `validarDatosPago` (FormularioPago.tsx) valida monto>0,     │
│       cliente_id/plan_id no vacíos (selección obligatoria, sin    │
│       preselección por decisión explícita del usuario),           │
│       fecha_pago/fecha_vencimiento no vacías — primera línea       │
│       de defensa antes de que el backend (ya auditado en           │
│       `sast-FEAT-010.md`) revalide server-side                     │
│    ✅ F-SAST-15 (manejo de errores inseguro): `network_error`/     │
│       `unknown_error` en pagos.ts/usePagos.ts/FormularioPago.tsx   │
│       muestran siempre un mensaje genérico, nunca el detalle       │
│       interno de la respuesta o de la excepción capturada          │
│                                                              │
│  Dependencies:                                                │
│    ✅ F-SAST-13/16: sin cambios en `frontend/package.json`         │
│       (NFR-05 del PRD) — sin dependencias nuevas que auditar        │
│                                                              │
│  Mitigación NFR-04 (encodeURIComponent):                       │
│    ✅ `pagoUrl()` (pagos.ts) y el filtro `cliente_id` de          │
│       `listarPagos` usan `encodeURIComponent`, mismo patrón que    │
│       `actualizarCliente`/`planUrl` ya auditados                   │
│                                                              │
│  Suppressions: 0                                               │
│                                                              │
│  ────────────────────────────────────────────────────────────│
│  Total: 4 bloques limpios (api/hook, formulario, tabla/vista,  │
│  integración App.tsx), 0 vulnerabilidades (0 críticas, 0        │
│  altas, 0 medias)                                                │
│  Report: docs/daw/security/sast-FEAT-011.md                     │
│  Next: gates.sast = true → cerrar CODE, avanzar a VERIFY         │
└─────────────────────────────────────────────────────────────┘
```

## Nota sobre el fix de integración (Block 3)

Durante la revisión de Block 3, `daw-module-verifier` encontró un bug funcional (no de seguridad) en
`usePagos.eliminar`: la rama `not_found` filtraba el pago del array de estado en el mismo batch de
React que el mensaje "ya no existe" de `FilaPago`, impidiendo que ese mensaje llegara a pintarse
(violaba AC-09 del PRD, no una categoría de este catálogo SAST). Se corrigió dejando que solo el
refetch (`onRefrescar`) actualice la lista. No introduce ni cierra ninguna categoría SAST — se
documenta acá solo por trazabilidad del ticket.

## Riesgo aceptado heredado (ver threat model)

Este ticket no introduce autenticación ni cambia el riesgo aceptado R1 de
`threat-FEAT-011.md` (sin auth, extendido de FEAT-001/006/007/008/009/010 a la primera UI navegable
de datos financieros reales) — ninguna categoría de este catálogo SAST cubre la ausencia de
autenticación por diseño; ese riesgo se gestiona exclusivamente vía el proceso de aceptación
formal (F-TM-04), ya documentado en el threat model.
