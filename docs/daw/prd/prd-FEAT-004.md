# PRD FEAT-004: Frontend — rediseño visual de la vista de historial de pagos

| Field | Value |
|-------|-------|
| Ticket | FEAT-004 |
| Tracker | none |
| Date | 2026-08-12 |
| PRD loops | 0 |

## Context and Problem

FEAT-003 construyó la vista de historial de pagos (`frontend/src/features/historial-pagos/`) con
componentes funcionales pero sin ningún trabajo de diseño visual intencional — usa la apariencia
por defecto del HTML sin estilos. El repo tiene desde antes una skill de diseño
(`.claude/skills/frontend-design/`) que nunca se aplicó porque el router de la fase CODE no la
tenía habilitada (corregido en un commit aparte, `.daw/orchestrator.md`). Este ticket aplica esa
skill sobre la vista ya construida.

## Goals

Que la vista de historial de pagos tenga una apariencia visual deliberada y coherente (paleta,
tipografía, espaciado), sin alterar ningún comportamiento funcional ya definido en FEAT-003.

## Functional Requirements

- FR-01: El sistema debe aplicar un sistema de diseño visual intencional (paleta de colores,
  tipografía, espaciado) a los 4 componentes de la vista de historial de pagos (`BuscadorSocio`,
  `TablaPagos`, `Paginacion`, `HistorialPagosView`), reemplazando la apariencia sin estilos del
  HTML por defecto.
- FR-02: El sistema debe preservar el comportamiento funcional exacto de los 4 estados (carga, no
  encontrado, vacío, éxito) definidos en FEAT-003 — mismos textos de mensajes, misma lógica de
  paginación, mismos datos mostrados.
- FR-03: El sistema debe mantener la cobertura de tests existente (24 tests de
  `historial-pagos/`) — pueden actualizarse selectores/queries si el markup cambia, pero ninguna
  aserción de comportamiento puede eliminarse ni debilitarse.
- FR-04: El sistema debe documentar el sistema de diseño aplicado (paleta, tipografía, espaciado)
  en la spec o en un archivo de referencia dentro de `frontend/`, para que futuras vistas del
  frontend puedan reutilizarlo.

## Non-Functional Requirements

- NFR-01: El código nuevo debe mantener TypeScript estricto, sin `any` (heredado de NFR-01 de
  FEAT-003) — 0 ocurrencias de `any` en el diff de este ticket.
- NFR-02: El tamaño del bundle de producción (`dist/assets/*.js`) no debe superar el 100% de
  crecimiento respecto al tamaño actual (145 KB, medido en el build de FEAT-003).

## Acceptance Criteria

*(EARS)*

- AC-01 (FR-01): WHEN se visualiza la vista de historial de pagos en cualquiera de sus 4 estados,
  THE sistema SHALL mostrar una apariencia visual con paleta de colores, tipografía y espaciado
  deliberados — no la apariencia default de HTML sin estilos.
- AC-02 (FR-02, FR-03): WHEN se ejecuta la suite de tests existente de `historial-pagos/` tras el
  rediseño, THE sistema SHALL pasar los 24 tests (se permiten ajustes de selector por cambios de
  markup; no se permiten cambios de aserciones de comportamiento).
- AC-03 (FR-02): WHEN el socio no existe (HTTP 404) o no tiene pagos (HTTP 200 con `data` vacío),
  THE sistema SHALL seguir mostrando los mismos 2 mensajes distintos ya definidos en FEAT-003, con
  el nuevo estilo aplicado.
- AC-04 (FR-04): WHEN se completa el rediseño, THE sistema SHALL dejar documentado el sistema de
  diseño aplicado (paleta, tipografía, espaciado) en la spec de este ticket o en un archivo de
  referencia dentro de `frontend/`.
- AC-05 (NFR-02): IF el bundle de producción crece más del 100% respecto al tamaño actual (145 KB
  de JS), THEN THE build SHALL considerarse una regresión de performance a resolver antes de
  cerrar el ticket.
- AC-06 (NFR-01, dependencias): IF se introduce una dependencia nueva de UI/CSS (ej. Tailwind,
  styled-components, una librería de componentes), THEN THE spec de PLAN SHALL justificarla
  explícitamente antes de implementar — no se agrega sin esa justificación (heredado de la regla
  general de `AGENTS.md` sobre dependencias nuevas).

## Out of Scope

- Cambios de UX o de flujo (reordenar pantallas, agregar/quitar elementos funcionales) — alcance
  puramente visual, confirmado explícitamente con el usuario en DEFINE.
- Modo oscuro.
- Diseño responsive/mobile formal — la vista queda pensada para desktop, como el resto del
  proyecto hasta ahora.
- Accesibilidad WCAG formal (AA/AAA) — se sigue buen criterio de diseño (contraste razonable, HTML
  semántico) sin un AC específico de nivel de conformidad.
- Cualquier otra vista de frontend además de historial-pagos — no existen otras vistas todavía.
- Cambios al backend o al contrato de la API.

## Risks and Mitigations

- Riesgo: un cambio de estilo grande podría introducir regresiones de comportamiento si se toca el
  markup sin cuidado (ej. cambiar la estructura del DOM rompe un `getByRole`/`getByText` de un
  test). Mitigación: FR-03/AC-02 exige que la suite de 24 tests siga pasando; los ajustes de
  selector se hacen conscientemente, no como efecto secundario no revisado.
- Riesgo: elegir una librería de CSS/UI pesada podría inflar el bundle de forma desproporcionada
  para una sola vista. Mitigación: AC-05 (tope de crecimiento del bundle) y AC-06 (toda
  dependencia nueva se justifica en el spec de PLAN antes de implementar).

## Dependencies

- FEAT-003: la vista de historial de pagos y su suite de 24 tests (contrato funcional que este
  ticket no puede romper).
- `AGENTS.md` → Stack (TypeScript, React + Vite) y Architecture conventions (estructura
  `frontend/src/features/<feature>/`).
- La skill `frontend-design` (`.claude/skills/frontend-design/`), habilitada en el router de la
  fase CODE de `.daw/orchestrator.md`.
