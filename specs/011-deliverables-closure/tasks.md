# Tareas: Spec 011 — Cierre de Brechas de Auditoría y Entregables Normativos

## Resumen de Bloques
- **T1**: Interfaz RPI (`Capabilities`), `ScoreWithLogging` en Discovery, test double de solo-puntuación y nota de extensibilidad.
- **T2–T3**: Hub Standalone (protección contra colisión de primitivos reservados, autorización de publicadores por namespace §2.6 y telemetría completa).
- **T4–T6**: Molu Frontend (caché y sondeo periódico del Hub, superficie unificada en `tools/list`, transporte `streamable-http` completo).
- **T7–T10**: Documentación normativa §2.3.1 (despliegue, configuración, runbook), diagramas `.mmd` + `.pdf`, ADRs y validación integral.

---

## Lista de Tareas (TDD estricto)

- [x] **T1. Capacidades RPI (`Capabilities`), `ScoreWithLogging` y extensibilidad de `Score`.** RF-6, RF-7, RF-8
  - **Archivos**: `pkg/rpi/admit_score.go`, `pkg/rpi/providers/admit_all.go`, `pkg/rpi/providers/static_context_rules.go`, `pkg/rpi/provider_mock.go`, `pkg/rpi/score_double_test.go`, `pkg/hub/discovery.go`, `docs/rpi-extensibility.md`
  - **Hecho cuando**: `go test -v -race ./pkg/rpi/... ./pkg/hub/...` pasa verificando `Capabilities()`, `ScoreWithLogging` y todas las garantías de §2.5 sobre `ScoringOnlyDouble`, y existe `docs/rpi-extensibility.md`.

- [x] **T2. Protección contra colisión con nombres reservados de primitivos en `hub.Registry`.** RF-5
  - **Archivos**: `pkg/hub/registry.go`, `pkg/hub/registry_test.go`
  - **Hecho cuando**: `go test -v -race ./pkg/hub/... -run "TestRegistry"` pasa demostrando que registrar una herramienta que colisiona con los nombres reservados de primitivos genéricos retorna `CONTRACT_VIOLATION` con `details.fields: ["name"]`.

- [x] **T3. Autorización de publicadores por namespace (§2.6) y telemetría en Hub Standalone.** RF-4, RF-14
  - **Archivos**: `pkg/hub/auth.go`, `pkg/hub/auth_test.go`, `pkg/hub/http_server.go`, `pkg/hub/http_server_test.go`, `cmd/hub/main.go`, `cmd/hub/main_test.go`
  - **Hecho cuando**: `go test -v -race ./pkg/hub/... ./cmd/hub/...` pasa cubriendo mapa `token -> []namespace` (401, 403 `NOT_OFFERED`, 200 autorizado, modo abierto), correlación `X-Request-ID`/`traceparent`, logs estructurados y métricas en `cmd/hub`.

- [x] **T4. Caché thread-safe y sondeo periódico con retención en `RemoteHubClient`.** RF-2
  - **Archivos**: `pkg/hub/client.go`, `pkg/hub/client_test.go`
  - **Hecho cuando**: `go test -v -race ./pkg/hub/... -run "TestRemoteHubClient"` pasa verificando `StartPolling(ctx, interval)`, retención del último catálogo válido ante caída transitoria del Hub y `SUBSTRATE_UNAVAILABLE` si nunca hubo catálogo.

- [x] **T5. Superficie unificada en `tools/list` en `pkg/mcp/server.go`.** RF-1
  - **Archivos**: `pkg/mcp/server.go`, `pkg/mcp/server_hub_test.go`, `pkg/hub_integration/tools_list_test.go`
  - **Hecho cuando**: `go test -v -race ./pkg/mcp/... ./pkg/hub_integration/... ./pkg/bridge_integration/...` pasa verificando que `tools/list` con Hub conectado devuelve los 13 primitivos genéricos + funciones admitidas del Hub, fallback a primitivos ante `EMPTY`, `CONTRACT_VIOLATION` sin tenant ni `DefaultTenant`, y precedencia del primitivo ante colisión.

- [x] **T6. Transporte `streamable-http` completo y wiring en `cmd/molu/main.go`.** RF-2, RF-3
  - **Archivos**: `pkg/mcp/http_transport.go`, `pkg/mcp/http_transport_test.go`, `cmd/molu/main.go`
  - **Hecho cuando**: `go test -v -race ./pkg/mcp/... -run "TestHTTPTransport"` pasa cubriendo POST JSON, POST SSE (`Accept: text/event-stream`), GET SSE (`notifications/tools/list_changed`), auth `none`/`bearer`, y `cmd/molu` selecciona `stdio` vs `streamable-http` e inicia `remoteHub.StartPolling`.

- [x] **T7. Guía de despliegue de 4 procesos y sincronización de `docs/configuration.md`.** RF-9, RF-10
  - **Archivos**: `docs/deployment.md`, `docs/configuration.md`
  - **Hecho (30-nov-2026)**: Creada `docs/deployment.md` cubriendo los 4 procesos (`xolu`, `hub`, `publisher-orders`, `molu`), orden tolerado con backoff, transportes (`stdio` y `streamable-http`), `molu_help` y verificación post-arranque de conectividad; sincronizada `docs/configuration.md` 1:1 con las 63 variables efectivas en `pkg/config/config.go`, `pkg/telemetry/config.go`, `pkg/bridge/resolver.go`, `cmd/hub/main.go`, `cmd/publisher-orders/main.go` y `cmd/publisher-issues/main.go`. Verificada cobertura 100%, cero enlaces rotos y neutralidad de dominio.

- [x] **T8. Ampliación de `docs/runbook.md` (los 6 códigos de taxonomía y catálogo del Hub).** RF-11
  - **Archivos**: `docs/runbook.md`
  - **Hecho (30-nov-2026)**: Ampliado `docs/runbook.md` cubriendo los 6 códigos de taxonomía §2.4 (`NOT_OFFERED`, `NOT_FOUND`, `EMPTY`, `INVALID_TRANSITION`, `CONTRACT_VIOLATION`, `SUBSTRATE_UNAVAILABLE`) más `XOLU-MOLU-FRONT-TIMEOUT`, distinción entre corte transitorio e intervención manual en `xolu`, diagnóstico de retención de catálogo del Hub (*stale-while-error*), corrección de enlaces rotos (`configuration.md`, `deployment.md`, `rpi-extensibility.md`) y verificación de cero menciones de dominio restringido.

- [x] **T9. Diagramas de secuencia propios en `.mmd` y renderizado a `.pdf` (`-b white`).** RF-12
  - **Archivos**: `docs/diagrams/006-mcp-server-sequence.mmd`, `docs/diagrams/008-execution-bridge-sequence.mmd`, `docs/diagrams/009-work-orders-create.mmd`, `docs/diagrams/009-work-orders-get.mmd`, `docs/diagrams/009-work-orders-advance.mmd`, `docs/diagrams/009-work-orders-list-templates.mmd`, y los 12 archivos `docs/diagrams/*.pdf`
  - **Hecho (30-nov-2026)**: Creados los 6 diagramas `.mmd` faltantes (`006`, `008`, `009-work-orders-{create,get,advance,list-templates}`), corregida la sintaxis Mermaid en la línea 31 de `001-taxonomy-sequence.mmd` (`Note over Molu,Xolu`), y renderizados los 12 `.pdf` con `-b white` vía `@mermaid-js/mermaid-cli` + `/usr/bin/google-chrome` (tamaños 144K–240K).

- [x] **T10. ADRs 013 y 014, cierre de T8 en Specs 006/008 y validación integral final.** RF-13, RF-1 a RF-14
  - **Archivos**: `MEMORY.md`, `README.md`, `specs/006-mcp-server-stdio/{spec,tasks}.md`, `specs/008-execution-bridge/{spec,tasks}.md`, `specs/011-deliverables-closure/spec.md`
  - **Hecho (30-nov-2026)**: Registrados ADR-013 y ADR-014 en `MEMORY.md`, cerradas T8 de Specs 006 y 008, actualizados estados a `implementada`, y ejecutadas `go test -count=1 -race ./...`, `go vet ./...`, `make build` y verificación de neutralidad al 100%.
