# Spec FEAT-004: Frontend — rediseño visual de la vista de historial de pagos

| Field | Value |
|-------|-------|
| Ticket | FEAT-004 |
| PRD | docs/daw/prd/prd-FEAT-004.md |
| Tier | FEATURE |
| Date | 2026-08-12 |
| Spec loops | 0 |

## Summary

Bloque único: aplica CSS Modules (soporte nativo de Vite, cero dependencias nuevas) sobre los 4
componentes ya construidos en FEAT-003, guiados por la skill `frontend-design` (habilitada en el
router de CODE). Un archivo de tokens compartido (`frontend/src/styles/tokens.css`) documenta el
sistema de diseño (paleta, tipografía, espaciado) para que futuras vistas lo reutilicen. Sin
cambios de comportamiento, de props, ni de lógica — la suite de 24 tests de FEAT-003 debe seguir
pasando.

## Coverage: PRD → blocks

| Requirement | Covered by |
|---|---|
| FR-01 | Block 1 |
| FR-02 | Block 1 |
| FR-03 | Block 1 |
| FR-04 | Block 1 |
| NFR-01 | Strategy: Block 1 — `tsconfig.app.json` ya tiene `strict: true` (heredado de FEAT-003); `*.module.css` se tipa vía `/// <reference types="vite/client" />` (ya presente en `vite-env.d.ts`), sin declaraciones manuales ni `any` — verificado con `tsc -b --noEmit` |
| NFR-02 | Strategy: Block 1 — CSS Modules compila a CSS estático + referencias de clase, sin lógica de runtime nueva; se mide el bundle de `dist/assets/*.js` antes/después y se exige que no supere 2x el tamaño base (145 KB) |

## Dependencies between blocks

Ninguna — bloque único, cambio cohesivo de una sola pasada.

## Block 1 — Rediseño visual de historial-pagos

**Files**

Nuevos:
- `frontend/src/styles/tokens.css` — variables CSS (`:root`): paleta de colores (primario, neutros,
  semánticos para los 4 estados de la vista — carga/error/vacío/éxito), escala tipográfica
  (font-family del stack de fuentes del sistema, tamaños, pesos), escala de espaciado (grid de 4u/8u),
  radios de borde. Es la documentación viva del sistema de diseño (AC-04) — comentarios en el propio
  CSS explican el criterio de cada escala.
- `frontend/src/features/historial-pagos/components/BuscadorSocio.module.css`
- `frontend/src/features/historial-pagos/components/TablaPagos.module.css`
- `frontend/src/features/historial-pagos/components/Paginacion.module.css`
- `frontend/src/features/historial-pagos/components/HistorialPagosView.module.css`

Modificados:
- `frontend/src/main.tsx` — agrega `import './styles/tokens.css'` como primera línea, antes del
  import de `App`.
- `frontend/src/features/historial-pagos/components/BuscadorSocio.tsx` — importa su `.module.css` y
  aplica `className` a sus elementos; sin cambios de props, de lógica ni del `onBuscar` que recibe.
- `frontend/src/features/historial-pagos/components/TablaPagos.tsx` — ídem; sin cambios en las 5
  columnas ni en el formato de los datos que renderiza.
- `frontend/src/features/historial-pagos/components/Paginacion.tsx` — ídem; sin cambios en el
  cálculo de `disabledAnterior`/`disabledSiguiente`.
- `frontend/src/features/historial-pagos/components/HistorialPagosView.tsx` — ídem; sin cambios en
  la orquestación vía `useHistorialPagos` ni en los textos exactos de los mensajes de `not_found`/
  `empty`.
- Los `*.test.tsx` de esos 4 componentes — **solo si** el cambio de markup rompe algún selector
  existente. Los 4 usan queries semánticas (`getByRole`, `getByLabelText`, `getByText`), robustas a
  wrappers y `className` — no se anticipan cambios, pero si alguno rompe, el ajuste va exclusivamente
  al selector, nunca a la aserción de comportamiento que valida.

**Logic**

1. Como primer paso del bloque, invocar `Skill(skill="frontend-design")` para obtener guía de
   dirección visual (paleta, tipografía, espaciado) — ahora autorizada en el router de CODE. Las
   decisiones estéticas concretas (qué colores, qué escala tipográfica) las define esa skill, no
   este documento — el spec fija la arquitectura (dónde viven los tokens, cómo se consumen), no los
   valores.
2. Volcar esa dirección visual a `tokens.css` como variables CSS bajo `:root`, con comentarios que
   documenten el criterio (ej. por qué esa paleta, qué representa cada color semántico).
3. Importar `tokens.css` una sola vez, globalmente, en `main.tsx`.
4. Crear un `.module.css` por componente, consumiendo `var(--token-name)` de `tokens.css` — nunca
   valores hardcodeados que dupliquen lo que ya define `tokens.css`.
5. Aplicar las clases (`import styles from './X.module.css'`, `className={styles.xxx}`) en cada
   `.tsx`, sin tocar props, estado, ni lógica.
6. **Restricción de seguridad (mitigación R1 del threat model):** ningún componente puede usar
   `dangerouslySetInnerHTML`. Si se agrega cualquier ícono decorativo, debe ser SVG inline o llevar
   `role="img"` — nunca una etiqueta `<img>` real, tanto por la mitigación R4 heredada de
   `threat-FEAT-003.md` como porque `TablaPagos.test.tsx:54` falla explícitamente si aparece un
   `<img>` en el árbol renderizado.
7. **Restricción de dependencias (mitigación R2 del threat model):** cero dependencias nuevas — no
   se agrega Tailwind, styled-components, ninguna librería de componentes, ni fuentes externas. Si
   durante la implementación se concluye que hace falta una, hay que volver a este documento y
   justificarlo explícitamente antes de instalarla (AC-06 del PRD).

**API contract**

N/A — no se crea ni modifica ningún endpoint ni llamada a la API.

**Data model**

N/A — sin cambios de esquema ni de los tipos `Pago`/`HistorialPagosResult`.

**Input validation**

N/A — sin inputs nuevos; el input existente (código de acceso) no cambia su manejo.

**Error handling**

- El único "error" posible de este bloque es de tipo build-time: que TypeScript no reconozca un
  import de `*.module.css`. Ya está cubierto — `frontend/src/vite-env.d.ts` tiene
  `/// <reference types="vite/client" />`, que declara `CSSModuleClasses` sin necesidad de una
  declaración manual. Si `tsc -b` fallara en este punto, sería una regresión de esa referencia, no
  un caso nuevo a manejar en código.
- No hay errores de runtime nuevos — CSS Modules se resuelve enteramente en build time.

**Required tests**

- [ ] La suite completa de `historial-pagos/` (24 tests heredados de FEAT-003) pasa sin cambios de
      aserciones — valida AC-02 y AC-03.
- [ ] Un test liviano por componente (`BuscadorSocio`, `TablaPagos`, `Paginacion`,
      `HistorialPagosView`) que confirme que el elemento raíz tiene una clase de CSS Module aplicada
      (`className` no vacío) — valida AC-01 de forma mecánica, complementando la revisión visual
      manual.
- [ ] `npm run build` sin errores; medir `dist/assets/*.js` y confirmar que no supera 290 KB (2x el
      base de 145 KB de FEAT-003) — valida AC-05.
- [ ] `tsc -b --noEmit` limpio, `npm run lint` limpio (0 `any`, 0 errores) — valida NFR-01.
- [ ] Confirmar que `tokens.css` documenta, con comentarios, la paleta/tipografía/espaciado elegidos
      — valida AC-04.
- [ ] Grep de `dangerouslySetInnerHTML` sobre los 4 componentes → 0 resultados — valida la
      mitigación R1 del threat model.
- [ ] `TablaPagos.test.tsx` (ya existente, sin modificar) sigue confirmando ausencia de `<img>` —
      valida la restricción de la sección "Logic" punto 6.
- [ ] `git diff` sobre `frontend/package.json`/`package-lock.json` al cierre del bloque → sin
      cambios (mismas `dependencies`/`devDependencies` que al empezar) — valida AC-06; si aparece
      una dependencia nueva sin la justificación explícita que pide ese AC, el bloque se considera
      incompleto.

**Completion criterion**

Los 24 tests heredados + los 4 tests livianos nuevos pasan; `npm run build`/`lint`/`tsc -b` limpios;
el bundle no supera 290 KB; `tokens.css` documenta el sistema de diseño; verificación visual manual
(el usuario abre `npm run dev` y confirma que la vista ya no tiene la apariencia default de HTML).

## Final verification

- `npm run test`, `npm run build`, `npm run lint`, `npx tsc -b --noEmit` limpios dentro de
  `frontend/`.
- Los 4 estados de `HistorialPagosView` (carga, no encontrado, vacío, éxito) siguen mostrando
  exactamente los mismos textos que en FEAT-003.
- Bundle de producción dentro del tope de NFR-02.
- Sin `dangerouslySetInnerHTML` ni `<img>` real sobre datos no controlados en ningún componente de
  `historial-pagos/`.
- Sin dependencias nuevas en `frontend/package.json`.

## Rollback considerations

Trivial: `git revert` del commit del bloque restaura los 4 componentes y `main.tsx` a su estado sin
estilos de FEAT-003, y elimina los archivos CSS nuevos. Es un cambio enteramente aditivo (CSS +
`className`), sin migración de datos, sin cambio de contrato de API, sin estado persistente
involucrado.
