# Threat Model FEAT-002: Reestructurar el repo en backend/ + frontend/

| Field | Value |
|-------|-------|
| Ticket | FEAT-002 |
| Date | 2026-08-06 |
| Scope | Movimiento de archivos + `docker-compose.yml` + `AGENTS.md` + `.env.example` |

## Componentes y superficies de ataque

Este ticket no agrega código, endpoints ni dependencias — la superficie de ataque del backend en sí
no cambia (ya cubierta por `threat-FEAT-001.md`). El único componente que cambia de forma
relevante para seguridad es el **build context de la imagen Docker** del servicio `api`.

## Límite de confianza

- **TB1 — Build context del host → imagen Docker:** todo archivo dentro del build context queda
  disponible para `COPY` dentro del `Dockerfile`, sin que el desarrollador lo pida explícitamente
  archivo por archivo.

## Hallazgo

Revisando `docker-compose.yml` de nuevo para este ticket, encontré que **no existe un
`.dockerignore`** en el repo. Con el `context: .` actual (raíz del repo) y `COPY . .` en el
Dockerfile inline, si un desarrollador tiene un `.env` local con credenciales reales en la raíz al
momento de correr `docker compose build`, ese archivo **se copia dentro de la imagen**. Esto ya era
así desde FEAT-001 — no lo introduce este ticket, pero es el momento natural de corregirlo porque
ya estoy tocando este archivo.

| Riesgo | STRIDE | Likelihood | Impact | Mitigación |
|---|---|---|---|---|
| `.env` con credenciales reales termina dentro de una capa de la imagen Docker, recuperable por cualquiera con acceso a esa imagen | Information Disclosure | Media (depende de que exista un `.env` local al buildear) | Alta (credenciales de DB expuestas) | 🟢 Doble mitigación: (1) el nuevo `context: ./backend` de este ticket deja `.env` (que permanece en la raíz) **estructuralmente fuera** del build context — ya no puede copiarse aunque exista; (2) se agrega `backend/.dockerignore` excluyendo `.env`, `*.env` y `.git` como defensa en profundidad, por si en el futuro alguien crea un `.env` dentro de `backend/` por error. |

## Riesgos aceptados

Ninguno — la mitigación es completa y no requiere trade-off.

## Mitigaciones a incorporar al spec

1. `docker-compose.yml`: `api.build.context` pasa de `.` a `./backend` (ya estaba planeado por
   FR-02 del PRD — se documenta acá también porque tiene efecto de seguridad, no solo estructural).
2. Nuevo archivo `backend/.dockerignore` con `.env`, `*.env`, `.git`.

## Resumen

```
Risks: C:0 H:0 M:0 L:0 (el único hallazgo tiene mitigación completa, sin riesgo residual)
Report: docs/daw/security/threat-FEAT-002.md
```
