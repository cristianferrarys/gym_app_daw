# AGENTS.md — project context

---

## Language

**Always respond in the language the user writes in.** Write every artifact you produce — PRDs,
specs, ADRs, reports, commit messages, status lines — in that same language, regardless of the
language these instructions are written in.

If this project has a fixed working language, state it here and use it instead:

> Working language: `Spanish — write all artifacts in Spanish`

---

## What this project is

GymApp: sistema de gestión para un gimnasio pequeño o mediano. Controla el acceso
de los socios validando que estén al día con su cuota, da al administrador un
dashboard financiero en tiempo real (ingresos, socios por estado, accesos del
día) y gestiona planes, pagos, ejercicios y rutinas de entrenamiento por socio.

**Reference PRD:** `docs/daw/prd/PRD.md`

---

## Stack

**This is the only place the stack lives.** DAW reads it from here and generates no derived file.
Fill it in even if the repo is empty: without a stack there is nothing to plan or implement against.

If the repo already has code and this section is empty, DAW will detect the stack from your config
files and **propose the text for you to paste here**. You always confirm it.

| Field | Value |
|-------|-------|
| Language | Go 1.21+ (backend) · TypeScript (frontend) |
| Runtime | Go 1.21+ · Node.js 18+ |
| Framework | Gin (backend) · React + Vite (frontend) |
| Database | PostgreSQL 16 (Alpine), vía Docker Compose |
| Test runner | Go: `go test -p 1 ./...` + testify · Frontend: Vitest + React Testing Library |
| Linter / formatter | Go: `gofmt` + golangci-lint · Frontend: ESLint + Prettier |
| Typecheck (frontend) | `tsc -b --noEmit` |
| Package manager | Go modules (backend) · npm (frontend) |

---

> ⚠️ **Por qué `-p 1` en el backend:** varios paquetes de test (`internal/repository`,
> `internal/handlers`) corren integración contra el mismo Postgres dockerizado y escriben sobre la
> tabla `clientes` (desde FEAT-006). El paralelismo default de `go test ./...` corre esos paquetes
> como binarios separados al mismo tiempo, lo que hace flaky cualquier aserción de conteo (`total: N`)
> — se ve un total mayor al esperado porque cuenta filas que el otro paquete todavía no limpió.
> `-p 1` los serializa y elimina la carrera.

---

## Architecture conventions

**DAW validates your code against this section** during the CODE phase, via `daw-validate-arch`.
Leave it empty and that validation has nothing to compare against, so it stops being worth running.

- **Folder structure:** Split de primer nivel en `backend/` (Go) y `frontend/`
  (React, todavía no creado). Backend: `backend/cmd/api` (entrypoint) +
  `backend/internal/` con `handlers`, `services` y `repository` separados por
  dominio (`accesos`, `clientes`, `pagos`, `planes`, `ejercicios`, `rutinas`,
  `finanzas`). Frontend: `frontend/src/features/<feature>/` con `components`,
  `hooks` y `api`.
- **Layer separation:** los handlers HTTP nunca acceden a la base de datos
  directo — siempre a través de un service, y el service a través de un
  repository. El frontend nunca habla con Postgres; solo consume la API REST
  bajo `/api/v1`.
- **Error handling:** errores tipados y envueltos (`fmt.Errorf("...: %w", err)`)
  en Go, nunca `panic` para errores de negocio esperables (moroso, pago
  vencido, check-in duplicado, etc.). Los códigos HTTP de respuesta siguen los
  criterios de aceptación del PRD (403 moroso/vencido, 404 no encontrado, 409
  conflicto de check-in).
- **Naming:** paquetes Go en minúsculas sin guiones, archivos en snake_case; el
  JSON de la API en snake_case (coherente con el PRD: `codigo_acceso`,
  `fecha_vencimiento`). Frontend: componentes en PascalCase, resto de archivos
  en kebab-case — excepto los hooks, que siguen la convención de React
  `useXxx.ts` (camelCase), como ya hace `useHistorialPagos.ts`.
- **Dependencies:** no agregar librerías nuevas (ORM, framework alternativo,
  librería de UI) sin justificarlo en el spec de la PLAN phase.

---

## Code conventions

- Frontend en TypeScript estricto. Nada de `any`; si es inevitable, va con un
  comentario que explique por qué.
- `context.Context` se propaga en toda llamada a la base de datos en Go — nunca
  se ignora ni se reemplaza por `context.Background()` dentro de un handler.
- Funciones puras siempre que se pueda; los efectos secundarios (DB, HTTP)
  quedan en los bordes (handlers/services), no en la lógica de dominio.
- Comentarios solo cuando el *por qué* no es obvio a partir del código.

---

## What NOT to do in this project

This section is worth its weight in gold: it is where the scars go, the things that already went
wrong once.

- **No implementar ningún RF/RNF contra una versión del PRD que no sea
  `docs/daw/prd/PRD.md` (v2, vigente).** Si aparece una versión anterior
  (p. ej. `PRD-001-gym-app.md`) en el repo o en el historial, está superada y
  no es fuente de verdad — confirmar contra `CLAUDE.md` antes de tocar código.
- No implementar autenticación/autorización (login, registro, RBAC) en esta
  versión — está explícitamente fuera de alcance. Los RF ya definen permisos
  por rol para que una futura implementación de auth los respete; no los
  ignores al construir los endpoints.
- El endpoint `/api/v1/accesos/debug` no debe llegar a producción (RNF-03) —
  eliminarlo o deshabilitarlo antes de desplegar, nunca dejarlo "por las
  dudas".
- No dejar `CORS AllowOrigins: "*"` en producción (RNF-04) — restringir al
  dominio real del frontend desplegado; en desarrollo se permite
  `localhost:3000`.
- `clientes` y `pagos` usan UUID como clave primaria (RNF-02) — no cambiar a
  ID autoincremental para "simplificar".
- `init.sql` debe ser idempotente (RNF-05) — no agregar seeds que dupliquen
  datos si el script se corre más de una vez.

---

## Domain glossary

The terms specific to your product, so the agent uses them correctly instead of inventing synonyms.

- **Socio / Cliente:** persona que paga una membresía y accede al gimnasio.
- **Administrador:** rol que gestiona clientes, pagos, planes, ejercicios y
  rutinas, y consulta el dashboard financiero.
- **Moroso:** estado de un cliente cuando no tiene un pago vigente
  (`fecha_vencimiento` pasada) o directamente no está al día.
- **Check-in / Check-out:** registro de entrada / salida del socio al
  gimnasio; solo puede haber un check-in abierto por socio a la vez.
- **Código de acceso:** identificador único de 6 caracteres, asignado
  automáticamente al crear un cliente, usado para hacer check-in.
- **Plan:** definición de nombre, precio y duración en días de una membresía.
- **Pago:** registro de un monto abonado por un cliente, asociado a un plan,
  con método de pago (efectivo, tarjeta, transferencia) y fecha de
  vencimiento.
- **Rutina:** conjunto de ejercicios asignados a un cliente, organizados por
  día de la semana.
- **RPE (Rate of Perceived Exertion):** percepción de esfuerzo sugerida para
  un ejercicio dentro de una rutina.

---

> ℹ️ **What does NOT belong in this file, because DAW provides it:** the order work happens in, when
> the spec gets written, when tests run, when to commit, what it takes to move between phases. All
> of that lives in `.daw/` and applies on its own.

<!-- BEGIN DAW (managed by DAW — do not edit by hand) -->
# DAW — Dilux Agentic Workflow

This repo uses **DAW**: an agent-driven development pipeline with the phases
`CLASSIFY → DEFINE → PLAN → CODE → VERIFY → RELEASE`.

Before answering, read `.daw/orchestrator.md` and run its Boot Sequence. It is a strict state
machine: it decides what you are allowed to do based on the phase recorded in `.daw-state.json`.

The project's own context — stack, architecture, domain — is elsewhere in this file. It lives here,
in `AGENTS.md`, and not in any one tool's file, on purpose: it is tool-agnostic and comes along
unchanged when the pipeline is ported to another agent.
<!-- END DAW -->
