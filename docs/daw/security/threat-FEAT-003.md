# Threat Model FEAT-003: Frontend — vista de historial de pagos del socio

| Field | Value |
|-------|-------|
| Ticket | FEAT-003 |
| Date | 2026-08-12 |
| Scope | Bloques 1–3 del plan: middleware CORS (backend), bootstrap del frontend, feature de historial de pagos |

## Componentes y superficies de ataque

| Componente | Superficie |
|---|---|
| `backend/internal/middleware/cors.go` (nuevo) | Header `Origin` de cada request cross-origin — decide si el navegador puede leer la respuesta |
| `frontend/src/features/historial-pagos/api/pagos.ts` (nuevo) | Entrada de usuario (código de acceso tipeado en `BuscadorSocio`) que se incorpora a la URL del fetch |
| `frontend/src/features/historial-pagos/components/*` (nuevos) | Renderizado de datos financieros devueltos por la API y de mensajes de error |
| Vite dev server (`frontend/vite.config.ts`) | Puerto de desarrollo expuesto en el host |
| `frontend/package.json` y lockfile | Cadena de suministro de dependencias npm nuevas |

## Límites de confianza (trust boundaries)

- **TB1 — Cliente → API (heredado de FEAT-001):** sin cambios; sigue vigente el análisis de
  `threat-FEAT-001.md`.
- **TB2 — NUEVO: Origen del navegador (frontend, `http://localhost:3000`) → API (origen cruzado):**
  mediado por el nuevo middleware CORS. Antes de este ticket, cualquier consumidor de la API era un
  cliente HTTP directo (curl, Postman); ahora un navegador ejecutando JS de un origen distinto puede
  leer la respuesta si CORS lo permite.
- **TB3 — API → PostgreSQL (heredado):** sin cambios.
- **TB4 — NUEVO: Persona que opera el formulario → `api/pagos.ts`:** el código de acceso tipeado es
  entrada no confiable hasta que se incorpora, codificada, a la URL de la request.

## Análisis STRIDE

### `backend/internal/middleware/cors.go`

| STRIDE | Evaluación |
|---|---|
| Spoofing | El header `Origin` lo controla el cliente y no está criptográficamente verificado — CORS restringe el comportamiento de un *navegador*, no el de un script/curl. Riesgo: tratar el allowlist de CORS como si fuera control de acceso. |
| Tampering | No aplica — el middleware no modifica el payload de la respuesta. |
| Repudiation | Sin cambios — el `RequestLog` existente (FEAT-001) ya cubre el logging de cada request, incluidas las preflight `OPTIONS`. |
| Information Disclosure | **Riesgo si se implementa mal:** reflejar el `Origin` recibido en vez de comparar contra una allowlist fija habilita que cualquier sitio lea la respuesta desde el navegador de quien sea que lo visite. Hoy no hay cookies/sesión que robar, pero es el patrón que, combinado con auth futura, se vuelve crítico. |
| Denial of Service | Overhead despreciable de manejar `OPTIONS` preflight. |
| Elevation of Privilege | No aplica — sin niveles de privilegio. |

### `frontend/src/features/historial-pagos/api/pagos.ts` + componentes

| STRIDE | Evaluación |
|---|---|
| Spoofing | No aplica — el frontend no reclama ninguna identidad nueva; el modelo de "identidad" sigue siendo el `codigo_acceso`, igual que en FEAT-001. |
| Tampering | El código de acceso tipeado por el admin se incorpora a la URL del fetch — si no se codifica (`encodeURIComponent`), puede producir URLs malformadas o, en el peor caso, manipular el path de la request. |
| Repudiation | No aplica — sin nuevo logging server-side requerido (FEAT-001 ya loguea cada request al endpoint). |
| Information Disclosure | **Escalación del riesgo ya aceptado en FEAT-001 (R1):** este ticket no agrega una vulnerabilidad técnica nueva — reutiliza el mismo endpoint, sin auth — pero baja la barrera de explotación: antes hacía falta armar una request HTTP a mano, ahora es un formulario point-and-click. Ver "Riesgos aceptados" abajo. |
| Denial of Service | Sin cambios — el rate limiting de FEAT-001 ya cubre el endpoint, independientemente de si la request viene de un script o de este frontend. |
| Elevation of Privilege | No aplica. |

### Vite dev server / bootstrap del frontend

| STRIDE | Evaluación |
|---|---|
| Information Disclosure | Si el dev server se levanta con `--host` (bind a `0.0.0.0` en vez del default `localhost`), cualquier dispositivo en la misma LAN accede a una UI funcional para consultar historiales de pago de cualquier socio cuyo código conozca — mismo patrón que R6 de `threat-FEAT-001.md` (Postgres bindeado a `0.0.0.0`). |
| Tampering (supply chain) | Dependencias npm nuevas (Vite, React, Vitest, RTL, ESLint, Prettier) — riesgo genérico de cadena de suministro si no se fija versión exacta vía lockfile. |

## Clasificación de datos sensibles (F-TM-05)

Sin cambios respecto a `threat-FEAT-001.md` — este ticket no expone ningún campo nuevo, solo
renderiza lo que la API ya devuelve:

| Dato | Clasificación |
|---|---|
| `pagos.monto`, `pagos.fecha_pago`, `pagos.metodo_pago`, `pagos.fecha_vencimiento` | Financiero (heredado) |
| `codigo_acceso` (tipeado por el admin en el formulario) | Cuasi-credencial (heredado de FEAT-001) — en este ticket vive además, brevemente, en el estado de un componente React (memoria del navegador), nunca persistido (sin `localStorage`/cookies) |

## Riesgos

| # | Riesgo | STRIDE | Likelihood | Impact | Mitigación |
|---|---|---|---|---|---|
| R1 | CORS mal configurado (reflejar `Origin` en vez de comparar contra allowlist fija, o setear `Access-Control-Allow-Credentials` sin acotar orígenes) | Information Disclosure | Baja (evitable por diseño) | Media | 🟢 Middleware compara el `Origin` recibido contra `CORS_ALLOWED_ORIGINS` (allowlist exacta, sin regex/wildcard); nunca `Access-Control-Allow-Credentials: true`; nunca `AllowOrigins: "*"` (Block 1). Verificado en CODE por SAST y por el arch-auditor. |
| R2 | Dev server de Vite expuesto a la LAN (`--host`/bind a `0.0.0.0`) | Information Disclosure | Baja (requiere flag explícito) | Media | 🟢 `vite.config.ts` sin `server.host` seteado (default `localhost`); `npm run dev` sin `--host` (Block 2). |
| R3 | Código de acceso no codificado al construir la URL del fetch | Tampering | Baja | Baja | 🟢 `encodeURIComponent(codigoAcceso)` en `api/pagos.ts` antes de interpolar en la URL (Block 3). |
| R4 | XSS por renderizado sin escapar de datos de la API o de mensajes de error | Tampering, Information Disclosure | Baja (React escapa por defecto) | Media (si ocurriera) | 🟢 Prohibición explícita de `dangerouslySetInnerHTML` en todos los componentes de `historial-pagos/` — toda data se renderiza como texto JSX (Block 3). |
| R5 | Cadena de suministro: dependencias npm nuevas sin versión fijada | Tampering | Baja | Media | 🟢 `package-lock.json` committeado (versiones exactas); solo las dependencias declaradas en `AGENTS.md` → Stack, sin paquetes adicionales no justificados (Block 2). |
| R6 (escalación de R1 de FEAT-001) | La UI de este ticket baja la barrera de explotación del riesgo ya aceptado "sin auth, código de 6 caracteres expone el historial financiero" | Spoofing, Information Disclosure | Media (sin cambios respecto a FEAT-001 — sigue gateado por el rate limiting existente) | Alta (sin cambios) | 🟡 **Riesgo aceptado** — ver abajo, extiende el Riesgo aceptado 1 de `threat-FEAT-001.md`. |

## Riesgos aceptados (F-TM-04)

### Riesgo aceptado 1 — R6: extensión del Riesgo aceptado 1 de FEAT-001 a este frontend

- **Quién lo acepta:** el usuario del proyecto (dueño del producto), confirmado explícitamente
  durante DEFINE de FEAT-003 (decisión de que el admin ingrese el `codigo_acceso` a mano, sin
  selector de clientes) y re-confirmado en esta fase de threat modeling.
- **Justificación:** este ticket no introduce una vulnerabilidad técnica nueva — reutiliza el mismo
  endpoint de FEAT-001, sin cambiar su modelo de autenticación. La UI hace más cómodo explotar un
  riesgo que ya estaba formalmente aceptado (ver `threat-FEAT-001.md`, Riesgo aceptado 1); el rate
  limiting de FEAT-001 sigue aplicando sin cambios, independientemente de si la request se origina
  en un script o en este frontend.
- **Condiciones de revisión:** las mismas que el Riesgo aceptado 1 de FEAT-001 — reevaluar
  obligatoriamente antes de: (a) desplegar el sistema fuera de un entorno de desarrollo/demo
  controlado, o (b) cargar datos financieros reales de socios. Se resuelve implementando
  autenticación.

### Riesgo aceptado 2 — extensión del Riesgo aceptado 2 de FEAT-001 (sin cifrado en tránsito) al nuevo salto frontend↔backend

- **Quién lo acepta:** el usuario del proyecto, confirmado explícitamente en esta fase.
- **Justificación:** en desarrollo, tanto el frontend (`http://localhost:3000`) como el backend
  corren sin TLS. Es el mismo entorno local sin datos reales de socios que ya justificó el Riesgo
  aceptado 2 de `threat-FEAT-001.md` para el salto app↔Postgres; el nuevo salto navegador↔API
  comparte el mismo contexto y la misma justificación.
- **Condiciones de revisión:** obligatorio antes de cualquier despliegue más allá de `docker
  compose`/`npm run dev` local — en ese momento, tanto el frontend como la API deben servirse sobre
  HTTPS.

## Mitigaciones a incorporar al spec

1. Middleware CORS con comparación exacta contra `CORS_ALLOWED_ORIGINS` (allowlist, sin
   regex/wildcard), nunca `AllowOrigins: "*"`, nunca `Access-Control-Allow-Credentials: true`
   (Block 1).
2. `vite.config.ts` sin `server.host` (default `localhost`); script `dev` sin `--host` (Block 2).
3. `package-lock.json` committeado; sin dependencias fuera de las declaradas en `AGENTS.md` → Stack
   (Block 2).
4. `encodeURIComponent(codigoAcceso)` en `api/pagos.ts` antes de construir la URL (Block 3).
5. Prohibición explícita de `dangerouslySetInnerHTML` en todos los componentes de
   `historial-pagos/` (Block 3).
6. Reconfirmación explícita de los 2 riesgos aceptados de FEAT-001, extendidos a la superficie
   nueva de este ticket (documentado arriba, sin acción de código adicional).

## Resumen

Risks: C:0 H:0 M:1 (R6, formalmente aceptado — no bloquea) L:5 (R1, R2, R3, R4, R5 — todos con
mitigación de diseño incorporada al spec). Ningún riesgo CRÍTICO o ALTO sin mitigar; el gate no
queda bloqueado.

Report: `docs/daw/security/threat-FEAT-003.md`
