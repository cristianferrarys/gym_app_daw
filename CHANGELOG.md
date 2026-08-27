# Changelog

Todos los cambios notables de este proyecto se documentan en este archivo.

El formato sigue [Keep a Changelog](https://keepachangelog.com/es-ES/1.1.0/).

## [Unreleased]

### Added

- FEAT-001: el socio consulta su propio historial de pagos vía
  `GET /api/v1/socios/{codigo_acceso}/pagos`, paginado y aislado por socio — nunca ve pagos de
  otro socio (RF-10). Incluye el esquema inicial de `clientes`/`pagos` en PostgreSQL, seed
  idempotente, y la infraestructura Docker Compose del backend.
- FEAT-003: primera vista de frontend del proyecto (`frontend/`, Vite + React + TypeScript
  estricto). El administrador ingresa el código de acceso de un socio y consulta su historial de
  pagos paginado (monto, fecha de pago, método, vencimiento y plan), con mensajes distintos para
  socio inexistente vs. socio sin pagos. Agrega un middleware CORS mínimo al backend
  (`CORS_ALLOWED_ORIGINS`, nunca `*`) para permitir la llamada desde el frontend.
- FEAT-007: vista de frontend para el CRUD de clientes (RF-05 a RF-08), consumiendo la API que
  expuso FEAT-006. El administrador da de alta un cliente, lo lista paginado (con el total
  visible), edita sus datos y cambia su estado (activo/inactivo/moroso), todo desde la misma
  pantalla del listado. `App.tsx` gana tabs simples (sin `react-router`) para alternar entre el
  historial de pagos y la gestión de clientes. Sin dependencias nuevas.
- FEAT-008: CRUD de planes de membresía en el backend (RF-11 a RF-14). Agrega
  `POST/GET/PUT/DELETE /api/v1/planes` para que el administrador cree, liste (sin paginación,
  volumen bajo esperado), edite y elimine planes (nombre, precio, duración en días). Nueva tabla
  `planes` con clave primaria entera (no UUID — RNF-02 del PRD maestro solo aplica a
  `clientes`/`pagos`), sin FK todavía desde `pagos.plan_id` (se agrega en el futuro ticket de pagos
  admin). Sin dependencias nuevas.
- FEAT-009: vista de frontend para el CRUD de planes de membresía (RF-11 a RF-14), consumiendo la
  API que expuso FEAT-008. El administrador da de alta un plan, lo lista sin paginación (el
  backend ya devuelve el listado completo), lo edita inline desde la tabla y lo elimina con
  confirmación previa (`window.confirm`, sin dependencias nuevas). `App.tsx` gana un tercer tab
  "Planes" junto a pagos y clientes. Replica el patrón de `clientes/` (result types sin
  excepciones, hook de estado, componentes por responsabilidad).
- FEAT-010: pagos administrados en el backend (RF-15, RF-16, RF-17). Agrega
  `POST/GET /api/v1/pagos` + `DELETE /api/v1/pagos/{id}` para que el administrador registre un
  pago para cualquier socio (asociado a un plan existente), liste todos los pagos con filtro
  opcional por `cliente_id`, y elimine un pago. `pagos.plan_id` gana la FK a `planes` que quedó
  pendiente desde FEAT-008 (cierra el riesgo R-05 de ese threat model): eliminar un plan con pagos
  asociados responde 409 en vez de romper la integridad referencial. Sin dependencias nuevas.
- FEAT-011: vista de frontend para pagos administrados (RF-15, RF-16, RF-17), consumiendo la API
  que expuso FEAT-010. El administrador registra un pago eligiendo cliente y plan desde selects
  (sin preselección automática, por decisión explícita, para evitar registrar un pago contra el
  cliente equivocado), lista los pagos paginados con filtro opcional por cliente, y elimina un
  pago con confirmación previa. `App.tsx` gana un cuarto tab "Pagos" junto a historial, clientes y
  planes. Sin dependencias nuevas.

### Changed

- FEAT-002: reestructura el repo en `backend/` (Go) + `frontend/` (React, todavía no creado).
  Todo el código Go, `go.mod`/`go.sum` y `db/` se movieron a `backend/` sin tocar lógica ni
  tests; `docker-compose.yml` ajusta su build context a `./backend`. Se agrega
  `backend/.dockerignore` como defensa en profundidad contra la fuga de `.env` a la imagen
  Docker.
- FEAT-004: rediseño visual de la vista de historial de pagos con CSS Modules (sin dependencias
  nuevas). Agrega `frontend/src/styles/tokens.css` como sistema de diseño compartido (paleta,
  tipografía, espaciado) reutilizable por futuras vistas. Sin cambios de comportamiento — la
  suite de 24 tests de FEAT-003 sigue pasando sin modificaciones.
- FEAT-005: toggle de modo oscuro/claro global (RF-29), con persistencia en `localStorage` y sin
  parpadeo del tema incorrecto al cargar (script inline en `index.html`, resuelto antes del primer
  render). Agrega la paleta oscura a `tokens.css` (contraste WCAG AA verificado) y `AppShell`, la
  primera barra superior compartida por toda la app. Sin dependencias nuevas.
- FEAT-006: CRUD de clientes en el backend (RF-05, RF-06, RF-07, RF-08). Agrega
  `POST/GET/PUT /api/v1/clientes` + `PATCH /api/v1/clientes/{id}/estado` para administración (alta
  con `codigo_acceso` único generado con `crypto/rand` y reintento ante colisión, listado paginado,
  edición de datos, cambio de estado activo/inactivo/moroso) y `GET /api/v1/socios/{codigo_acceso}`
  para que el socio consulte su propio perfil sin exponer el `id` interno. Sin dependencias nuevas.
