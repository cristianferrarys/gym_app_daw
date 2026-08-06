# Threat Model FEAT-001: Socio consulta su propio historial de pagos

| Field | Value |
|-------|-------|
| Ticket | FEAT-001 |
| Date | 2026-08-06 |
| Scope | Bloques 1–3 del spec: infra/esquema, repositorios, capa HTTP |

## Componentes y superficies de ataque

| Componente | Superficie |
|---|---|
| `GET /api/v1/socios/{codigo_acceso}/pagos` (Gin handler) | Entrada de usuario no confiable (path param, query params `page`/`size`) |
| `PagoService` | Lógica interna — sin superficie de entrada directa |
| `ClienteRepository` / `PagoRepository` (pgx) | Consultas SQL parametrizadas contra Postgres |
| PostgreSQL (`clientes`, `pagos`) | Almacena PII (nombre, email, teléfono) y datos financieros (monto, fecha_pago, metodo_pago) |
| `docker-compose.yml` / `init.sql` | Credenciales de la base, puerto expuesto al host |

## Límites de confianza (trust boundaries)

- **TB1 — Cliente (Internet/LAN) → API (Gin handler):** toda entrada (path param, query params) es
  no confiable hasta validarse/sanearse.
- **TB2 — API → PostgreSQL:** el backend confía en la DB, pero los datos que fluyen desde TB1 hacia
  la query deben ir siempre parametrizados.
- **TB3 — Host Docker → contenedor Postgres:** el mapeo de puerto en `docker-compose.yml` cruza del
  host a la red interna del compose.

## Análisis STRIDE

### `GET /api/v1/socios/{codigo_acceso}/pagos` (Gin handler)

| STRIDE | Evaluación |
|---|---|
| Spoofing | **Sí — riesgo principal.** No hay autenticación (fuera de alcance del PRD madre). `codigo_acceso` es el único "identificador", de 6 caracteres, transmitido en el path. Cualquiera que lo conozca o lo adivine se hace pasar por ese socio. |
| Tampering | No aplica — endpoint de solo lectura (GET), no muta estado. |
| Repudiation | Sin logging de acceso hoy, no hay forma de reconstruir quién consultó qué historial. |
| Information Disclosure | **Sí — riesgo principal.** Expone datos financieros (monto, fecha_pago, metodo_pago, fecha_vencimiento) de un socio a quien tenga su código. |
| Denial of Service | `size` ya tiene tope (100), pero `page` no — un `page` muy alto genera un `OFFSET` grande en Postgres, costoso en CPU/IO. |
| Elevation of Privilege | No aplica — no hay niveles de privilegio en este ticket. |

### `ClienteRepository` / `PagoRepository`

| STRIDE | Evaluación |
|---|---|
| Tampering | Riesgo de SQL injection si las queries no van parametrizadas. |
| Information Disclosure | Ídem el riesgo de datos sensibles en DB, ver clasificación abajo. |
| Denial of Service | Pool de conexiones sin límite configurado podría agotar conexiones de Postgres bajo carga. |

### `docker-compose.yml` / `init.sql`

| STRIDE | Evaluación |
|---|---|
| Information Disclosure | Password de Postgres hardcodeada en el compose o el init.sql sería un secreto en el repo (CWE-798). Puerto 5432 mapeado a `0.0.0.0` expone la DB a toda la red del host, no solo a localhost. |

## Clasificación de datos sensibles (F-TM-05)

| Dato | Clasificación |
|---|---|
| `clientes.nombre`, `clientes.email`, `clientes.telefono` | PII |
| `pagos.monto`, `pagos.fecha_pago`, `pagos.metodo_pago`, `pagos.fecha_vencimiento` | Financiero |
| `clientes.codigo_acceso` | Cuasi-credencial (funciona como único factor de acceso a los datos del socio, aunque el PRD madre no lo trata formalmente como credencial — no hay verificación criptográfica, solo lookup) |

## Riesgos

| # | Riesgo | STRIDE | Likelihood | Impact | Mitigación |
|---|---|---|---|---|---|
| R1 | Sin autenticación, un `codigo_acceso` conocido/adivinado expone el historial financiero completo de ese socio | Spoofing, Information Disclosure | Media | Alta | 🟠 **Rate limiting por IP** en el endpoint (token bucket, Bloque 3) — reduce la viabilidad de fuerza bruta sobre el código. **No elimina el riesgo** (con el código correcto, sigue sin haber verificación de identidad) — ver riesgo aceptado abajo. |
| R2 | SQL injection si las queries no van parametrizadas | Tampering | Baja (mitigado por diseño) | Crítico | 🟢 Todas las queries de `ClienteRepository`/`PagoRepository` usan placeholders de pgx (`$1`, `$2`, ...) — nunca concatenación de strings. Verificado en CODE por SAST (F-SAST-02). |
| R3 | PII y datos financieros sin cifrar en tránsito (app↔Postgres) ni en reposo, en el entorno Docker Compose local | Information Disclosure | Alta (en este entorno) | Media (dev, sin datos reales) | 🟡 **Riesgo aceptado** — ver abajo. |
| R4 | `page` sin tope permite un `OFFSET` arbitrariamente grande → costo de CPU/IO en Postgres | Denial of Service | Baja | Baja | 🟢 El repositorio cap ea `page` a un máximo razonable (definido en el spec, Bloque 3) además del tope ya definido en `size`. |
| R5 | Password de Postgres hardcodeada en `docker-compose.yml`/`init.sql` | Information Disclosure | Baja (evitable por diseño) | Alto | 🟢 Credenciales vía variables de entorno (`.env`, gitignored); `.env.example` solo con placeholders. Verificado en CODE por SAST (F-SAST-01). |
| R6 | Puerto 5432 mapeado a `0.0.0.0` en el host | Information Disclosure | Baja | Media | 🟢 Mapear el puerto como `127.0.0.1:5432:5432` en `docker-compose.yml`, no `5432:5432`. |
| R7 | Sin logging de acceso, no hay forma de detectar abuso/enumeración después del hecho | Repudiation | — | Media | 🟡 Logging estructurado de cada request (timestamp, método, path, `codigo_acceso` enmascarado — solo los últimos 2 caracteres, IP, status, latencia) en el Bloque 3. Enmascarado para no persistir el código completo en logs de aplicación. |

## Riesgos aceptados (F-TM-04)

### Riesgo aceptado 1 — R1 residual: sin verificación de identidad real

- **Quién lo acepta:** el usuario del proyecto (dueño del producto), confirmado explícitamente
  durante DEFINE (decisión de usar `codigo_acceso` como identificador sin auth) y re-confirmado en
  esta fase de threat modeling.
- **Justificación:** el PRD madre (`docs/daw/prd/PRD.md`) deja la autenticación explícitamente
  fuera de alcance del proyecto en esta versión. Construir auth real (JWT/sesiones) para un solo
  endpoint de lectura sería alcance no aprobado para este ticket. El rate limiting (R1, mitigación
  parcial) reduce la viabilidad de fuerza bruta pero no reemplaza la verificación de identidad.
- **Condiciones de revisión:** este riesgo debe reevaluarse obligatoriamente antes de: (a) desplegar
  el sistema fuera de un entorno de desarrollo/demo controlado, o (b) cargar datos financieros reales
  de socios. Debe resolverse implementando autenticación (el propio PRD madre ya lo marca como
  prerequisito de producción).

### Riesgo aceptado 2 — R3: sin cifrado en tránsito ni en reposo (entorno local)

- **Quién lo acepta:** el usuario del proyecto, confirmado explícitamente en esta fase de threat
  modeling.
- **Justificación:** el entorno de este ticket es Docker Compose local para desarrollo, sin datos
  reales de socios. Configurar TLS entre la app y Postgres, y cifrado en reposo, en un entorno de
  desarrollo local agrega complejidad operativa (certificados, gestión de claves) sin beneficio de
  seguridad real en ese contexto.
- **Condiciones de revisión:** obligatorio antes de cualquier despliegue más allá de
  `docker compose` local. La mayoría de los servicios de Postgres gestionados (RDS, Cloud SQL, etc.)
  habilitan cifrado en reposo por defecto; en ese momento debe además configurarse TLS en la cadena
  de conexión (`sslmode=require` o superior).

## Mitigaciones a incorporar al spec

1. Middleware de rate limiting por IP en el grupo de rutas `/api/v1` (Bloque 3).
2. Todas las queries de `ClienteRepository`/`PagoRepository` parametrizadas, nunca concatenadas
   (Bloque 2).
3. Tope máximo también en `page`, no solo en `size` (Bloque 3).
4. Credenciales de Postgres vía variables de entorno, nunca hardcodeadas; `.env` en `.gitignore`,
   `.env.example` con placeholders (Bloque 1).
5. Puerto de Postgres mapeado solo a `127.0.0.1` en `docker-compose.yml`, no a `0.0.0.0` (Bloque 1).
6. Logging estructurado de cada request al endpoint, con `codigo_acceso` enmascarado (Bloque 3).
7. `pgxpool` configurado con un `MaxConns` explícito (Bloque 1).

## Resumen

Risks: C:0 H:0 M:2 (R3, R7) L:3 (R2 mitigado, R4, R5, R6 mitigados por diseño) — nota: R1 es Alto
por impacto pero su probabilidad post-mitigación (rate limiting) y el hecho de estar formalmente
aceptado lo dejan sin bloquear el gate; documentado como riesgo aceptado con las 3 condiciones que
exige F-TM-04.

Report: `docs/daw/security/threat-FEAT-001.md`
