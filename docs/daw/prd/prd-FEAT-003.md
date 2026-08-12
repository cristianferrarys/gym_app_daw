# PRD FEAT-003: Frontend — vista de historial de pagos del socio

| Field | Value |
|-------|-------|
| Ticket | FEAT-003 |
| Tracker | none |
| Date | 2026-08-12 |
| PRD loops | 0 |

## Context and Problem

FEAT-001 implementó `GET /api/v1/socios/{codigo_acceso}/pagos` en el backend, pero no existe
todavía ningún frontend en el repo (`frontend/` no existe) que lo consuma. Este ticket agrega la
primera pieza de frontend del proyecto: una vista donde el administrador consulta el historial de
pagos de un socio.

Como la autenticación (login/registro/RBAC) está explícitamente fuera de alcance del proyecto (ver
`docs/daw/prd/PRD.md`, "Riesgos y Dependencias"), y el endpoint de listado/búsqueda de clientes
(RF-06) todavía no está implementado, el admin identifica al socio ingresando directamente su
`codigo_acceso` (el mismo identificador de 6 caracteres usado para check-in, RF-05) — no hay, por
ahora, un selector de clientes.

Se detectó además que el backend no tiene CORS configurado (`backend/internal/router/router.go` no
registra ningún middleware CORS): sin eso, el navegador bloquea las llamadas del frontend a la API
por origen cruzado. Este ticket agrega un middleware CORS mínimo al backend (alcance acotado, no un
endpoint nuevo) para que la feature sea usable de punta a punta.

## Goals

Que el administrador pueda ingresar el código de acceso de un socio y ver su historial de pagos
paginado (monto, fecha de pago, método de pago, fecha de vencimiento, plan), reutilizando
`GET /api/v1/socios/{codigo_acceso}/pagos` sin cambios de contrato. De paso, se bootstrapea el
proyecto `frontend/` (Vite + React + TypeScript) sobre el cual construir el resto de las vistas.

## Functional Requirements

- FR-01: El sistema debe proveer un proyecto `frontend/` inicializado con Vite + React +
  TypeScript, siguiendo la estructura `frontend/src/features/<feature>/` (`components`, `hooks`,
  `api`) definida en `AGENTS.md`.
- FR-02: El sistema debe mostrar un formulario donde el administrador ingresa el código de acceso
  de un socio (6 caracteres) y dispara la búsqueda de su historial de pagos.
- FR-03: Al buscar, el sistema debe llamar a `GET /api/v1/socios/{codigo_acceso}/pagos` y mostrar
  los resultados en una tabla con las columnas: monto, fecha de pago, método de pago, fecha de
  vencimiento y plan (mostrando `plan_id` tal cual lo devuelve la API, sin resolver a nombre — no
  existe todavía un endpoint de planes).
- FR-04: El sistema debe paginar la tabla con controles "Anterior"/"Siguiente", usando el parámetro
  `page` de la API (tamaño de página fijo en el default de la API, sin selector de tamaño).
- FR-05: El sistema debe distinguir visualmente dos casos: (a) el código de acceso no corresponde a
  ningún socio (HTTP 404), y (b) el socio existe pero no tiene pagos registrados (HTTP 200 con
  `data` vacío) — cada uno con su propio mensaje.
- FR-06: El sistema debe mostrar un estado de carga mientras la solicitud a la API está en curso.
- FR-07: El backend debe habilitar CORS para el origen del frontend en desarrollo
  (`http://localhost:3000`), sin usar `AllowOrigins: "*"` (heredado de RNF-04 del PRD madre).

## Non-Functional Requirements

- NFR-01: El código del frontend debe estar en TypeScript estricto, sin `any` (heredado de las
  convenciones de `AGENTS.md`); si es inevitable, debe llevar un comentario que explique por qué.
- NFR-02: El frontend nunca debe hablar directo con PostgreSQL — solo consume la API REST bajo
  `/api/v1` (heredado de "Layer separation" de `AGENTS.md`).
- NFR-03: El botón "Siguiente" debe deshabilitarse cuando no hay más páginas, y "Anterior" cuando
  se está en la primera página, calculado a partir de `total` y `page`/`size` (evita llamadas
  innecesarias a la API).

## Acceptance Criteria

- AC-01 (FR-01): WHEN se ejecuta el comando estándar de desarrollo del frontend (`npm run dev`
  dentro de `frontend/`), THE sistema SHALL levantar un servidor de desarrollo accesible en
  `http://localhost:3000`.
- AC-02 (FR-02, FR-03): WHEN el administrador ingresa un código de acceso válido con pagos
  registrados y confirma la búsqueda, THE sistema SHALL mostrar una tabla con los pagos de ese
  socio (monto, fecha de pago, método de pago, fecha de vencimiento, plan), ordenados como los
  devuelve la API (descendente por fecha de pago).
- AC-03 (FR-05): IF el código de acceso ingresado no corresponde a ningún socio (HTTP 404), THEN
  THE sistema SHALL mostrar el mensaje "No se encontró ningún socio con ese código de acceso", sin
  mostrar la tabla.
- AC-04 (FR-05): IF el socio existe pero no tiene pagos registrados (HTTP 200 con `data` vacío),
  THEN THE sistema SHALL mostrar el mensaje "Este socio todavía no tiene pagos registrados",
  distinto del mensaje de AC-03, sin mostrar la tabla.
- AC-05 (FR-04, NFR-03): WHEN el socio tiene más pagos que el tamaño de página, THE sistema SHALL
  habilitar el botón "Siguiente"; WHEN se llega a la última página (`page * size >= total`), THE
  sistema SHALL deshabilitar "Siguiente"; WHEN se está en `page=1`, THE sistema SHALL deshabilitar
  "Anterior".
- AC-06 (FR-06): WHILE la solicitud a la API está en curso, THE sistema SHALL mostrar un indicador
  de carga y deshabilitar el formulario de búsqueda.
- AC-07 (FR-07): WHEN el frontend en `http://localhost:3000` llama a la API en desarrollo, THE
  sistema SHALL responder sin bloqueo CORS, y WHEN el origen de la solicitud no es uno de los
  permitidos explícitamente, THEN THE sistema SHALL rechazar la solicitud por CORS (nunca
  `AllowOrigins: "*"`).

## Out of Scope

- Selector/búsqueda de clientes por nombre — depende de RF-06 (listado de clientes), no
  implementado. El admin ingresa el código de acceso a mano.
- Resolver `plan_id` a nombre del plan — depende de RF-11/RF-12 (planes), no implementado.
- Autenticación del administrador para acceder a esta vista — el proyecto no tiene auth en esta
  versión (ver PRD madre).
- Selector de tamaño de página (`size`) o salto a página arbitraria — solo Anterior/Siguiente.
- Cualquier otra vista de frontend (dashboard financiero, CRUD de clientes/planes/pagos, rutinas,
  ejercicios) — este ticket es exclusivamente la vista de historial de pagos.
- Configuración de CORS para producción más allá de lo que ya prohíbe `AGENTS.md`
  (`AllowOrigins: "*"`) — el dominio real de producción se define cuando exista un despliegue.

## Risks and Mitigations

- Riesgo: sin autenticación, cualquiera que conozca la URL del frontend y un código de acceso
  válido puede ver el historial de pagos de un socio. Mitigación: riesgo heredado del PRD madre y
  de FEAT-001 — no se resuelve en este ticket, se resuelve cuando se implemente auth.
- Riesgo: agregar CORS al backend en un ticket "de frontend" puede leerse como scope creep.
  Mitigación: es un cambio acotado (middleware, sin endpoints nuevos ni cambio de contrato) y sin
  él la feature no es utilizable end-to-end — se documenta explícitamente aquí y se revisa en el
  scope check de DEFINE.

## Dependencies

- FEAT-001: `GET /api/v1/socios/{codigo_acceso}/pagos` (contrato sin cambios).
- FEAT-002: el backend vive en `backend/`, con build context propio en `docker-compose.yml`.
- `AGENTS.md` → Stack (TypeScript, React + Vite, Vitest + React Testing Library) y "Folder
  structure" (`frontend/src/features/<feature>/`).
- PRD madre (`docs/daw/prd/PRD.md`): RNF-04 (CORS, referenciado por FR-07) y la sección "Riesgos y
  Dependencias" (auth fuera de alcance, referenciada en Context y en los riesgos de este PRD).
