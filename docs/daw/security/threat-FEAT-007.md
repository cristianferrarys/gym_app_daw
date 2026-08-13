# Threat Model FEAT-007: Frontend — CRUD de clientes

| Field | Value |
|-------|-------|
| Ticket | FEAT-007 |
| Date | 2026-08-13 |
| Scope | Bloques 1–4 de `spec-FEAT-007.md`: api/hook de clientes, formulario de alta + paginación, tabla con edición/cambio de estado inline, tabs en `App.tsx` |

## Componentes y superficies de ataque

| Componente | Superficie |
|---|---|
| `frontend/src/features/clientes/api/clientes.ts` (nuevo) | Construye URLs con el `id` de un `Cliente` (viene de la API, no tipeado por el usuario) para `PUT`/`PATCH`; envía a la API los datos que el admin tipeó en el formulario/fila |
| `frontend/src/features/clientes/components/FormularioAltaCliente.tsx` (nuevo) | Entrada de usuario directa: `nombre`, `email`, `telefono` de un cliente nuevo |
| `frontend/src/features/clientes/components/FilaCliente.tsx` (nuevo) | Entrada de usuario directa en modo edición (mismos 3 campos) + un `<select>` que dispara un cambio de `estado` con efecto inmediato, sin paso de confirmación |
| `frontend/src/features/clientes/components/*` (renderizado) | Muestra en pantalla los datos de clientes que la API devuelve, incluida PII (nombre, email, teléfono) y el `codigo_acceso` |
| `frontend/src/App.tsx` (modificado) | Agrega estado de tabs — no acepta input de usuario más allá de dos botones fijos |

## Límites de confianza (trust boundaries)

- **TB1 — Navegador (quien opera la UI) → API (heredado de FEAT-001/003/006):** sin cambios de
  fondo. Sigue sin autenticación — cualquiera que llegue a la UI puede ejecutar cualquier operación
  del CRUD.
- **TB2 — Persona que opera el formulario/fila → `api/clientes.ts`:** los tres campos de texto
  (`nombre`, `email`, `telefono`) son entrada no confiable hasta que se envían al backend, igual que
  el `codigo_acceso` tipeado en `threat-FEAT-003.md` (TB4). A diferencia de ese caso, el `id` que va
  en la URL de `PUT`/`PATCH` **no** lo tipea el usuario — viene del campo `id` del `Cliente` que la
  propia API devolvió en el `GET` previo, así que su superficie de manipulación directa es menor.

## Análisis STRIDE

### `api/clientes.ts` + componentes de escritura (`FormularioAltaCliente`, `FilaCliente` en modo edición)

| STRIDE | Evaluación |
|---|---|
| Spoofing | No aplica — sin identidad que impersonar; sigue sin auth, igual que FEAT-006. |
| Tampering | El `id` usado en `PUT`/`PATCH` se codifica con `encodeURIComponent` igual que en `pagos.ts` (defensa en profundidad, aunque el `id` no es texto libre tipeado por el usuario en este flujo). Los tres campos de texto se envían tal cual el backend los valida (`binding` de Gin) — el frontend no puede introducir un dato que el backend acepte sin validar, solo puede intentarlo. |
| Repudiation | Sin cambios respecto a FEAT-006: `middleware.RequestLog()` sigue registrando cada request, sin atribución a un actor (no hay auth). Este ticket no agrega ni quita nada acá. |
| Information Disclosure | **Materializa, con un formulario point-and-click, la misma superficie de escritura que ya existía en la API de FEAT-006** (crear/editar/cambiar estado) — antes requería armar la request a mano. Ver "Riesgos aceptados" abajo. |
| Denial of Service | Sin amplificación nueva — cada acción del admin dispara como máximo una request; el rate limiting heredado de FEAT-001/006 sigue aplicando sobre `/api/v1`. |
| Elevation of Privilege | No aplica — no hay niveles de privilegio en este proyecto. |

### Componentes de lectura (`TablaClientes`, `FilaCliente` en modo lectura, `ClientesView`)

| STRIDE | Evaluación |
|---|---|
| Information Disclosure | Muestra PII (`nombre`, `email`, `telefono`) y el `codigo_acceso` de **todos** los clientes en pantalla, paginados — mismo dato que `GET /clientes` ya expone desde FEAT-006 (R-01 de `threat-FEAT-006.md`), ahora renderizado en una tabla en vez de una respuesta JSON cruda. Baja aún más la barrera de explotación (no hace falta ni `curl`, alcanza con abrir la pantalla) — extensión directa de R-01. |
| Tampering | Todo el contenido se renderiza como texto JSX — **prohibido `dangerouslySetInnerHTML`** en todos los componentes nuevos (mismo patrón que `historial-pagos/`, reafirmado en R4 de `threat-FEAT-003.md`), evita que un `nombre`/`email` malicioso guardado por otra vía (ej. directamente contra la API) se ejecute como script al listarlo acá. |
| Denial of Service | El tamaño de página fijo (`size=20`, `PAGE_SIZE`) evita que el frontend le pida al backend páginas arbitrariamente grandes. |

### `App.tsx` (tabs)

| STRIDE | Evaluación |
|---|---|
| Tampering (cadena de suministro) | Ninguna dependencia nueva — decisión de diseño explícita de PLAN (tabs con estado local, sin `react-router`). Sin superficie de cadena de suministro adicional a la ya aceptada en FEAT-003 (R5). |
| Information Disclosure | Ninguna — el cambio de tab no expone nada que la vista activa no expusiera ya. |

## Clasificación de datos sensibles (F-TM-05)

Sin datos nuevos respecto a lo que `GET /clientes` de FEAT-006 ya devuelve — este ticket solo los
renderiza y permite editarlos:

| Dato | Clasificación |
|---|---|
| `nombre`, `email`, `telefono` | PII (heredado de `threat-FEAT-006.md`) |
| `codigo_acceso` | Cuasi-credencial (heredado de `threat-FEAT-001.md`/`FEAT-006.md`) — ahora también editable indirectamente en el sentido de que un alta le asigna uno nuevo, aunque el valor en sí no es editable desde esta UI |
| `estado` | Dato operativo, no sensible por sí solo, pero su integridad importa (afecta si un socio puede hacer check-in cuando FEAT-012 lo implemente) |

## Riesgos identificados

| # | Riesgo | STRIDE | Likelihood | Impact | Mitigación |
|---|---|---|---|---|---|
| R1 (extiende R-01/R-02 de FEAT-006) | Sin autenticación, esta UI permite a cualquiera que la abra leer PII de todos los clientes paginados, crear clientes falsos, editar los datos de un cliente real o cambiarle el `estado` — con un formulario, sin necesidad de conocer la API. | Information Disclosure, Tampering | Alta (sin auth, UI trivialmente descubrible) | Media (PII + integridad de datos, no credenciales/financiero) | 🟡 **Riesgo aceptado** — ver abajo, extiende el riesgo aceptado de `threat-FEAT-006.md` (que a su vez extiende el de FEAT-001) a esta superficie de UI. |
| R2 | `id` sin codificar al construir la URL de `PUT`/`PATCH` | Tampering | Baja (el `id` viene de la API, no de texto libre tipeado) | Baja | 🟢 `encodeURIComponent(id)` en las cuatro funciones de `api/clientes.ts` (Block 1), defensa en profundidad aunque el origen del dato ya es de menor riesgo que `codigo_acceso` en `pagos.ts`. |
| R3 | XSS por renderizado sin escapar de `nombre`/`email`/`telefono`/mensajes de error | Tampering, Information Disclosure | Baja (React escapa por defecto) | Media (si ocurriera) | 🟢 Prohibición explícita de `dangerouslySetInnerHTML` en todos los componentes de `clientes/` — toda data se renderiza como texto JSX (Blocks 2 y 3). |
| R4 | Cambio de `estado` vía `<select>` sin paso de confirmación — un click accidental cambia el estado real de un cliente de inmediato | Tampering (por el propio actor autorizado, no un atacante) | Media | Baja (reversible con otro click; no hay auditoría de quién lo hizo, pero eso ya es R1) | 🟢 No es un riesgo de seguridad per se (mismo actor sin niveles de privilegio) — se documenta como nota de diseño, no como mitigación de seguridad: el `<select>` siempre refleja `cliente.estado` real (controlado, no optimista), así un error se corrige con el mismo mecanismo. |

## Riesgos aceptados (F-TM-04)

### Riesgo aceptado — R1: extensión del riesgo aceptado de `threat-FEAT-006.md` (sin autenticación) a la UI de administración

- **Quién lo acepta:** el usuario del proyecto (dueño del producto) — la misma decisión ya
  confirmada en `threat-FEAT-001.md`, reconfirmada en `threat-FEAT-003.md` y en
  `threat-FEAT-006.md`, y reconfirmada una vez más en esta fase para FEAT-007.
  Confirmado explícitamente por el usuario al aprobar este spec.
- **Justificación:** este ticket no introduce una vulnerabilidad técnica nueva — consume el mismo
  CRUD sin autenticación que FEAT-006 ya expuso y que el PRD maestro acepta explícitamente como
  fuera de alcance para esta versión (`docs/daw/prd/PRD.md`, "Riesgos y Dependencias"). Construir
  autenticación para poder dar de alta clientes desde una UI sería alcance no aprobado para este
  ticket. RF-05 a RF-09 ya asumen que una futura implementación de auth respetará los permisos por
  rol.
- **Condiciones de revisión:** idénticas a las ya fijadas — reevaluar obligatoriamente antes de:
  (a) desplegar el sistema fuera de un entorno de desarrollo/demo controlado, o (b) cargar datos
  reales de socios. Este ticket no cambia esa condición, solo la hereda una vez más.

## Mitigaciones a incorporar al spec

1. `encodeURIComponent(id)` en las cuatro funciones de `api/clientes.ts` (Block 1) — R2.
2. Prohibición explícita de `dangerouslySetInnerHTML` en todos los componentes de `clientes/`
   (Blocks 2 y 3) — R3.
3. El `<select>` de estado en `FilaCliente` es siempre controlado por `cliente.estado` (nunca un
   estado local optimista) — así un cambio accidental o un error de red deja la UI consistente con
   el backend, no con lo que el click intentó (Block 3) — R4.
4. Sin dependencias nuevas (`react-router` u otra) — decisión ya tomada en PLAN, sin superficie de
   cadena de suministro adicional (Block 4).
5. Reconfirmación explícita del riesgo aceptado de FEAT-001/003/006, extendido a esta UI
   (documentado arriba, sin acción de código adicional).

## Resultado

```
┌─────────────────────────────────────────────────────────┐
│  /daw-threat-modeling — PASSED                            │
├─────────────────────────────────────────────────────────┤
│  Attack surfaces identified: 5 (api client, formulario de  │
│    alta, fila editable, tabla de lectura, tabs)             │
│  Trust boundaries declared: 2                                │
│                                                              │
│  Risks:                                                      │
│    🟡 R1: sin autenticación — ACEPTADO (extiende el riesgo   │
│       aceptado de FEAT-001/003/006, mismas 3 condiciones     │
│       F-TM-04)                                                │
│    🟢 R2: id sin codificar en URL — mitigado                  │
│       (encodeURIComponent, Block 1)                            │
│    🟢 R3: XSS por renderizado sin escapar — mitigado           │
│       (prohibición de dangerouslySetInnerHTML, Blocks 2-3)     │
│    🟢 R4: cambio de estado sin confirmación — mitigado por     │
│       diseño (select siempre controlado por el estado real)    │
│                                                                │
│  Mitigations to fold into the spec:                           │
│    1. encodeURIComponent(id) en api/clientes.ts (Block 1)      │
│    2. Sin dangerouslySetInnerHTML en clientes/ (Blocks 2-3)    │
│    3. <select> de estado siempre controlado por cliente.estado │
│       (Block 3)                                                 │
│    4. Sin dependencias nuevas — tabs con estado local (Block 4)│
│                                                                │
│  ─────────────────────────────────────────────────────         │
│  Risks: C:0 H:0 M:0 L:3 (R2, R3, R4) + 1 aceptado (R1,          │
│  heredado de FEAT-001/003/006)                                  │
│  Report: docs/daw/security/threat-FEAT-007.md                   │
└─────────────────────────────────────────────────────────┘
```
