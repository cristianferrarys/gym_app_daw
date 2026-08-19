# Threat Model FEAT-008: CRUD de planes de membresía

| Field | Value |
|-------|-------|
| Ticket | FEAT-008 |
| Date | 2026-08-19T22:25:00Z |
| Scope | `internal/repository/planes.go` (nuevo), `internal/services/planes.go` (nuevo), `internal/handlers/planes.go` (nuevo), `internal/router/router.go`, `cmd/api/main.go`, `db/init.sql` |

## Componentes analizados

1. `POST /api/v1/planes` — crea un plan (nombre, precio, duración en días).
2. `GET /api/v1/planes` — lista **todos** los planes, sin paginación (volumen bajo esperado, NFR-04).
3. `PUT /api/v1/planes/:id` — actualiza nombre/precio/duración de un plan.
4. `DELETE /api/v1/planes/:id` — elimina un plan (sin protección de integridad referencial: no hay
   FK desde `pagos.plan_id` todavía).

## Trust boundaries

- **TB-01 (heredado de FEAT-001/FEAT-006): cliente HTTP no autenticado ↔ API.** Sin autenticación en
  esta versión del proyecto (decisión de alcance del PRD maestro) — cualquier actor con acceso de red
  al backend puede invocar cualquiera de los 4 endpoints de este ticket.
- **TB-02: API ↔ PostgreSQL.** Todas las queries van parametrizadas (`$1`, `$2`, ...) vía pgx — nunca
  concatenación de strings.

## STRIDE por componente

| Componente | S | T | R | I | D | E |
|---|---|---|---|---|---|---|
| `POST /planes` | N/A — sin auth, no hay identidad que suplantar | Ver R-02 | Ver R-03 | N/A — precio/duración no son PII | N/A | N/A |
| `GET /planes` | N/A | N/A — solo lectura | N/A | Ver R-01 (listado masivo, sin auth) | N/A | N/A |
| `PUT .../:id` | N/A | Ver R-02, R-04 | Ver R-03 | N/A | N/A | N/A |
| `DELETE .../:id` | N/A | Ver R-05 (huérfanos en `pagos.plan_id`) | Ver R-03 | N/A | N/A | N/A |

## Clasificación de datos sensibles (F-TM-05)

`nombre`, `precio` y `duracion_dias` son datos de negocio (estrategia de precios del gimnasio), no
PII ni credenciales — a diferencia de `clientes` (FEAT-006), este ticket no maneja ningún dato
personal de un socio. Sensibilidad baja: conocer el precio de un plan no compromete a ninguna
persona identificable. No hay cifrado en tránsito/reposo en este entorno de desarrollo (Docker
Compose local) — mismo riesgo aceptado heredado sin cambios de FEAT-001/FEAT-006, y de impacto menor
acá por no involucrar PII.

## Riesgos identificados

| ID | Riesgo | STRIDE | Likelihood | Impact | Mitigación |
|----|--------|--------|------------|--------|------------|
| R-01 | Sin autenticación, `GET /planes` permite enumerar todos los planes (nombre, precio, duración) en una sola llamada — expone la estrategia de precios del gimnasio a cualquier actor con acceso de red. | Information Disclosure | Alta (sin auth, endpoint trivialmente descubrible) | Baja (dato de negocio, no PII ni credenciales — impacto reputacional/competitivo menor, no legal) | 🟡 **Riesgo aceptado** — ver "Riesgos aceptados" abajo (extiende el riesgo aceptado 1 de FEAT-001/FEAT-006 a esta superficie). Mitigación parcial ya heredada: rate limiting (30 req/min por IP) sobre todo el grupo `/api/v1`. |
| R-02 | Sin autenticación, cualquiera puede crear planes falsos o modificar el precio/duración de un plan existente — afecta integridad de datos de negocio (ej. bajar el precio de un plan a 0.01 no es posible por el `CHECK (precio > 0)`, pero sí modificarlo a un valor arbitrario válido). | Tampering | Alta | Media (impacto financiero directo si un plan modificado se usa para registrar pagos futuros) | 🟡 **Riesgo aceptado** — misma raíz que R-01 (sin auth es una decisión de alcance del proyecto, no de este ticket). Mitigación parcial: validación de input (`binding:"required,gt=0"`) + constraints de DB (`CHECK`) previenen valores inválidos, aunque no previenen que un actor no autorizado los envíe. |
| R-03 | Sin logging de qué actor creó/editó/eliminó un plan — no hay forma de auditar después del hecho. | Repudiation | — | Baja (dato de negocio, no financiero-transaccional como un pago ya registrado) | 🟢 **Mitigado parcialmente, heredado de FEAT-001**: `middleware.RequestLog()` ya registra cada request (timestamp, método, path, IP, status, latencia) sobre todo el grupo `/api/v1`. Insuficiente para atribución real; aceptado junto con R-01/R-02 (depende de la misma auth que no existe). |
| R-04 | Un `id` de path (`PUT`/`DELETE .../:id`) que no parsea como entero podría propagarse sin validar hacia el service/repositorio. | Tampering (input no validado) | Media | Baja (Postgres rechazaría el tipo igualmente; el riesgo real es un 500 en vez de un 400 correcto) | 🟢 El handler valida `strconv.Atoi(id)` **antes** de invocar al service — un id no parseable responde 400 `VALIDATION_ERROR` sin llegar a la capa de datos. |
| R-05 | `DELETE /planes/:id` no valida si el plan tiene pagos asociados — sin FK desde `pagos.plan_id` (explícitamente fuera de alcance, PRD FEAT-008), eliminar un plan podría dejar referencias huérfanas si en el futuro existieran pagos apuntando a ese `plan_id`. | Tampering (integridad referencial) | Baja hoy (RF-15/16/17 — pagos admin — todavía no están implementados, así que no puede existir un pago real apuntando a un plan) | Baja hoy / Media si se implementa pagos admin sin agregar la FK primero | 🟡 **Riesgo aceptado** — ver "Riesgos aceptados" abajo. Documentado ya en el PRD FEAT-008 ("Riesgos y Dependencias"). |

## Riesgos aceptados (F-TM-04)

### Riesgo aceptado — R-01/R-02/R-03: sin autenticación (extiende el riesgo aceptado 1 de FEAT-001/FEAT-006)

- **Quién lo acepta:** el usuario del proyecto (dueño del producto) — la misma decisión ya confirmada
  explícitamente en los threat models de FEAT-001 y FEAT-006, y en el PRD maestro
  (`docs/daw/prd/PRD.md`, sección "Riesgos y Dependencias").
- **Justificación:** la autenticación (login/registro/RBAC) está explícitamente fuera de alcance de
  esta versión del proyecto completo, no solo de este ticket. Este ticket no introduce el riesgo: lo
  materializa dentro de un alcance ya acordado.
- **Condiciones de revisión:** obligatorio antes de cualquier despliegue a producción o con datos
  reales — idéntico a la condición ya fijada en el riesgo aceptado 1 de FEAT-001. Este ticket no
  cambia esa condición, solo la hereda.

### Riesgo aceptado — R-05: eliminar un plan sin protección de integridad referencial

- **Quién lo acepta:** el usuario del proyecto (dueño del producto), confirmado al aprobar el PRD
  FEAT-008 (sección "Riesgos y Mitigaciones": *"no hay pagos admin todavía (RF-15 a RF-17 no están
  implementados), así que hoy no puede existir un pago real apuntando a un plan eliminado"*).
- **Justificación:** agregar la FK `pagos.plan_id → planes.id` ahora sería alcance no aprobado para
  este ticket — es responsabilidad explícita del futuro ticket de pagos admin, que es quien primero
  necesita esa relación para validar el plan al registrar un pago.
- **Condiciones de revisión:** obligatorio antes de implementar el ticket de pagos admin (RF-15 a
  RF-17) — ese ticket debe decidir si agrega la FK con `ON DELETE RESTRICT` (bloquear el delete si
  hay pagos asociados) o una estrategia equivalente.

## Resultado

```
┌─────────────────────────────────────────────────────────┐
│  /daw-threat-modeling — PASSED                            │
├─────────────────────────────────────────────────────────┤
│  Attack surfaces identified: 4 (endpoints)                 │
│  Trust boundaries declared: 2                               │
│                                                            │
│  Risks:                                                    │
│    🟡 R-01/R-02/R-03: sin autenticación — ACEPTADO         │
│       (extiende riesgo aceptado 1 de FEAT-001/FEAT-006,     │
│       mismas 3 condiciones F-TM-04)                          │
│    🟡 R-05: DELETE sin protección referencial — ACEPTADO    │
│       (documentado en el PRD, revisar antes de pagos admin)  │
│    🟢 R-04: id no-numérico en path — mitigado (400 antes     │
│       del service)                                            │
│                                                            │
│  Mitigations to fold into the spec:                         │
│    1. GET /planes hereda el rate limiting ya montado sobre   │
│       /api/v1 (sin cambio de configuración).                 │
│    2. precio/duracion_dias validados con binding gt=0 en el  │
│       handler + CHECK en la DB.                               │
│    3. :id de path validado como entero antes de llegar al     │
│       service → 400 si no parsea.                             │
│                                                            │
│  ─────────────────────────────────────────────────────     │
│  Risks: C:0 H:0 M:0 L:1 (R-04) + 2 aceptados (R-01/02/03      │
│  heredado, R-05 nuevo)                                        │
│  Report: docs/daw/security/threat-FEAT-008.md                │
└─────────────────────────────────────────────────────────┘
```
