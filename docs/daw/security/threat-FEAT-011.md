# Threat Model FEAT-011: Frontend de pagos administrados

| Field | Value |
|-------|-------|
| Ticket | FEAT-011 |
| Date | 2026-08-26 |
| Scope | `frontend/src/features/pagos/**` (nuevo), `frontend/src/features/clientes/api/clientes.ts` (firma de `listarClientes` extendida), `frontend/src/App.tsx` (integración de tab) |

## Componentes y superficies de ataque

| Componente | Superficie |
|---|---|
| `FormularioPago` (nuevo) | Entrada de usuario: `monto`, `fecha_pago`, `metodo_pago`, `fecha_vencimiento`; `cliente_id`/`plan_id` vienen de un `<select>` restringido a opciones ya cargadas, no de texto libre |
| `TablaPagos`/`FilaPago` (nuevo) | Renderizado de datos financieros de **todos** los pagos del gimnasio (monto, fechas, nombre de cliente/plan resuelto) — la misma superficie de lectura que `GET /api/v1/pagos` (FEAT-010), ahora consumible desde un navegador sin conocimientos técnicos |
| Filtro por cliente (nuevo, en `PagosView`) | Lectura acotada por `cliente_id`, mismo dato que ya circula sin auth desde FEAT-006/007 |
| `listarClientes` (modificado) | Cambio de firma (agrega `size` opcional) — no agrega un `fetch` nuevo ni cambia el endpoint que consume |
| `usePagos` (nuevo) | Orquesta 3 fuentes (`pagos`, `clientes`, `planes`) — construye mapas id→nombre en el cliente, sin persistir ni enviar nada nuevo al backend |

## Límites de confianza (trust boundaries)

- **TB1 — Navegador/cliente HTTP (sin autenticar) → API (heredado de FEAT-001/006/007/008/009/010):**
  sin cambios de fondo. Este ticket no agrega superficie nueva del lado del servidor — reutiliza
  exactamente los 3 endpoints de pagos ya auditados en `threat-FEAT-010.md`, más los de
  clientes/planes ya auditados en `threat-FEAT-006/008.md`.
- **TB2 (mismo nivel de confianza, no es un cruce) — `FormularioPago`/filtro → `api/pagos.ts`:**
  el frontend no es un límite de confianza en sí mismo (todo el código corre en el navegador del
  mismo actor no autenticado); la validación real ocurre del lado del servidor, ya cubierta por
  FEAT-010. El frontend valida localmente solo para UX (feedback inmediato), nunca como control de
  seguridad.

## Análisis STRIDE

### Formulario de registro (`FormularioPago`)

| STRIDE | Evaluación |
|---|---|
| Spoofing | No aplica — sin identidad que impersonar, igual que el resto del proyecto sin auth. |
| Tampering | `cliente_id`/`plan_id` restringidos a opciones de un `<select>` poblado por el propio frontend (no texto libre) — reduce el margen de error de tipeo, pero no es un control de seguridad: un actor que hable HTTP directo sigue pudiendo enviar cualquier `cliente_id`/`plan_id`, y el backend (`RegistrarPago`, FEAT-010) ya los valida con `FindByID` antes del insert. `monto`/fechas validados en el cliente solo para UX; el backend revalida (`binding` de Gin + `time.Parse`, FEAT-010). |
| Repudiation | Sin cambios — `middleware.RequestLog()` (backend) sigue sin atribución a un actor. |
| Information Disclosure | No agrega superficie nueva — el formulario no expone datos, solo los envía. |
| Denial of Service | Sin amplificación nueva. |
| Elevation of Privilege | No aplica. |

### Tabla y filtro (`TablaPagos`, `FilaPago`, filtro por cliente)

| STRIDE | Evaluación |
|---|---|
| Information Disclosure | **Ver R1** — hace directamente navegable/legible desde un navegador la misma superficie financiera que `GET /api/v1/pagos` ya exponía vía REST (FEAT-010). No es un dato nuevo, pero sí una reducción de la barrera de acceso: antes hacía falta saber armar una request HTTP, ahora alcanza con abrir la URL del frontend. |
| Tampering | Los nombres de cliente/plan se renderizan vía JSX (React escapa por default; no hay `dangerouslySetInnerHTML` en el proyecto) — sin riesgo de inyección aunque un `nombre` contuviera markup. |
| Denial of Service | Paginación server-side ya heredada de FEAT-010 (`page`/`size`); el fetch de clientes/planes para los selects/lookup es una sola llamada fija al montar la vista, sin amplificación controlable por el usuario. |

### Extensión de `listarClientes` (`features/clientes/api/clientes.ts`)

| STRIDE | Evaluación |
|---|---|
| Tampering | El nuevo parámetro `size` es interno (el propio código del frontend lo fija en `CLIENTES_PLANES_SIZE=100`), nunca viaja como input de un usuario final — no hay forma de que un actor externo controle este valor. El backend además clampea a `maxSize=100` (`services/clientes.go`, heredado), red de seguridad independiente del frontend. |
| Denial of Service | El caller nuevo (`usePagos`) pide `size=100` una sola vez al montar — mismo orden de magnitud que las llamadas paginadas ya existentes (`size=20` × N páginas), sin amplificación. |

## Clasificación de datos sensibles (F-TM-05)

| Dato | Clasificación |
|---|---|
| `monto`, `fecha_pago`, `metodo_pago`, `fecha_vencimiento` | **Financiero** — mismo dato y misma clasificación que `threat-FEAT-010.md`; este ticket no cambia qué se expone, cambia cómo se consume (UI vs. curl). |
| Nombre de cliente resuelto en la tabla (`clienteNombrePorId`) | Vincula un pago (monto + fecha) al nombre real de una persona — combinación más legible/explotable en un vistazo que el `cliente_id` (UUID) crudo que ya exponía `GET /pagos`. Mismo dato subyacente (`clientes.nombre` ya es público sin auth desde FEAT-006/007), pero la correlación pago↔nombre queda más accesible. |

F-TM-07 (cifrado para PII/credenciales) **no aplica** — no hay credenciales en este ticket; el
entorno (Docker Compose local, sin TLS) es el mismo heredado del resto del proyecto, sin cambios
introducidos acá.

## Riesgos identificados

| # | Riesgo | STRIDE | Likelihood | Impact | Mitigación |
|---|---|---|---|---|---|
| R1 (extiende R1 de `threat-FEAT-010.md`, a su vez extensión de FEAT-001/006/007/008/009) | Sin autenticación, cualquiera con acceso a la URL del frontend puede ver, registrar y eliminar pagos reales desde una interfaz gráfica — sin necesidad de saber armar requests HTTP. La barrera de acceso baja respecto a FEAT-010 (API pura). | Information Disclosure, Tampering | Alta (una UI es trivialmente descubrible y usable por cualquiera con la URL, más que un endpoint REST) | Media (mismo dato financiero-transaccional ya aceptado en FEAT-010; este ticket no agrega un tipo de dato nuevo, reduce la fricción para accederlo) | 🟡 **Riesgo aceptado** — ver abajo, extiende una vez más el riesgo ya aceptado en FEAT-001/006/007/008/009/010 a la superficie de UI. |

No se identifican riesgos nuevos de Critical/High con mitigación técnica pendiente: este ticket es
consumo puro de endpoints ya auditados, sin lógica de negocio ni validación de seguridad propia —
toda la superficie de escritura real sigue siendo responsabilidad del backend (FEAT-010), que ya
valida `cliente_id`/`plan_id`/`monto`/fechas/`metodo_pago` independientemente de lo que el frontend
envíe.

## Riesgos aceptados (F-TM-04)

### Riesgo aceptado — R1: extensión del riesgo aceptado de `threat-FEAT-001/006/007/008/009/010.md` (sin autenticación) a la superficie de UI de pagos administrados

- **Quién lo acepta:** el usuario del proyecto (dueño del producto) — la misma decisión ya
  confirmada en los threat models de FEAT-001, FEAT-006, FEAT-007, FEAT-008, FEAT-009 y FEAT-010, y
  reconfirmada una vez más en esta fase para FEAT-011. Confirmado explícitamente por el usuario al
  aprobar este spec.
- **Justificación:** este ticket no introduce una vulnerabilidad técnica nueva ni un endpoint
  nuevo — es una interfaz de consumo sobre endpoints que FEAT-010 ya audita y valida por completo.
  El PRD maestro (`docs/daw/prd/PRD.md`, "Riesgos y Dependencias") acepta explícitamente la
  ausencia de autenticación como fuera de alcance para esta versión. Implementar autenticación
  solo para esta vista sería alcance no aprobado para este ticket, e inconsistente con el resto de
  la aplicación (clientes, planes, historial) que ya opera sin ella.
- **Condiciones de revisión:** idénticas a las ya fijadas — reevaluar obligatoriamente antes de:
  (a) desplegar el sistema fuera de un entorno de desarrollo/demo controlado, o (b) cargar datos
  financieros reales del gimnasio. Este ticket no cambia esa condición, solo la hereda una vez más
  — y la extiende explícitamente a la primera superficie de este dato que es navegable desde un
  navegador común, sin herramientas técnicas.

## Mitigaciones a incorporar al spec

1. Reconfirmación explícita del riesgo aceptado R1 (sin auth, heredado y extendido a la UI de
   pagos), sin acción de código adicional — ninguna mitigación técnica nueva aplica porque el
   control real ya vive en el backend (FEAT-010).
2. `FilaPago`/`TablaPagos` renderizan nombres de cliente/plan vía JSX estándar (sin
   `dangerouslySetInnerHTML`) — documentado explícitamente en el spec (Block 3) para que no se
   introduzca por accidente al implementar el fallback de nombre no encontrado.
3. El nuevo parámetro `size` de `listarClientes` queda fijado internamente
   (`CLIENTES_PLANES_SIZE=100`, Block 1) — nunca expuesto como input de usuario, documentado en el
   spec para que una futura extensión no lo convierta en un query param libre sin revisar el
   clamping del backend.

## Resultado

```
┌─────────────────────────────────────────────────────────┐
│  /daw-threat-modeling — PASSED                            │
├─────────────────────────────────────────────────────────┤
│  Attack surfaces identified: 4 (formulario, tabla/filtro,  │
│    extensión de listarClientes, hook usePagos)              │
│  Trust boundaries declared: 2 (1 heredado, 1 aclarado)      │
│                                                              │
│  Risks:                                                      │
│    🟡 R1: sin autenticación — ACEPTADO (extiende el riesgo   │
│       aceptado de FEAT-001/006/007/008/009/010, mismas 3      │
│       condiciones F-TM-04, extendido a la primera UI          │
│       navegable de datos financieros reales)                  │
│                                                                │
│  Mitigations to fold into the spec:                           │
│    1. Reconfirmación de R1 (sin auth, extendido a la UI)       │
│    2. Sin dangerouslySetInnerHTML en el renderizado de         │
│       nombres (Block 3)                                        │
│    3. CLIENTES_PLANES_SIZE fijo, nunca input de usuario         │
│       (Block 1)                                                 │
│                                                                │
│  ─────────────────────────────────────────────────────         │
│  Risks: C:0 H:0 M:0 L:0 + 1 aceptado (R1, heredado y           │
│  extendido) + 0 riesgos nuevos con mitigación técnica pendiente │
│  Report: docs/daw/security/threat-FEAT-011.md                  │
└─────────────────────────────────────────────────────────┘
```
