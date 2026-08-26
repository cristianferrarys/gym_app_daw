# SAST FEAT-010: Backend de pagos administrados

| Field | Value |
|-------|-------|
| Ticket | FEAT-010 |
| Date | 2026-08-24 |
| Scope | `backend/db/init.sql`, `backend/internal/models/pago.go`, `backend/internal/{repository,services,handlers}/{pagos,clientes,planes}.go`, `backend/internal/router/router.go`, `backend/cmd/api/main.go` (18 archivos de producción, Blocks 1-3) |

## Resultado

```
┌─────────────────────────────────────────────────────────────┐
│  /daw-security-sast — PASSED                                 │
├─────────────────────────────────────────────────────────────┤
│                                                              │
│  Secrets:                                                    │
│    ✅ F-SAST-01: sin API keys/passwords/tokens/connection     │
│       strings hardcodeados (grep de patrones sobre repository/│
│       services/handlers/main.go/init.sql — sin resultados)     │
│                                                              │
│  Injection:                                                  │
│    ✅ F-SAST-02: sin concatenación de strings ni               │
│       fmt.Sprintf con SQL en las queries nuevas de              │
│       repository/{pagos,clientes,planes}.go — todas usan       │
│       placeholders parametrizados ($1, $2...) vía pgx           │
│    ✅ F-SAST-03: sin os/exec ni ejecución de comandos            │
│    ✅ F-SAST-05: :id de path (pagos UUID, planes int) se        │
│       parsea y valida antes de llegar al service — un id no     │
│       parseable responde 400 sin tocar la DB                    │
│                                                              │
│  XSS y funciones inseguras:                                  │
│    ✅ F-SAST-04/17: sin eval()/deserialización insegura         │
│    ✅ F-SAST-06: no aplica — backend puro, sin renderizado       │
│       HTML                                                      │
│                                                              │
│  Resto de categorías obligatorias:                            │
│    ✅ F-SAST-07 (SSRF): no aplica — sin llamadas salientes a     │
│       URLs derivadas de input de usuario                        │
│    ✅ F-SAST-09 (debug en producción): sin flags de debug ni    │
│       endpoints de diagnóstico agregados                        │
│    ✅ F-SAST-10 (logging de datos sensibles): los `log.Printf`  │
│       nuevos en handlers/pagos.go (líneas 88,153,176,202)       │
│       loguean únicamente `%v` del error interno, nunca el        │
│       payload (monto, fechas, ids) — mismo patrón ya usado en    │
│       clientes.go/planes.go                                     │
│    ✅ F-SAST-11/12 (upload sin restricción / CSRF): no aplica    │
│    ✅ F-SAST-14 (validación de input incompleta):                │
│       `registrarPagoRequest` valida cliente_id/plan_id/monto     │
│       (gt=0)/metodo_pago (oneof)/fechas (required) vía binding   │
│       de Gin, primera línea de defensa antes del CHECK de DB     │
│    ✅ F-SAST-15 (manejo de errores inseguro): ningún catch        │
│       expone detalles internos de Postgres — la traducción de    │
│       `pgconn.PgError` código 23503 a `ErrPlanTienePagos`         │
│       (repository → services, ver nota abajo) nunca deja pasar    │
│       el mensaje crudo del driver hacia la respuesta HTTP          │
│                                                              │
│  Dependencies:                                                │
│    ✅ F-SAST-13/16: sin dependencias nuevas en go.mod (NFR-05)   │
│       — `govulncheck` no disponible en este entorno, no           │
│       bloqueante dado que no hay superficie nueva de terceros     │
│                                                              │
│  Suppressions: 0                                               │
│                                                              │
│  ────────────────────────────────────────────────────────────│
│  Total: 18 archivos limpios, 0 vulnerabilidades (0 críticas,  │
│  0 altas, 0 medias)                                            │
│  Report: docs/daw/security/sast-FEAT-010.md                    │
│  Next: gates.sast = true → cerrar CODE, avanzar a VERIFY        │
└─────────────────────────────────────────────────────────────┘
```

## Nota sobre la mitigación de traducción de errores (R2 del threat model)

Durante CODE, el arch-auditor encontró que `handlers/planes.go` importaba `internal/repository`
directo en código de producción para comparar `errors.Is(err, repository.ErrPlanTienePagos)` —
esto exponía el tipo de error crudo del repositorio hasta la capa HTTP, contradiciendo el patrón
de traducción de dos niveles que el resto del código (y la mitigación R2 del threat model) exige.
Se corrigió agregando `services.ErrPlanTienePagos` (traducido en `PlanService.EliminarPlan` con el
mismo patrón que `ErrPlanNotFound`), y el handler ya no importa `repository`. El fix quedó
verificado en Block 3 (`daw-arch-auditor`, PASSED tras la corrección) y no afecta el contrato HTTP
observable (sigue siendo 409 `PLAN_TIENE_PAGOS`).

## Re-scan — corrective loop (F-VER-03/F-VER-04)

| Field | Value |
|-------|-------|
| Date | 2026-08-24 |
| Scope | `backend/internal/services/pagos_test.go` (+3 tests: error genérico envuelto en `RegistrarPago` — clienteRepo, planRepo, pagoRepo.Create), `backend/internal/handlers/pagos_test.go` (+2 tests: sad-paths de fecha malformada / id UUID inválido, +1 test: 500 genérico en `EliminarPago`) |

Ningún archivo de producción cambió respecto del scan anterior — solo tests nuevos, todos con datos
sintéticos (`errors.New("some db failure")`, `errors.New("connection reset by peer")`, UUIDs
generados con `uuid.New()`). Sin secretos, sin SQL/comandos construidos desde estos tests, sin
logging de datos sensibles nuevo. F-SAST-01 a F-SAST-19 no aplican sobre código de test que no toca
ninguna de esas superficies — **PASSED**, 0 vulnerabilidades, 0 supresiones.
