# PRD FEAT-006: Backend — CRUD de clientes

| Field | Value |
|-------|-------|
| Ticket | FEAT-006 |
| Tracker | none |
| Date | 2026-08-12T23:34:25Z |
| PRD loops | 0 |

## Context and Problem

La tabla `clientes` existe desde FEAT-001, y el único acceso que el backend expone hoy sobre ella es
de solo lectura (`ClienteRepository.FindByCodigoAcceso`, usado internamente por el flujo de pagos).
No existe ningún endpoint que permita al administrador gestionar clientes: crearlos, listarlos,
editarlos o cambiar su estado (RF-05 a RF-08 del PRD maestro). Tampoco existe el endpoint
self-service que permite a un socio consultar sus propios datos (RF-09) — el único self-service hoy
es el historial de pagos (RF-10, FEAT-001).

Este ticket es el segundo del roadmap post-FEAT-005: establece el CRUD de clientes como la entidad
base de la que dependen los próximos tickets (planes, pagos admin, accesos, rutinas — todos
referencian `cliente_id`).

## Goals

Que el administrador pueda gestionar el ciclo de vida completo de un cliente (alta, listado,
edición, cambio de estado) vía la API REST, y que el socio pueda consultar sus propios datos sin
exponer los de otros socios — extendiendo `ClienteRepository` en vez de reemplazarlo, preservando el
único método que ya usa el flujo de pagos.

## Functional Requirements

- FR-01: El sistema debe permitir al administrador crear un cliente con nombre, email y teléfono. Al
  crearlo, el sistema debe asignar automáticamente un `codigo_acceso` único de 6 caracteres y estado
  `"activo"`.
- FR-02: El sistema debe permitir al administrador listar todos los clientes con paginación
  (parámetros `page` y `size`, tamaño por defecto 20).
- FR-03: El sistema debe permitir al administrador actualizar los datos de un cliente existente
  (nombre, email, teléfono).
- FR-04: El sistema debe permitir al administrador cambiar el estado de un cliente entre `activo`,
  `inactivo` y `moroso`.
- FR-05: El sistema debe permitir a un socio consultar sus propios datos (nombre, email, teléfono,
  estado, código de acceso) mediante su `codigo_acceso`, sin exponer los datos de otros socios.

## Non-Functional Requirements

- NFR-01: El listado paginado de clientes debe responder en menos de 1 segundo (percentil 95) con
  hasta 10.000 registros en la tabla.
- NFR-02: La generación del `codigo_acceso` debe garantizar unicidad: si el valor generado
  aleatoriamente colisiona con uno existente, el sistema debe reintentar hasta un máximo de 5
  intentos antes de responder con un error, sin exponer el conflicto de unicidad como un error de
  validación del cliente.
- NFR-03: El email debe validarse con un formato válido y un máximo de 160 caracteres, coherente con
  la columna `email VARCHAR(160)` ya declarada en el schema de `clientes`.

## Acceptance Criteria

- AC-01 (FR-01): WHEN el administrador crea un cliente con datos válidos {nombre, email, telefono},
  THE sistema SHALL responder HTTP 201 con el cliente creado, un `codigo_acceso` único de 6
  caracteres y estado `"activo"`.
- AC-02 (FR-01): IF el email ya está registrado en otro cliente, THEN THE sistema SHALL rechazar la
  creación con HTTP 409 sin crear el cliente.
- AC-03 (FR-02): WHEN hay 45 clientes en la base y el administrador lista clientes con `page=1` y
  `size=20`, THE sistema SHALL devolver 20 clientes y un total de 45.
- AC-04 (FR-02): WHEN el administrador lista clientes sin especificar `page` ni `size`, THE sistema
  SHALL usar `page=1` y `size=20` por defecto.
- AC-05 (FR-03): WHEN el administrador actualiza el email de un cliente existente a un valor válido
  y no usado por otro cliente, THE sistema SHALL responder HTTP 200 con el email actualizado.
- AC-06 (FR-03): IF el id del cliente a actualizar no existe, THEN THE sistema SHALL responder HTTP
  404 sin modificar ningún registro.
- AC-07 (FR-04): WHEN el administrador cambia el estado de un cliente a uno de `activo`, `inactivo`
  o `moroso`, THE sistema SHALL responder HTTP 200 con el estado actualizado.
- AC-08 (FR-04): IF el estado solicitado no es uno de los 3 valores permitidos, THEN THE sistema
  SHALL rechazar el cambio con HTTP 400 sin modificar el cliente.
- AC-09 (FR-05): WHEN un socio consulta sus propios datos con su `codigo_acceso`, THE sistema SHALL
  devolver únicamente nombre, email, teléfono, estado y código de acceso de ese socio.
- AC-10 (FR-05): IF el `codigo_acceso` consultado no corresponde a ningún socio, THEN THE sistema
  SHALL responder HTTP 404.
- AC-11 (FR-05): WHEN el socio A con datos {nombre: "Juan"} y el socio B con datos {nombre: "Pedro"}
  consultan cada uno sus propios datos, THE sistema SHALL devolver a cada uno solo los suyos, nunca
  los del otro.
- AC-12 (FR-01): IF la generación aleatoria del `codigo_acceso` colisiona con uno ya existente, THEN
  THE sistema SHALL reintentar la generación (hasta el máximo de NFR-02) hasta obtener un valor
  único, sin que la colisión sea visible como un error para quien llama al endpoint.

## Out of Scope

- Eliminar (`DELETE`) un cliente — ningún RF del PRD maestro lo pide para esta entidad.
- Autenticación/autorización de quién puede llamar los endpoints admin vs. self-service — fuera de
  alcance del proyecto completo (ver "Riesgos y Dependencias" del PRD maestro).
- Validación automática de morosidad basada en pagos vencidos al cambiar el estado — RF-04 permite
  que el administrador fije el estado manualmente; la lógica de acceso que valida `fecha_vencimiento`
  contra el estado es responsabilidad de la futura feature de check-in (accesos).
- Exportación (CSV/Excel) o importación masiva de clientes.
- Historial/auditoría de cambios de estado.

## Risks and Mitigations

- Riesgo: colisión al generar `codigo_acceso` aleatoriamente (espacio de 6 caracteres alfanuméricos,
  colisión posible aunque poco probable con pocos miles de clientes). Mitigación: NFR-02 — reintento
  acotado (máx. 5) antes de fallar.
- Riesgo: el administrador puede fijar el estado `"moroso"` de un cliente sin que exista una razón
  real (ningún pago vencido). Mitigación: aceptado — es el comportamiento que RF-08 pide
  explícitamente (cambio manual de estado); la coherencia entre pagos y estado la valida la futura
  feature de check-in, no este CRUD.
- Riesgo: sin autenticación, cualquiera con acceso a la red puede invocar los endpoints admin.
  Mitigación: riesgo ya aceptado a nivel de todo el proyecto (ver PRD maestro) — este ticket no
  introduce mitigación nueva ni la retira.

## Dependencies

- Tabla `clientes` (schema de FEAT-001) — este ticket no modifica el schema, solo agrega operaciones
  sobre las columnas ya existentes.
- `internal/repository/clientes.go` (`ClienteRepository.FindByCodigoAcceso`, FEAT-001) — se extiende
  con nuevos métodos (crear, listar, actualizar, cambiar estado); el método existente no se toca, ya
  que lo sigue usando el flujo de pagos.
- Middleware CORS y rate limiting ya montados en `internal/router/` (FEAT-001, FEAT-003) — los nuevos
  endpoints se agregan al mismo grupo `/api/v1`, heredando ambos.
