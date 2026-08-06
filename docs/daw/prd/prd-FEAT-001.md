# PRD FEAT-001: Socio consulta su propio historial de pagos (RF-10)

| Field | Value |
|-------|-------|
| Ticket | FEAT-001 |
| Tracker | none |
| Date | 2026-08-06 |
| PRD loops | 0 |

## Context and Problem

El PRD madre (`docs/daw/prd/PRD.md`, RF-10) exige que un socio pueda listar sus propios pagos
históricos con paginación, sin ver los pagos de otros socios (AC-15, AC-35). Hoy no existe ningún
endpoint de pagos, ni tablas `clientes`/`pagos` en una base de datos real: el repo es greenfield.

La autenticación (login/registro/RBAC) está explícitamente fuera de alcance del proyecto en esta
versión (ver "Riesgos y Dependencias" del PRD madre). Sin embargo, RF-10 exige aislar los datos por
socio. Este ticket resuelve esa tensión de la única forma compatible con el alcance actual: el socio
se identifica en la URL por su `codigo_acceso` (el mismo identificador de 6 caracteres usado para
check-in, RF-05), y el aislamiento es a nivel de datos — cada código devuelve únicamente sus propios
pagos. Verificar que quien hace la llamada es realmente el dueño de ese código queda fuera de este
ticket, igual que en el resto del PRD madre.

Como RF-05 (crear cliente) y RF-15 (registrar pago) todavía no existen como endpoints, este ticket
también sienta la base mínima de infraestructura (esquema de `clientes`/`pagos`, Docker Compose,
seed idempotente) para poder probar el endpoint end-to-end con datos reales.

## Goals

Que un socio pueda consultar `GET /api/v1/socios/{codigo_acceso}/pagos` y recibir únicamente su
propio historial de pagos, paginado y ordenado por fecha, con aislamiento total respecto a los pagos
de cualquier otro socio.

## Functional Requirements

- FR-01: El sistema debe permitir a un socio consultar su historial de pagos mediante
  `GET /api/v1/socios/{codigo_acceso}/pagos`, identificando al socio por su código de acceso.
- FR-02: La respuesta debe estar paginada con parámetros `page` y `size` (tamaño por defecto 20),
  devolviendo `data` (lista de pagos) y `total` (cantidad total de pagos de ese socio).
- FR-03: Cada pago devuelto debe incluir: `id`, `monto`, `fecha_pago`, `metodo_pago`,
  `fecha_vencimiento`, `plan_id`.
- FR-04: Los pagos deben devolverse ordenados por `fecha_pago` descendente (el más reciente primero).
- FR-05: El sistema debe aislar los datos por socio: la consulta de un socio nunca debe incluir
  pagos de otro socio, sin excepción.
- FR-06: El sistema debe proveer el esquema de base de datos (tablas `clientes` y `pagos`) y datos
  semilla vía `init.sql`, levantado con Docker Compose, de forma que el endpoint sea probable
  end-to-end con al menos dos socios con pagos distintos.

## Non-Functional Requirements

- NFR-01: `clientes` y `pagos` deben usar UUID como clave primaria (heredado de RNF-02 del PRD
  madre).
- NFR-02: `init.sql` debe ser idempotente — ejecutarlo varias veces no debe duplicar datos semilla
  ni producir errores (heredado de RNF-05 del PRD madre).
- NFR-03: Un entorno de desarrollo limpio debe quedar operativo con un solo comando
  (`docker compose up`) (heredado de RNF-06 del PRD madre).
- NFR-04: El historial de pagos paginado debe responder en menos de 1 segundo (percentil 95).
  *(Asunción: el PRD madre no fija un NFR específico para este endpoint; se adopta el mismo umbral
  que RNF-07 define para el listado paginado de clientes, por ser un endpoint de forma equivalente.)*

## Acceptance Criteria

- AC-01 (FR-01, FR-03): WHEN un socio con código de acceso válido y con pagos registrados consulta
  `GET /api/v1/socios/{codigo_acceso}/pagos`, THE sistema SHALL responder HTTP 200 con `data`
  conteniendo únicamente los pagos de ese socio (cada uno con `id`, `monto`, `fecha_pago`,
  `metodo_pago`, `fecha_vencimiento`, `plan_id`) y `total` igual a la cantidad de pagos de ese socio.
- AC-02 (FR-05): WHEN el socio A tiene 2 pagos y el socio B tiene 5 pagos y el socio A consulta su
  historial de pagos, THE sistema SHALL devolver únicamente los 2 pagos del socio A, nunca los del
  socio B.
- AC-03 (FR-01): IF el código de acceso no corresponde a ningún socio, THEN THE sistema SHALL
  responder HTTP 404 y no devolver ningún dato.
- AC-04 (FR-01, FR-02): WHEN un socio sin pagos registrados consulta su historial, THE sistema
  SHALL responder HTTP 200 con `data` vacío (`[]`) y `total` en 0.
- AC-05 (FR-02): WHEN se consulta el historial sin especificar `page` ni `size`, THE sistema SHALL
  aplicar `page=1` y `size=20` por defecto.
- AC-06 (FR-02, FR-04): WHEN un socio tiene más pagos que el `size` solicitado, THE sistema SHALL
  devolver los pagos ordenados por `fecha_pago` descendente, recortados según `page` y `size`.
- AC-07 (FR-06): IF `init.sql` se ejecuta más de una vez, THEN THE sistema SHALL mantener
  exactamente los mismos registros semilla, sin duplicarlos (consistente con AC-37 del PRD madre).

## Out of Scope

- Autenticación/autorización real: verificar que quien llama con un `codigo_acceso` es efectivamente
  su dueño. Sigue fuera de alcance, igual que en el PRD madre.
- Endpoints de alta/baja/modificación de clientes (RF-05 a RF-08) y de pagos (RF-15 a RF-17) —
  quedan para tickets futuros; este ticket solo lee.
- Check-in/check-out (RF-01/RF-02), dashboard financiero (RF-03/RF-04), planes, ejercicios y
  rutinas — no forman parte de este ticket.
- Datos expandidos del plan (p. ej. nombre) en la respuesta del pago — solo se devuelve `plan_id`.
- RF-09 (socio ve sus propios datos de perfil) y RF-27 (socio ve sus propias rutinas) — quedan para
  tickets separados, aunque comparten el mismo header "Control de Acceso" del PRD madre.

## Risks and Mitigations

- Riesgo: sin autenticación, cualquiera que conozca (o adivine) el `codigo_acceso` de otro socio
  puede ver su historial de pagos. Mitigación: riesgo heredado y ya documentado en el PRD madre; se
  resuelve cuando se implemente auth. Este ticket no lo resuelve — solo garantiza que el aislamiento
  de datos por código sea correcto, no que el código esté protegido.
- Riesgo: el `codigo_acceso` es de 6 caracteres — espacio de valores chico, lo que facilita
  enumeración una vez que este endpoint quede público. Mitigación: fuera de alcance de este ticket;
  a revisar cuando se diseñe auth (ver Riesgos del PRD madre).
- Riesgo: al no existir todavía los endpoints de alta de clientes/pagos (RF-05, RF-15), los datos de
  prueba dependen enteramente del seed de `init.sql`. Mitigación: FR-06 exige que el seed cubra al
  menos dos socios con distinta cantidad de pagos, para poder validar AC-02 de punta a punta.

## Dependencies

- PRD madre: `docs/daw/prd/PRD.md` (RF-10, AC-15, AC-35, RNF-02, RNF-05, RNF-06, RNF-07).
- Docker y Docker Compose para levantar PostgreSQL 16 (Alpine).
- Go 1.21+ / Gin para el backend (ver `AGENTS.md` → Stack).
