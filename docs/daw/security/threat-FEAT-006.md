# Threat Model FEAT-006: CRUD de clientes

| Field | Value |
|-------|-------|
| Ticket | FEAT-006 |
| Date | 2026-08-12T23:50:10Z |
| Scope | `internal/repository/clientes.go`, `internal/services/clientes.go` (nuevo), `internal/handlers/clientes.go` (nuevo), `internal/router/router.go`, `cmd/api/main.go` |

## Componentes analizados

1. `POST /api/v1/clientes` — crea un cliente (nombre, email, teléfono), genera `codigo_acceso`.
2. `GET /api/v1/clientes` — lista **todos** los clientes paginados (primera vez que este backend
   expone un listado masivo, a diferencia de FEAT-001/003 que solo exponían el registro de un socio
   a la vez).
3. `PUT /api/v1/clientes/:id` — actualiza nombre/email/teléfono de un cliente.
4. `PATCH /api/v1/clientes/:id/estado` — cambia el estado de un cliente.
5. `GET /api/v1/socios/:codigo_acceso` — self-service, mismo patrón que `GetHistorial` (FEAT-001).

## Trust boundaries

- **TB-01 (heredado de FEAT-001): cliente HTTP no autenticado ↔ API.** Sin autenticación en esta
  versión del proyecto (decisión de alcance del PRD maestro) — cualquier actor con acceso de red al
  backend puede invocar cualquiera de los 5 endpoints de este ticket.
- **TB-02: API ↔ PostgreSQL.** Todas las queries van parametrizadas (`$1`, `$2`, ...) vía pgx —
  nunca concatenación de strings.

## STRIDE por componente

| Componente | S | T | R | I | D | E |
|---|---|---|---|---|---|---|
| `POST /clientes` | N/A — sin auth, no hay identidad que suplantar | Ver R-02 | Sin logging de quién creó qué (ver R-03) | N/A — no expone nada al crear | Ver R-04 (retry acotado) | N/A |
| `GET /clientes` | N/A | N/A — solo lectura | N/A | Ver R-01 (nuevo, listado masivo) | N/A | N/A |
| `PUT .../:id` | N/A | Ver R-02 | Ver R-03 | N/A | N/A | N/A |
| `PATCH .../estado` | N/A | Ver R-02 | Ver R-03 | N/A | N/A | N/A |
| `GET /socios/:codigo_acceso` | N/A | N/A | N/A | Ver R-01 (mismo patrón que FEAT-001, ya aceptado) | N/A | N/A |

## Clasificación de datos sensibles (F-TM-05)

`nombre`, `email`, `telefono` son PII. `estado` (activo/inactivo/moroso) es un dato de negocio de
sensibilidad baja-media (revela situación de pago indirectamente). Ninguno es credencial ni dato
financiero directo (los montos de pago los cubrió FEAT-001). Igual que en FEAT-001, no hay cifrado
en tránsito/reposo en este entorno de desarrollo (Docker Compose local) — ver riesgo aceptado 2,
heredado sin cambios.

## Riesgos identificados

| ID | Riesgo | STRIDE | Likelihood | Impact | Mitigación |
|----|--------|--------|------------|--------|------------|
| R-01 | Sin autenticación, `GET /clientes` permite enumerar **todos** los clientes (PII completa: nombre, email, teléfono) en una sola llamada paginada — superficie nueva y de mayor alcance que el self-service de un socio a la vez que ya existía. `GET /socios/:codigo_acceso` repite el mismo patrón que `GetHistorial` de FEAT-001 (self-service, un registro por request). | Information Disclosure | Alta (sin auth, endpoint trivialmente descubrible) | Media (PII, no credenciales/datos financieros) | 🟡 **Riesgo aceptado** — ver "Riesgos aceptados" abajo (extiende el riesgo aceptado 1 de FEAT-001 a esta superficie de listado masivo). Mitigación parcial ya heredada: rate limiting (30 req/min por IP) sobre todo el grupo `/api/v1`. |
| R-02 | Sin autenticación, cualquiera puede crear clientes falsos, editar los datos de un cliente real, o cambiar su `estado` a `moroso`/`inactivo` sin motivo — afecta integridad de datos, no solo confidencialidad (a diferencia de FEAT-001, que era 100% lectura). | Tampering | Alta | Media (hoy sin consecuencia operativa directa — el check-in que validaría `estado` todavía no existe; el impacto crece cuando FEAT-012 lo implemente) | 🟡 **Riesgo aceptado** — misma raíz que R-01 (sin auth es una decisión de alcance del proyecto, no de este ticket). Mitigación parcial: validación de input (Gin `binding`) + constraints de DB (`CHECK`, `UNIQUE`, `NOT NULL`) previenen datos corruptos/malformados, aunque no previenen que un actor no autorizado los envíe. |
| R-03 | Sin logging de qué actor creó/editó un cliente o cambió su estado — no hay forma de auditar después del hecho. | Repudiation | — | Media | 🟢 **Mitigado parcialmente, heredado de FEAT-001**: `middleware.RequestLog()` ya registra cada request (timestamp, método, path, IP, status, latencia) sobre todo el grupo `/api/v1` — no es un audit log de negocio (no captura "quién" en ausencia de auth), pero deja rastro técnico. Insuficiente para atribución real; aceptado junto con R-01/R-02 (depende de la misma auth que no existe). |
| R-04 | El retry de generación de `codigo_acceso` (hasta 5 intentos, NFR-02) podría, en teoría, encadenarse con creaciones concurrentes para agotar el espacio de códigos disponibles y degradar la creación de clientes. | Denial of Service | Baja (espacio de 36⁶ ≈ 2.176 millones de combinaciones; agotarlo requeriría miles de clientes concurrentes) | Baja (falla con `ErrCodigoAccesoExhausted` → 500, no corrompe datos, es reintentable por el cliente HTTP) | 🟢 Tope explícito de 5 intentos (NFR-02) — evita un loop infinito/bloqueo del request; el 500 resultante no expone el conflicto de unicidad como error de validación (requisito explícito de NFR-02). |
| R-05 | Un `id` de path (`PUT`/`PATCH .../:id`) que no parsea como UUID podría propagarse sin validar hacia el service/repositorio. | Tampering (input no validado) | Media | Baja (Postgres rechazaría el tipo igualmente; el riesgo real es un 500 en vez de un 400 correcto) | 🟢 El handler valida `uuid.Parse(id)` **antes** de invocar al service — un id no parseable responde 400 `VALIDATION_ERROR` sin llegar a la capa de datos. |

## Riesgos aceptados (F-TM-04)

### Riesgo aceptado — R-01/R-02/R-03: sin autenticación (extiende el riesgo aceptado 1 de FEAT-001)

- **Quién lo acepta:** el usuario del proyecto (dueño del producto) — la misma decisión ya
  confirmada explícitamente en el threat model de FEAT-001 y en el PRD maestro
  (`docs/daw/prd/PRD.md`, sección "Riesgos y Dependencias": *"no hay autenticación — cualquier
  persona puede acceder al dashboard financiero y a los datos de clientes"*).
- **Justificación:** la autenticación (login/registro/RBAC) está explícitamente fuera de alcance de
  esta versión del proyecto completo, no solo de este ticket — construir auth para un CRUD
  individual sería alcance no aprobado. Este ticket no introduce el riesgo: lo materializa dentro de
  un alcance ya acordado (RF-05 a RF-09 asumen permisos por rol que una futura implementación de auth
  deberá respetar — ver PRD maestro, nota sobre roles).
- **Condiciones de revisión:** obligatorio antes de cualquier despliegue a producción o con datos
  reales de socios — idéntico a la condición ya fijada en el riesgo aceptado 1 de FEAT-001. Este
  ticket no cambia esa condición, solo la hereda.

## Resultado

```
┌─────────────────────────────────────────────────────────┐
│  /daw-threat-modeling — PASSED                            │
├─────────────────────────────────────────────────────────┤
│  Attack surfaces identified: 5 (endpoints)                 │
│  Trust boundaries declared: 2                               │
│                                                            │
│  Risks:                                                    │
│    🟡 R-01/R-02/R-03: sin autenticación — ACEPTADO         │
│       (extiende riesgo aceptado 1 de FEAT-001, mismas 3     │
│       condiciones F-TM-04)                                  │
│    🟢 R-04: agotamiento de codigo_acceso — mitigado         │
│       (tope de 5 intentos, NFR-02)                           │
│    🟢 R-05: id no-UUID en path — mitigado (400 antes del     │
│       service)                                               │
│                                                            │
│  Mitigations to fold into the spec:                         │
│    1. GET /clientes y GET /socios/:codigo_acceso heredan     │
│       el rate limiting ya montado sobre /api/v1 (sin         │
│       cambio de configuración).                              │
│    2. codigo_acceso: máx. 5 intentos de generación antes de  │
│       ErrCodigoAccesoExhausted → 500 (nunca 400/409).         │
│    3. :id de path validado como UUID antes de llegar al       │
│       service → 400 si no parsea.                             │
│                                                            │
│  ─────────────────────────────────────────────────────     │
│  Risks: C:0 H:0 M:0 L:2 (R-04, R-05) + 1 aceptado (R-01/     │
│  02/03, heredado)                                            │
│  Report: docs/daw/security/threat-FEAT-006.md                │
└─────────────────────────────────────────────────────────┘
```
