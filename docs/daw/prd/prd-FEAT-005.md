# PRD FEAT-005: Toggle de modo oscuro/claro con persistencia

| Field | Value |
|-------|-------|
| Ticket | FEAT-005 |
| Tracker | none |
| Date | 2026-08-12T21:56:28Z |
| PRD loops | 0 |

## Context and Problem

El frontend de GymApp (React + Vite) hoy renderiza siempre con la paleta clara definida en
`frontend/src/styles/tokens.css` (creada en FEAT-004). El PRD maestro (RF-29) exige que el usuario
pueda alternar entre modo oscuro y claro, con la preferencia persistida entre sesiones. Hoy no
existe ningún mecanismo de tema: no hay tokens de color oscuro, no hay control de alternancia y no
hay un layout global que envuelva las vistas — la única vista existente
(`HistorialPagosView`) se renderiza directamente en `App`, sin una barra superior compartida.

Este ticket también sienta la base de layout (una barra superior global) que las próximas features
del roadmap (gestión de clientes, planes, pagos, accesos, dashboard, ejercicios, rutinas)
necesitarán para tener navegación compartida.

## Goals

Permitir que cualquier usuario de la aplicación alternue entre modo claro y oscuro desde un control
visible en toda la app, que la elección persista entre visitas, y que — en ausencia de una elección
explícita — la app respete la preferencia de tema del sistema operativo del usuario.

## Functional Requirements

- FR-01: El sistema debe exponer un control de alternancia de tema (claro/oscuro) en una barra
  superior global, visible en todas las vistas de la aplicación.
- FR-02: Al cargar la aplicación sin preferencia de tema guardada en localStorage, el sistema debe
  aplicar el tema según `prefers-color-scheme` del sistema operativo/navegador del usuario.
- FR-03: Cuando el usuario alterna el tema mediante el control, el sistema debe persistir la
  preferencia elegida en localStorage bajo una clave dedicada.
- FR-04: En cargas subsiguientes, si existe una preferencia de tema guardada en localStorage, el
  sistema debe aplicarla, con prioridad sobre `prefers-color-scheme`.
- FR-05: La paleta de color del modo oscuro debe definirse exclusivamente como tokens de diseño en
  `frontend/src/styles/tokens.css` (mismo mecanismo que la paleta clara de FEAT-004), sin valores de
  color embebidos en los `*.module.css` de los componentes.
- FR-06: El control de alternancia debe reflejar visualmente cuál es el tema activo en todo momento
  (ej. ícono o etiqueta distinta para claro vs. oscuro).

## Non-Functional Requirements

- NFR-01: El tema correcto (guardado o derivado de `prefers-color-scheme`) debe aplicarse antes del
  primer pintado de la interfaz — sin parpadeo (FOUC) del tema incorrecto al cargar la página.
- NFR-02: La funcionalidad se implementa sin agregar dependencias npm nuevas: CSS custom properties,
  `localStorage` y `window.matchMedia` nativos son suficientes.
- NFR-03: La paleta de color del modo oscuro debe cumplir un contraste mínimo WCAG AA (4.5:1 para
  texto normal sobre su fondo), igual que la paleta clara ya validada en FEAT-004.

## Acceptance Criteria

- AC-01 (FR-02): WHEN un usuario visita la aplicación por primera vez sin preferencia de tema
  guardada y su sistema operativo indica modo oscuro, THE sistema SHALL renderizar la aplicación en
  modo oscuro.
- AC-02 (FR-02): WHEN un usuario visita la aplicación por primera vez sin preferencia de tema
  guardada y su sistema operativo indica modo claro, THE sistema SHALL renderizar la aplicación en
  modo claro.
- AC-03 (FR-01, FR-06): WHEN un usuario hace clic en el control de alternancia de tema, THE sistema
  SHALL cambiar el tema activo y actualizar visualmente todos los colores de la interfaz sin
  recargar la página.
- AC-04 (FR-03): WHEN un usuario cambia el tema mediante el control, THE sistema SHALL guardar la
  preferencia elegida en localStorage.
- AC-05 (FR-04): WHEN un usuario recarga la página y existe una preferencia de tema guardada en
  localStorage, THE sistema SHALL aplicar esa preferencia, independientemente de
  `prefers-color-scheme`.
- AC-06 (FR-02, FR-04): IF localStorage no está disponible (ej. navegación privada con storage
  bloqueado) o el valor guardado es inválido, THEN THE sistema SHALL usar `prefers-color-scheme`
  como fallback, sin mostrar un error visible al usuario.
- AC-07 (FR-06): WHEN el tema activo es oscuro, THE sistema SHALL renderizar el control de
  alternancia en un estado visualmente distinguible del estado que muestra cuando el tema activo es
  claro.
- AC-08 (FR-05): WHEN se audita el CSS de los componentes existentes tras esta feature, THE sistema
  SHALL no contener valores de color embebidos fuera de `frontend/src/styles/tokens.css` — todo
  color se consume vía `var(--token)`.

## Out of Scope

- Temas adicionales más allá de claro/oscuro (ej. alto contraste).
- Sincronización de la preferencia de tema entre dispositivos o usuarios — no hay autenticación en
  esta versión.
- Personalización de colores por el usuario.
- Soporte SSR — la app es una SPA servida por Vite, no hay renderizado en servidor que considerar.
- Rediseño visual de `HistorialPagosView` más allá de lo necesario para que sus componentes
  respondan a los tokens de tema — ese trabajo ya se hizo en FEAT-004.

## Risks and Mitigations

- Riesgo: parpadeo del tema incorrecto (FOUC) si el tema se aplica después del primer render de
  React. Mitigación: resolver el tema (localStorage → `prefers-color-scheme` → claro) de forma
  síncrona antes de montar la app, aplicando el atributo de tema sobre el elemento raíz del
  documento.
- Riesgo: la paleta oscura nueva no cumple el contraste AA que sí se validó para la paleta clara en
  FEAT-004. Mitigación: AC-driven — NFR-03 exige validar el contraste de la paleta oscura antes de
  cerrar el ticket.
- Riesgo: introducir la barra superior global sin pensar en las próximas features del roadmap
  (FEAT-006 en adelante) obliga a rehacer el layout más adelante. Mitigación: la barra superior se
  construye como un componente de layout reutilizable (`AppShell` o equivalente) que envuelve las
  vistas, no como markup ad-hoc dentro de `HistorialPagosView`.

## Dependencies

- `frontend/src/styles/tokens.css` (FEAT-004): los tokens de color existentes se extienden con la
  paleta oscura; no se crea un archivo de tokens paralelo.
- `frontend/src/main.tsx`: punto de entrada donde se debe resolver el tema antes del primer render.
- Ninguna dependencia de backend — esta feature es 100% frontend.
