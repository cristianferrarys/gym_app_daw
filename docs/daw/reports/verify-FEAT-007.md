# Verify — FEAT-007: Frontend — CRUD de clientes

| Field | Value |
|-------|-------|
| Ticket | FEAT-007 |
| Date | 2026-08-13 |
| PRD | docs/daw/prd/prd-FEAT-007.md |
| Spec | docs/daw/specs/spec-FEAT-007.md |
| Threat model | docs/daw/security/threat-FEAT-007.md |
| SAST | docs/daw/security/sast-FEAT-007.md |
| Rounds | 1 |

## Veredicto

**PASSED** — 0 FAILs, 1 WARN no bloqueante (`gates.verify = true`).

## Trazabilidad PRD → Spec → Código → Tests

Las 8 FR (FR-01 a FR-08) y los 10 AC (AC-01 a AC-10) del PRD tienen implementación real y al menos
un test que ejercita el comportamiento observable (payload exacto enviado, presencia/ausencia real
en el DOM, transición de estado del hook) — no solo happy-path superficial. Detalle completo por
FR/AC en el reporte del subagente `daw-module-verifier`. Las 5 NFR (estructura de carpetas,
TypeScript estricto, mensajes de error genéricos, tokens de diseño, reuso del patrón de
`historial-pagos`) se confirmaron cumplidas en el código final, no solo declaradas.

Los 51 tests de la feature `clientes` + los 3 de `App.tsx` están presentes y en verde (101/101 en
toda la suite del frontend, sin regresiones en `historial-pagos` ni `shell`). `tsc -b --noEmit` sin
errores en todo `frontend/`. Ningún archivo de `backend/` fue tocado en todo el ticket
(`git diff master...HEAD --stat -- backend/` vacío).

## Desviaciones del spec, verificadas end-to-end

Dos decisiones tomadas explícitamente por el usuario durante CODE (bloque 3), ambas documentadas en
el commit `078933c` y confirmadas acá contra el código final, no solo contra el reporte de bloque:

1. **`FormularioAltaCliente` también se monta en `status:'empty'`** de `ClientesView` — el texto
   literal del spec solo lo asignaba a `status:'success'`, lo que dejaba sin forma de dar de alta el
   primer cliente en un listado vacío (el estado inicial real de un gimnasio nuevo). Cubierto por
   `ClientesView.test.tsx` (verifica el formulario presente y ausencia de tabla/paginación en ese
   estado).
2. **Total de clientes visible junto a la tabla** (`{total} clientes registrados`) — AC-04 lo exigía
   explícitamente y la primera pasada del Block 3 no lo renderizaba (solo se usaba `total`
   internamente para el `disabled` de "Siguiente"). Corregido con test dedicado que falla antes del
   fix y pasa después.

Ninguna de las dos es una desviación silenciosa: ambas surgieron de una revisión activa (impact
scan de PLAN no las anticipó porque no tenían precedente en `historial-pagos`), se resolvieron con
el usuario en el momento, y quedaron registradas en el mensaje de commit correspondiente.

## Mitigaciones del threat model (confirmadas en código final)

- **R2** — `encodeURIComponent(id)` en `actualizarCliente` y `cambiarEstadoCliente`
  (`clientes.ts:103,147`), probado con un id que contiene caracteres especiales.
- **R3** — 0 usos reales de `dangerouslySetInnerHTML` en toda la feature; solo comentarios que
  documentan la prohibición.
- **R4** — el `<select>` de estado en `FilaCliente.tsx:173` está siempre controlado por la prop
  `cliente.estado`, nunca por un estado local optimista — probado explícitamente: tras un error
  genérico, el `<select>` vuelve a reflejar el estado real, no el que el usuario intentó.
- **R1** (riesgo aceptado, heredado de FEAT-001/003/006): sin cambios — sigue vigente bajo las
  mismas 3 condiciones de revisión ya fijadas en tickets anteriores.

## WARN no bloqueante

`react-refresh/only-export-components` en `FormularioAltaCliente.tsx:25`, por exportar la función
pura `validarDatosCliente` junto al componente. Es la consecuencia directa de una decisión de reuso
pedida explícitamente por el propio spec (Block 3: "reutiliza la lógica de validación... en vez de
reimplementarla") — no una omisión, no requiere cambio de código.

## Resultado

```
┌─────────────────────────────────────────────────────────┐
│  /daw-verify-module FEAT-007 — PASSED                     │
├─────────────────────────────────────────────────────────┤
│  27 checks · 0 FAILs · 1 WARN no bloqueante                │
│  8/8 FR y 10/10 AC trazados hasta código y test             │
│  5/5 NFR cumplidas · 3/3 mitigaciones del threat model       │
│  101/101 tests · tsc limpio · 0 archivos de backend/ tocados  │
└─────────────────────────────────────────────────────────┘
```
