# Threat Model FEAT-009: Frontend — CRUD de planes de membresía

| Field | Value |
|-------|-------|
| Ticket | FEAT-009 |
| Date | 2026-08-23 |
| Scope | Bloques 1–4 del plan aprobado en PLAN: `api/planes.ts` + `usePlanes.ts`, `FormularioPlan.tsx`, `FilaPlan.tsx`/`TablaPlanes.tsx`/`PlanesView.tsx`, extensión del tab switcher en `App.tsx` |

## Componentes y superficies de ataque

| Componente | Superficie |
|---|---|
| `frontend/src/features/planes/api/planes.ts` (nuevo) | Construye URLs con el `id` (numérico) de un `Plan` para `PUT`/`DELETE`; envía a la API los datos que el admin tipeó en el formulario/fila |
| `frontend/src/features/planes/components/FormularioPlan.tsx` (nuevo) | Entrada de usuario directa: `nombre`, `precio`, `duracion_dias` de un plan nuevo |
| `frontend/src/features/planes/components/FilaPlan.tsx` (nuevo) | Entrada de usuario directa en modo edición (mismos 3 campos) + acción "eliminar" que dispara `DELETE`, con `window.confirm()` previo |
| `frontend/src/features/planes/components/TablaPlanes.tsx`, `PlanesView.tsx` (renderizado) | Muestra en pantalla los datos de **todos** los planes que la API devuelve (`nombre`, `precio`, `duracion_dias`) |
| `frontend/src/App.tsx` (modificado) | Extiende el estado de tabs a 3 valores — no acepta input de usuario más allá de un tercer botón fijo |

## Límites de confianza (trust boundaries)

- **TB1 — Navegador (quien opera la UI) → API (heredado de FEAT-001/006/007/008):** sin cambios de
  fondo. Sigue sin autenticación — cualquiera que llegue a la UI puede ejecutar cualquier operación
  del CRUD de planes.
- **TB2 — Persona que opera el formulario/fila → `api/planes.ts`:** los tres campos (`nombre`,
  `precio`, `duracion_dias`) son entrada no confiable hasta que se envían al backend, igual que en
  `threat-FEAT-007.md` (TB2). El `id` que va en la URL de `PUT`/`DELETE` **no** lo tipea el usuario —
  viene del campo `id` del `Plan` que la propia API devolvió en el `GET` previo, así que su
  superficie de manipulación directa es menor.

## Análisis STRIDE

### `api/planes.ts` + componentes de escritura (`FormularioPlan`, `FilaPlan` en modo edición)

| STRIDE | Evaluación |
|---|---|
| Spoofing | No aplica — sin identidad que impersonar; sigue sin auth, igual que FEAT-008. |
| Tampering | El `id` usado en `PUT`/`DELETE` se codifica con `encodeURIComponent` (NFR-04 del PRD, igual que en `clientes.ts`/`pagos.ts`) — defensa en profundidad, aunque el `id` no es texto libre tipeado por el usuario en este flujo. `precio`/`duracion_dias` se envían tal cual el backend los valida (`binding:"gt=0"` + `CHECK` en DB, confirmados en `threat-FEAT-008.md` R-02/R-04) — el frontend no puede introducir un dato que el backend acepte sin validar, solo puede intentarlo. |
| Repudiation | Sin cambios respecto a FEAT-008: `middleware.RequestLog()` sigue registrando cada request, sin atribución a un actor (no hay auth). Este ticket no agrega ni quita nada acá. |
| Information Disclosure | **Materializa, con un formulario point-and-click, la misma superficie de escritura que ya existía en la API de FEAT-008** (crear/editar planes, R-02 de `threat-FEAT-008.md`) — antes requería armar la request a mano. Ver "Riesgos aceptados" abajo. |
| Denial of Service | Sin amplificación nueva — cada acción del admin dispara como máximo una request; el rate limiting heredado de FEAT-001/006/008 sigue aplicando sobre `/api/v1`. |
| Elevation of Privilege | No aplica — no hay niveles de privilegio en este proyecto. |

### `FilaPlan` — acción de eliminar (`DELETE`)

| STRIDE | Evaluación |
|---|---|
| Tampering (integridad referencial) | `DELETE /planes/:id` no valida si el plan tiene pagos asociados — riesgo ya identificado y **aceptado** a nivel backend en R-05 de `threat-FEAT-008.md` (sin FK `pagos.plan_id → planes.id` porque los pagos admin, RF-15..17, todavía no existen). Este ticket materializa ese mismo riesgo con un botón en la UI en vez de un `curl DELETE` manual — extiende R-05, no lo agrava técnicamente. |
| Tampering (por el propio actor autorizado) | Un click accidental en "eliminar" ejecutaría el borrado de inmediato si no hubiera paso intermedio. |

### Componentes de lectura (`TablaPlanes`, `PlanesView`)

| STRIDE | Evaluación |
|---|---|
| Information Disclosure | Muestra `nombre`, `precio` y `duracion_dias` de **todos** los planes en pantalla, sin paginación — mismo dato que `GET /planes` ya expone desde FEAT-008 (R-01 de `threat-FEAT-008.md`), ahora renderizado en una tabla en vez de una respuesta JSON cruda. Baja aún más la barrera de explotación (no hace falta ni `curl`) — extensión directa de R-01. Impacto igual de bajo: dato de negocio (estrategia de precios), no PII ni credencial. |
| Tampering | Todo el contenido se renderiza como texto JSX — **prohibido `dangerouslySetInnerHTML`** en todos los componentes nuevos (mismo patrón reafirmado en `threat-FEAT-007.md` R3), evita que un `nombre` malicioso guardado por otra vía (ej. directamente contra la API) se ejecute como script al listarlo acá. |
| Denial of Service | Sin paginación (FR-02, decisión ya tomada en el PRD porque el backend tampoco la implementa — NFR-04 de `threat-FEAT-008.md` asume volumen bajo de planes). No introduce una superficie nueva de DoS respecto al propio endpoint. |

### `App.tsx` (extensión de tabs)

| STRIDE | Evaluación |
|---|---|
| Tampering (cadena de suministro) | Ninguna dependencia nueva — decisión de diseño explícita de PLAN (extender el `union type` de tabs existente, sin `react-router`). Sin superficie de cadena de suministro adicional a la ya aceptada en FEAT-003/FEAT-007. |
| Information Disclosure | Ninguna — el nuevo tab no expone nada que la vista de planes no expusiera ya por sí sola. |

## Clasificación de datos sensibles (F-TM-05)

Sin datos nuevos respecto a lo que `GET /planes` de FEAT-008 ya devuelve — este ticket solo los
renderiza y permite crearlos/editarlos/eliminarlos:

| Dato | Clasificación |
|---|---|
| `nombre`, `precio`, `duracion_dias` | Dato de negocio (estrategia de precios del gimnasio), no PII ni credencial — heredado de `threat-FEAT-008.md` |
| `id` de plan | No sensible — numérico, generado por la DB, sin valor de identidad personal |

No hay cifrado en tránsito/reposo en este entorno de desarrollo (Docker Compose local) — mismo
riesgo aceptado heredado sin cambios, de impacto menor acá por no involucrar PII.

## Riesgos identificados

| # | Riesgo | STRIDE | Likelihood | Impact | Mitigación |
|---|---|---|---|---|---|
| R1 (extiende R-01/R-02/R-03 de FEAT-008 y R1 de FEAT-007) | Sin autenticación, esta UI permite a cualquiera que la abra leer, crear, editar o eliminar planes de membresía — con un formulario y una tabla, sin necesidad de conocer la API. | Information Disclosure, Tampering | Alta (sin auth, UI trivialmente descubrible) | Baja (dato de negocio, no PII ni credenciales) | 🟡 **Riesgo aceptado** — ver abajo, extiende el riesgo aceptado de `threat-FEAT-001/006/007/008.md` a esta superficie de UI. |
| R2 | `id` sin codificar al construir la URL de `PUT`/`DELETE` | Tampering | Baja (el `id` viene de la API, no de texto libre tipeado) | Baja | 🟢 `encodeURIComponent(id)` en las cuatro funciones de `api/planes.ts` (Block 1). |
| R3 | XSS por renderizado sin escapar de `nombre`/mensajes de error | Tampering, Information Disclosure | Baja (React escapa por defecto) | Media (si ocurriera) | 🟢 Prohibición explícita de `dangerouslySetInnerHTML` en todos los componentes de `planes/` — toda data se renderiza como texto JSX (Blocks 2 y 3). |
| R4 (extiende R-05 de FEAT-008) | Eliminar un plan sin verificar si tiene pagos asociados — sin FK `pagos.plan_id → planes.id`. | Tampering (integridad referencial) | Baja hoy (RF-15/16/17 — pagos admin — todavía no implementados) | Baja hoy / Media si se implementa pagos admin sin FK primero | 🟡 **Riesgo aceptado** — ver abajo, hereda sin cambios el riesgo aceptado de `threat-FEAT-008.md`. |
| R5 (nuevo, propio de este ticket) | Borrado accidental por click sin querer sobre "eliminar" en `FilaPlan` | Tampering (por el propio actor autorizado, no un atacante) | Media | Baja (no hay recuperación automática: recrear el plan generaría un `id` nuevo) | 🟢 `window.confirm(...)` bloqueante antes de emitir el `DELETE` (Block 3, satisface también AC-08 del PRD) — decisión de diseño validada en PLAN: no hay precedente de confirmación en el repo, y el nativo del navegador no agrega dependencias (NFR-05). |

## Riesgos aceptados (F-TM-04)

### Riesgo aceptado — R1: extensión del riesgo aceptado de `threat-FEAT-001/006/007/008.md` (sin autenticación) a la UI de administración de planes

- **Quién lo acepta:** el usuario del proyecto (dueño del producto) — la misma decisión ya
  confirmada en `threat-FEAT-001.md`, reconfirmada en `threat-FEAT-006/007/008.md`, y reconfirmada
  una vez más en esta fase para FEAT-009. Confirmado explícitamente por el usuario al aprobar este
  spec.
- **Justificación:** este ticket no introduce una vulnerabilidad técnica nueva — consume el mismo
  CRUD sin autenticación que FEAT-008 ya expuso y que el PRD maestro acepta explícitamente como
  fuera de alcance para esta versión (`docs/daw/prd/PRD.md`, "Riesgos y Dependencias").
- **Condiciones de revisión:** idénticas a las ya fijadas — reevaluar obligatoriamente antes de:
  (a) desplegar el sistema fuera de un entorno de desarrollo/demo controlado, o (b) cargar datos
  reales del gimnasio. Este ticket no cambia esa condición, solo la hereda una vez más.

### Riesgo aceptado — R4: extensión del riesgo aceptado R-05 de `threat-FEAT-008.md` (DELETE sin integridad referencial)

- **Quién lo acepta:** el usuario del proyecto (dueño del producto), ya confirmado al aprobar el PRD
  y el threat model de FEAT-008.
- **Justificación:** agregar la FK `pagos.plan_id → planes.id` (o una validación equivalente) es
  alcance del futuro ticket de pagos admin (RF-15..17), no de este. Este ticket solo expone en UI
  una operación que el backend ya permite sin esa protección.
- **Condiciones de revisión:** idénticas a las ya fijadas en FEAT-008 — obligatorio antes de
  implementar pagos admin (RF-15 a RF-17).

## Mitigaciones a incorporar al spec

1. `encodeURIComponent(id)` en las cuatro funciones de `api/planes.ts` (Block 1) — R2.
2. Prohibición explícita de `dangerouslySetInnerHTML` en todos los componentes de `planes/`
   (Blocks 2 y 3) — R3.
3. `window.confirm(...)` bloqueante antes de emitir el `DELETE` en `FilaPlan` (Block 3) — R5 y
   AC-08 del PRD.
4. Sin dependencias nuevas (`react-router` u otra) — decisión ya tomada en PLAN (Block 4).
5. Reconfirmación explícita de los riesgos aceptados R1 (sin auth, heredado de
   FEAT-001/006/007/008) y R4 (DELETE sin integridad referencial, heredado de FEAT-008), sin acción
   de código adicional.

## Resultado

```
┌─────────────────────────────────────────────────────────┐
│  /daw-threat-modeling — PASSED                            │
├─────────────────────────────────────────────────────────┤
│  Attack surfaces identified: 5 (api client, formulario de  │
│    alta, fila editable con delete, tabla de lectura, tabs)  │
│  Trust boundaries declared: 2                                │
│                                                              │
│  Risks:                                                      │
│    🟡 R1: sin autenticación — ACEPTADO (extiende el riesgo   │
│       aceptado de FEAT-001/006/007/008, mismas 3 condiciones │
│       F-TM-04)                                                │
│    🟡 R4: DELETE sin integridad referencial — ACEPTADO        │
│       (extiende R-05 de FEAT-008, misma condición de revisión)│
│    🟢 R2: id sin codificar en URL — mitigado                  │
│       (encodeURIComponent, Block 1)                            │
│    🟢 R3: XSS por renderizado sin escapar — mitigado           │
│       (prohibición de dangerouslySetInnerHTML, Blocks 2-3)     │
│    🟢 R5: borrado accidental — mitigado (window.confirm()      │
│       bloqueante, Block 3, cubre también AC-08)                │
│                                                                │
│  Mitigations to fold into the spec:                           │
│    1. encodeURIComponent(id) en api/planes.ts (Block 1)        │
│    2. Sin dangerouslySetInnerHTML en planes/ (Blocks 2-3)      │
│    3. window.confirm() bloqueante antes del DELETE (Block 3)   │
│    4. Sin dependencias nuevas — tabs con estado local (Block 4)│
│                                                                │
│  ─────────────────────────────────────────────────────         │
│  Risks: C:0 H:0 M:0 L:2 (R2, R3) + 2 aceptados (R1 heredado,    │
│  R4 heredado de FEAT-008) + 1 mitigado por diseño (R5)          │
│  Report: docs/daw/security/threat-FEAT-009.md                   │
└─────────────────────────────────────────────────────────┘
```
