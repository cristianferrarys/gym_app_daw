# Changelog

Todos los cambios notables de este proyecto se documentan en este archivo.

El formato sigue [Keep a Changelog](https://keepachangelog.com/es-ES/1.1.0/).

## [Unreleased]

### Added

- FEAT-001: el socio consulta su propio historial de pagos vía
  `GET /api/v1/socios/{codigo_acceso}/pagos`, paginado y aislado por socio — nunca ve pagos de
  otro socio (RF-10). Incluye el esquema inicial de `clientes`/`pagos` en PostgreSQL, seed
  idempotente, y la infraestructura Docker Compose del backend.
