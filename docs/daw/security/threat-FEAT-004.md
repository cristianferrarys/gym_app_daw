# Threat Model FEAT-004: Frontend — rediseño visual de la vista de historial de pagos

| Field | Value |
|-------|-------|
| Ticket | FEAT-004 |
| Date | 2026-08-12 |
| Scope | Bloque único del plan: `tokens.css` + 4 `.module.css` + ajustes de `className` en los 4 componentes de `historial-pagos/` |

## Componentes y superficies de ataque

| Componente | Superficie |
|---|---|
| `frontend/src/styles/tokens.css` (nuevo) | Ninguna — variables CSS estáticas, definidas en build time, sin datos de usuario ni de la API involucrados |
| `frontend/src/features/historial-pagos/components/*.module.css` (nuevos) | Ninguna — CSS estático, compilado por Vite, sin interpolación de datos dinámicos en ningún selector ni valor |
| `frontend/src/features/historial-pagos/components/*.tsx` (modificados) | Renderizado de `className` — superficie ya existente (heredada de FEAT-003, no ampliada por este ticket) |

Este ticket **no agrega ningún flujo de datos nuevo**: no toca `api/pagos.ts`, no toca
`hooks/useHistorialPagos.ts`, no agrega inputs, no cambia qué datos llegan del backend ni cómo se
piden. Es exclusivamente una capa de presentación (CSS + `className`) sobre componentes cuya lógica
ya fue analizada en `threat-FEAT-003.md`.

## Límites de confianza (trust boundaries)

Sin cambios respecto a `threat-FEAT-003.md` — TB1 (cliente→API), TB2 (navegador→API vía CORS), TB3
(API→Postgres) y TB4 (usuario→formulario) siguen exactamente igual. Este ticket no cruza ningún
límite de confianza nuevo: CSS Modules se resuelve enteramente en build time, no en runtime, y no
hay ninguna superficie de red ni de input nueva.

## Análisis STRIDE

Dado que el cambio es exclusivamente visual (CSS estático + `className`), la mayoría de las
categorías STRIDE no aplican por diseño. Se documentan igual, explícitamente, para que "no aplica"
sea una conclusión razonada y no una omisión.

| STRIDE | Evaluación |
|---|---|
| Spoofing | No aplica — sin cambios de identidad/autenticación, heredado sin modificar de FEAT-003. |
| Tampering | No aplica al CSS en sí (estático, sin datos dinámicos interpolados). **Riesgo real, heredado:** si al aplicar estilos se reintroduce contenido no escapado (ver "Riesgos" abajo). |
| Repudiation | No aplica — sin cambios de logging, ni nuevo ni removido. |
| Information Disclosure | No aplica — no se expone ningún dato nuevo; los mismos campos financieros de FEAT-003, con el mismo nivel de exposición ya aceptado (riesgo heredado, no ampliado por este ticket). |
| Denial of Service | No aplica — CSS estático no consume recursos de red ni cómputo variables; el único riesgo de performance (crecimiento del bundle) está cubierto por NFR-02/AC-05 del PRD, no es un vector de ataque. |
| Elevation of Privilege | No aplica — sin niveles de privilegio en el proyecto. |

## Riesgos

| # | Riesgo | STRIDE | Likelihood | Impact | Mitigación |
|---|---|---|---|---|---|
| R1 | Al aplicar estilos (wrappers nuevos, íconos decorativos) se reintroduce accidentalmente `dangerouslySetInnerHTML` o un `<img>`/HTML no controlado, revirtiendo la mitigación R4 de `threat-FEAT-003.md` | Tampering, Information Disclosure | Baja (el rediseño es CSS/className, no toca cómo se renderizan datos) | Media (si ocurriera, reabre la superficie XSS ya cerrada en FEAT-003) | 🟢 Prohibición explícita en la spec: **ningún** componente de `historial-pagos/` (`BuscadorSocio`, `TablaPagos`, `Paginacion`, `HistorialPagosView`) puede usar `dangerouslySetInnerHTML`; cualquier ícono se implementa como SVG inline o con `role="img"`, nunca `<img>` real sobre datos de la API. `TablaPagos.test.tsx:54` ya ejerce esto mecánicamente (falla si aparece un `<img>`); se extiende la misma disciplina a los otros 3 componentes aunque no tengan un test idéntico. |
| R2 | Cadena de suministro: aunque el plan declara "cero dependencias nuevas", alguien podría agregar una librería de UI/CSS durante la implementación sin pasar por este análisis | Tampering | Baja | Media | 🟢 AC-06 del PRD exige que cualquier dependencia nueva se justifique explícitamente en la spec de PLAN antes de implementar — este documento ya deja constancia de que la decisión tomada es "cero dependencias nuevas" (CSS Modules nativo de Vite), así que cualquier desviación es visible en la revisión de CODE (arch-auditor). |

## Clasificación de datos sensibles (F-TM-05)

Sin cambios respecto a `threat-FEAT-003.md` — este ticket no introduce, expone, ni transforma
ningún dato nuevo. Los mismos campos financieros (`monto`, `fecha_pago`, `metodo_pago`,
`fecha_vencimiento`) siguen clasificados como Financiero, con la misma exposición ya aceptada.

## Riesgos aceptados (F-TM-04)

Ninguno nuevo. Los 2 riesgos aceptados de `threat-FEAT-003.md` (sin autenticación, sin cifrado en
tránsito en dev) siguen vigentes sin cambios — este ticket no toca ninguna de las dos superficies
que los originan.

## Mitigaciones a incorporar al spec

1. Prohibición explícita de `dangerouslySetInnerHTML` en los 4 componentes de `historial-pagos/`
   (no solo `TablaPagos`), y de `<img>` real sobre datos no controlados — íconos como SVG inline o
   `role="img"`.
2. Cero dependencias nuevas — CSS Modules nativo de Vite; cualquier desviación de esto durante
   CODE debe justificarse explícitamente (AC-06 del PRD) y revisarse contra este documento.

## Resumen

Risks: C:0 H:0 M:0 L:2 (R1, R2 — ambos con mitigación de diseño ya incorporada, ninguno requiere
riesgo aceptado). Superficie de ataque mínima por naturaleza del cambio (CSS estático + `className`
sobre componentes ya analizados en FEAT-003, sin flujo de datos nuevo).

Report: `docs/daw/security/threat-FEAT-004.md`
