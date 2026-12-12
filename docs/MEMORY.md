# MEMORY.md — Memoria y Estado del Proyecto Molu & Hub

## Estado General
- **Proyecto**: Molu (Frontal MCP) + Hub de Seam (Registry MCP)
- **Documento rector**: *SEAM-CURE — Equipo IA / MCP: Detalle de Entregables* (12 de septiembre de 2026).
- **Metodología**: Spec-Driven Development (SDD) Spec-anchored.

---

## Lista Consolidada de Entregables (§2.3.2)

| Ítem | Alcance | Referencia Normativa | Estado |
| :--- | :--- | :--- | :--- |
| **molu — frontal MCP** | Completo | Especificación molu Parte 2, Paquete de trabajo §3.2 | **Completado** (Specs 001–003, 006, 008, 011 y 016: 13 primitivos, transporte `stdio`/`streamable-http`, Execution Bridge, superficie unificada y `molu_help`) |
| **Hub / Registry MCP de Seam** | Completo | Especificación molu Parte 3, Paquete de trabajo §3.1 | **Completado** (Specs 004, 005, 009 y 011: Hub Standalone HTTP `:8091`, registro/discovery RPI, auth por namespace §2.6, caché con retención y telemetría) |
| **Taxonomía tipada de resultados** | Completo | Paquete de trabajo §3.3, especificación molu Parte 2 §8.5 | **Completado (Spec 001 + Spec 006 T9.8)** |
| **Telemetría y auditoría** | Completo | Paquete de trabajo §3.4 | **Completado (Spec 007 + Spec 011 T3/T9: 46/46 tasks, logging 4 dominios, Prometheus y diagramas)** |
| **RPI — interfaz y proveedores V1** | Completo | Paquete de trabajo §3.6 (admit-all, static-context-rules, test double de Score) | **Completado (Specs 004, 005 y 011 T1: `Capabilities`, `ScoreWithLogging`, `ScoringOnlyDouble` y `docs/rpi-extensibility.md`)** |
| **Documentación** | Completo | Despliegue, configuración, runbook operativo, diagramas .mmd y .pdf | **Completado (Spec 011 T7–T9 + cierre §2.3.1: `docs/deployment.md`, `docs/configuration.md`, `docs/runbook.md` y 42 pares `.mmd` + `.pdf`, incluyendo 33/33 funciones `work_orders.*`)** |
| **Motor de Seam** | Parcial | Integración del publicador para funciones piloto Work Orders | Publicador alineado con el módulo real de Work Orders (Spec 012 T1–T17, 30 funciones registradas, auditadas y validadas E2E por MCP): camino legacy, plantillas (lectura+creación+versionado), bloques y almacén móvil (`CreateOrder`/`AdvanceOrder`/`GetOrder`), `ListOrders`, catálogos (`Crews`/`Outsourced`/`Warehouses`/`Consumables` lectura+escritura, `ListLowStock`), `ClaimOrder`, `AssignOrder`, `RegisterMovement`, `ConsumeFromOrder` y `ReturnLeftovers` (luego reemplazados por `RecordOrderConsumable`/`SettleOrderConsumable`, T21); documento final de brechas hecho (T18, `informe-brechas.md`): lo que falta depende de decisiones de Seam |

---

## Criterios de Aceptación Críticos a Demostrar
- **Criterio 1**: Cliente MCP de terceros sin modificar completa escenario punta a punta con rechazo de FSM visible en el camino.
- **Criterio 2**: Prueba de integración dedicada para cada una de las 6 filas de la taxonomía tipada (`NOT_OFFERED`, `NOT_FOUND`, `EMPTY`, `INVALID_TRANSITION`, `CONTRACT_VIOLATION`, `SUBSTRATE_UNAVAILABLE`).
- **Criterio 7**: Cambiar de proveedor RPI por configuración (`admit-all` vs `static-context-rules`) altera los resultados de descubrimiento sin tocar código.

---

## Specs Activas y Futuras

| Spec | Nombre / Descripción | Estado | Siguiente Paso |
| :--- | :--- | :--- | :--- |
| **001** | `taxonomy-types` — Tipos de taxonomía tipada (6 códigos, prefijos, verbatim) | **Completada** | Iniciar spec 002 (`xolu-probe`) |
| **002** | `xolu-probe` — Sonda de salud xolu (backoff, gating, SUBSTRATE_UNAVAILABLE) | **Completada** | Iniciar spec 003 (`schema-reader`) |
| **003** | `schema-reader` — Lectora de schemas xolu (GET /schemas, walk/find/get sin namespace, hot-reload, CONTRACT_VIOLATION) | **Completada (18/18 tasks)** | Iniciar spec 004 (`rpi-admit-score`) |
| **004** | `rpi-admit-score` — Interfaz RPI (`Admit`/`Score`) y proveedores V1 (`admit-all`, `static-context-rules`) | **Completada (T1–T9, 9/9 tasks)** | — |
| **005** | `catalog-and-hub` — Hub/Registry MCP: catálogo, API de publicadores, `tools/list` filtrado por RPI | **Completada (T1–T3, 3/3 tasks)**: `hub.Discovery`, `tools/list` y wiring con Criterio 7 | — |
| **006** | `mcp-server-stdio` — Servidor MCP Stdio y Despachador de Primitivos en Molu Frontend (ampliada a los 13 primitivos genéricos §5.1 y T9.0–T9.8 contra xolu real) | **Completada (17/17 tasks: T1–T8 y T9.0–T9.8 hechas)** | — |
| **007** | `telemetry-and-observability` — Logging 4 dominios, correlación request_id/trace_id, rotación, security log, health/metrics Prometheus, middleware MCP | **Completada (46/46 tasks, docs y PDFs cerrados)** | — |
| **008** | `execution-bridge` — Execution Bridge para funciones de dominio del Hub (`namespace.Nombre`, HTTP passthrough, auth `token_ref`, validación y mapeo de taxonomía) | **Completada (8/8 tasks)** | — |
| **009** | `work-orders-publisher` — Hub Standalone (`bin/hub`) y Publicador Piloto de Work Orders (desacoplamiento de binarios, endpoints HTTP, FSM xolu y validación de Criterio 1) | **Implementada (T1–T9, 9/9 tasks)**; E2E del Criterio 1 en `pkg/bridge_integration/criterio1_e2e_test.go` contra un xolu simulado a nivel de red | Verificar contra un xolu real (`make xolu-up`) y documentar `bin/publisher-orders` (`MOLU_PUBLISHER_*`) |
| **010** | `issue-tracker-publisher` — Publicador de Issue Tracker (cálculo de SLA, criticidad de activo, FSM de 8 estados e integración con xolu) | **Completada (T1–T14, 14/14 tasks)**: alineada con el módulo real de incidencias (ADR-016, ADR-017), validada E2E en `pkg/bridge_integration/issues_e2e_test.go` y contra xolu real en `pkg/publisher/issues/real_xolu_test.go` | — |
| **012** | `work-orders-mcp-coverage` — Cobertura MCP de las ~20 funciones de WO pedidas en los correos de Granero y Horacio (inventario de brechas contra la rama `work_orders` de seam-CURE, `a3bd15c` y `25e7fa7`; nuevas funciones del publicador: listados, reclamar, bloques, almacén móvil, movimientos de stock, cuadrillas, tercerizados, plantillas) | **Completada (27-nov-2026)**: `spec.md` y `tasks.md` (**T1–T22 hechas, 22/22**; `informe-brechas.md`: 16 de 16 funciones del correo con función MCP, 9 completas y 7 con faltante que depende de Seam; 33 herramientas; T19 = `SetTemplateEnabled`, tras el campo `enabled` nuevo en `25e7fa7`); la rama trae además ejecución de bloques y consumo/liquidación nuevos (spec §8): T20 (ejecución de bloques, máquina propia por orden, `block_responsibles`) y T21 (`RecordOrderConsumable`/`SettleOrderConsumable`, que reemplazan `ConsumeFromOrder`/`ReturnLeftovers`) verificadas contra xolu real, 18/18 `TestRealXolu_*`; `plan.md` escrito el 1-dic-2026 (retroactivo, describe lo implementado) | Sin pasos propios. **Fuera de alcance por decisión del 1-dic-2026:** enviar el mensaje de `informe-brechas.md` a Slack y seguir los pedidos abiertos a WO (prioridad/ubicación, pausar/cancelar/aprobar, código de tercerizado, usuarios, firma, órdenes antiguas); siguen descritos en `informe-brechas.md` por si se retoman |
| **013** | `openui-integration` — Integración OpenUI desacoplada como cliente/demo sidecar (`cmd/openui-demo` + `pkg/openui` con UI web autocontenida y LLM Gemini/Claude para la defensa ante el tribunal, sin acoplar `bin/molu`) | **Completada (T1–T8/8 tasks)** | — |
| **014** | `agent-profiles-benchmark` — Benchmark pedido por Horacio: mismos 6 prompts con 3 perfiles de agente (1 pelado/xolu, 2 Seam+xolu, 3 +SKILL y system prompt) midiendo tiempo, llamadas y calidad sobre el estado final de xolu | **Hecha (25-nov-2026)**: `spec.md`, `run.py`, `skill/work-orders-seam/SKILL.md`, `results/` (36 corridas) e `informe.md`. Resultado: perfil 2 y 3 12/12 perfectos (~14 s, ~5 llamadas); perfil 1 5/12 (~24 s, ~11 llamadas; confunde unidades de stock y no ejecuta la lógica de dominio); el SKILL no mejoró sobre el perfil 2 (efecto techo). Solo un modelo, sin Gemini | **26-nov-2026: pasos 1 y 2 hechos** (SKILL, prompts y verificadores al flujo de `25e7fa7`; segunda ronda de 36 corridas en stack aislado, `informe-ronda2.md`: perfiles 2 y 3 perfectas en G1/G2, perfil 1 no puede ejecutar el flujo, SKILL +59 % de costo sin mejora de calidad; V2 ahora termina en pregunta por un dato obligatorio). **Cuarta ronda (27-nov, Sonnet y Haiku, 96 corridas) e `informe-final.md` con todos los agentes (Opus, Sonnet, Haiku, Gemini de Gastón): Sonnet 11/12 en el perfil 2 a la mitad del costo de Opus, Haiku 10/12 con SKILL a ~0.005 USD/corrida, `molu_help` nunca llamada; hallazgo: `ConfirmExecutionHeader` acepta omitir un booleano obligatorio (resuelto el 1-dic-2026, ver ADR-018; la rúbrica de V2 sigue pendiente).** **Tercera ronda (perfil 4 con `molu_help`, spec 016): equivalente a los perfiles 2 y 3; 0 llamadas a la ayuda en 12 corridas.** Falta: ajustar la rúbrica de V2, Planilla `planilla-benchmark.xlsx` con todas las rondas. Falta: probar la ayuda con un modelo más débil, repetir con tareas más ambiguas y con el cliente de Gastón (Gemini); sin `plan.md`; **26-nov-2026 (runner Gemini y entorno local)**: agregado `gemini_runner.py` + `--runner gemini` en `run.py` (cliente MCP stdio propio contra `bin/molu` y Gemini REST API) y reconstruidos `.dev-xolu/bench-reset.sh`, `.dev-xolu/demo-reset.sh` y `.dev-xolu/wo.py` sobre stack aislado (`xolu` 0.31.0 :9898, `hub` :8391, `publisher-orders` :8392), validado E2E con mock de Gemini; probado en vivo con `gemini-3-flash-preview` (`results/ronda2-gemini-flash.jsonl`, 2/36 corridas: p1 L1 `5.5s` y p1 L2 `54.1s` perfectas); bloqueado en la 3.ª por cuota Free Tier de 20 req/día; **ronda completa 18/18 con `gemini-3.5-flash-lite`** (`results/ronda2-gemini-35-flash-lite.jsonl`, `informe-ronda2-gemini.md`): perfil 1 2/6 (`86.2s`, 27.3 calls, 18.8 errs), perfil 2 6/6 (`25.0s`, 7.2 calls, 0.2 errs), perfil 3 5/6 (`30.9s`, 8.2 calls, 0.2 errs, SKILL 6/6 con +31 % tokens entrada) |
| **015** | `skills-over-mcp` — entregar el SKILL de Work Orders desde molu con la extensión estándar de skills de MCP (`skills/list`, `skills/get`, `skill://`), pedido por Horacio | **Pospuesta (25-nov-2026, decisión del equipo)**: T1 hecha; la extensión exige la revisión de protocolo 2026-07-28 con `server/discover` y `_meta` (molu habla 2024-11-05; compatibilidad con revisiones anteriores no consta), está en beta y no todos los agentes la soportan (Gemini CLI no figura); Claude Code la soporta desde v2.1.331 (instalado: 2.1.330). Sin plan ni tareas; no se escribió código | Retomar cuando el estándar se estabilice: leer la spec base 2026-07-28 y decidir entre migrar molu (A), servidor adicional (B) o interino (C). Mientras tanto, SKILL local y system prompt como en el benchmark (spec 014) |
| **016** | `molu-help` — herramienta `molu_help` de molu con textos por tema (genéricos en el binario, de dominio en carpetas de cada publicador vía `MOLU_FRONT_HELP_DIR`), idea de Horacio del 25-nov | **Implementada (26-nov-2026)**: `pkg/help`, `pkg/mcp/help.go`, pruebas verdes; perfil 4 del benchmark sin mejora medible (0 llamadas a la ayuda) | Pendiente: textos en xolu como `.seed` (sugerencia de Horacio), probar con un modelo más débil, entrega de textos por el Hub |
| **011** | `deliverables-closure` — Cierre de brechas de auditoría y entregables normativos (superficie unificada MCP, retención de catálogo, `streamable-http`, telemetría y auth por namespace en Hub, extensibilidad RPI, documentación §2.3.1 y diagramas `.mmd`/`.pdf`) | **Completada (10/10 tasks)** | — |
| **017** | `openui-client-presentation` — Modo presentación al cliente e interactividad avanzada en `cmd/openui-demo` (escenarios precargados en español, modo presentación limpio, `Tabs`/`Tab`, tablas filtrables y selección reactiva `$var`) | **Completada (T1–T5, 5/5 tasks, 10-dic-2026)** | — |



---

## Registro de Decisiones de Arquitectura (ADR)
- **ADR-001**: Uso de `go test -v -race ./...` como compuerta de validación en cada micro-tarea TDD.
- **ADR-002**: Desacoplamiento total entre lógica pura y llamadas I/O (xolu REST client y MCP transport) mediante interfaces.
- **ADR-003**: Inmutabilidad de los 6 códigos tipados de resultados: nunca colapsar en fallos genéricos.
- **ADR-004**: Neutralidad estricta: código agnóstico sin menciones a "Seam" en constantes, variables ni paquetes de molu o del Hub.
- **ADR-005**: Diagramas de secuencia versionados como texto `.mmd` (Mermaid) con exportación a `.pdf`.
- **ADR-006** (Spec 001): Paquete compartido `pkg/taxonomy/` interno con constructores puros, interfaces `XoluClient`, `MCPTransport`, `RPIProvider` mockables, `RetryMetadata` con attemptNumber/maxAttempts, formato `XOLU-<CODE>` fijo para xolu.
- **ADR-007** (Spec 007): Librería `zerolog` para logging estructurado (API fluida, zero-allocation JSON, mejor performance que zap); UUID v7 (ULID) para `request_id` (timestamp ordenable); W3C `traceparent` para `trace_id`/`span_id` (estándar industria); Security log separado con flush síncrono (integridad auditoría); Puerto telemetry 9090 desacoplado del MCP; `LogRotator` propia para control total (tamaño+tiempo, compresión, security log independiente); Prometheus client nativo para métricas; Health check con cache 30s basado en último ping exitoso xolu.
- **ADR-008** (Spec 008): Execution Bridge (`pkg/bridge`) desacoplado en `HTTPDomainCaller` y `ExecutionBridge` orquestador; passthrough de llamadas POST JSON hacia endpoints de dominio con resolución local de `token_ref` y preservación de sobres de error `XOLU-*` verbatim.
- **ADR-009** (Spec 009): Desacoplamiento del Hub en un binario independiente (`cmd/hub`) con servicio HTTP (`MOLU_HUB_HTTP_ADDR`, por defecto `:8091`) para que los publicadores externos registren sus contratos vía HTTP, y cliente remoto en `molu` configurable vía `MOLU_FRONT_HUB_URL`.
- **ADR-010** (Spec 009): el publicador `work-orders` accede a xolu con su propia capa HTTP (`orders.HTTPSubstrate`) y no con `pkg/xolu`, porque las rutas FSM de xolu responden `{"error":"XOLU-FSM00x",...}` (campo `error` como string) y esa forma no la leen ni `pkg/xolu` ni el bridge. El servicio traduce `FSM003`/`FSM004` a `XOLU-INVALID_TRANSITION` conservando `message` y `detail` de xolu verbatim. Un 404 del publicador va sin código `XOLU-` para que el bridge lo mapee a `NOT_FOUND`.
- **ADR-011** (Spec 009, alineación con Work Orders real, 17-nov-2026): el publicador deja de usar el ciclo de vida inventado (Open/InProgress/Completed/Cancelled) y adopta el de la rama `work_orders` de `Gastonaso15/seam-CURE` (camino *legacy*, sin plantilla): entidad `work_orders`, definición `seam_work_order_lifecycle` (`draft → in_progress → completed`, `firstmatch`, guarda `payload.technician_signature != ''`). Se crea la máquina y luego la entidad con `state` y `machine_id`, y tras cada walk se hace PATCH del `state` (y de `technician_signature`), de modo que las órdenes del Hub se ven en la lista de Seam. Se añade `work_orders.ListTemplates` (solo lectura, vía OQL sobre `work_order_templates`; entidad inexistente = lista vacía, como `entityNotYetCreated` en Seam). Las órdenes con plantilla (`workflow_mode=template`, sin FSM de xolu, avance por PATCH de `workflow_index`) se pueden leer pero `AdvanceOrder` responde 400 con motivo; bloques, almacén móvil y backlog quedan fuera de alcance.
- **ADR-012** (Spec 009, órdenes con plantilla): `CreateOrder` con `template_id` y `AdvanceOrder` sobre órdenes `workflow_mode=template` replican lo que hace la rama `work_orders` de seam-CURE: sin FSM de xolu (`machine_id` 0); el avance es un único PATCH de `state`, `workflow_index` y `header_values` protegido con `_version` (409 de xolu → `stale_state`). Las reglas propias del flujo (`invalid_input`, `final_state`, `stale_state`, `awaiting_claim`, `template_version`, `invalid_workflow`, `template_unavailable`) salen como `XOLU-INVALID_TRANSITION` con `details.rule` y `details.source=work-orders-publisher`, para distinguirlas de un rechazo real de la FSM de xolu (`details.xolu_code`). Los errores de validación salen como 400 con `invalid_fields`; el bridge los entrega como texto plano (no como error tipado). Decisiones: se rechazan plantillas con bloques o consumables (`supported=false` en `ListTemplates`) y órdenes con `block_count`/`mobile_warehouse_id`; la asignación directa solo admite `crew` y `third_party` porque los usuarios viven en el almacén de cuentas de Seam, no en xolu (`board_posting` admite cualquier tipo); `title` y `description` toman los de la plantilla si no se envían; los ítems de cabecera `upon_creating` toman su `default_value` si no se envían.
- **ADR-013** (Spec 011, T10 — Implementación directa de JSON-RPC 2.0 en `pkg/mcp` vs `modelcontextprotocol/go-sdk`, 30-nov-2026): aunque `docs/constitution.md` menciona `github.com/modelcontextprotocol/go-sdk`, `pkg/mcp` implementa el protocolo MCP (`2024-11-05`) directamente sobre `io.Reader`/`io.Writer` (`server.go`) y `http.Handler` (`http_transport.go` para `streamable-http`). **Justificación**: (1) en el arranque del proyecto el SDK oficial en Go no cubría de forma estable las semánticas requeridas para `streamable-http` SSE y notificaciones `list_changed` sin acoplar el transporte; (2) el servidor propio da control exacto sobre el envío de los 6 códigos de taxonomía como `isError: true` con JSON estructurado en `content[0].text` (`tools/call`, Spec 006 T9.6) o `error.data` JSON-RPC (`tools/list`, Spec 005), sin que un wrapper del SDK colapse o reescriba el sobre tipado; (3) la lógica sigue desacoplada mediante interfaces (`PrimitiveProvider`, `HealthChecker`, `SubstrateExecutor`, `ToolDiscoverer`, `CatalogLookup`, `DomainExecutor`), permitiendo migrar el transporte a un SDK oficial en el futuro sin tocar `pkg/bridge`, `pkg/hub`, `pkg/rpi` ni `pkg/xolu` (discrepancia asumida explícitamente bajo el margen prescriptivo de §2.3 y documentada también en Spec 015 §2.1).
- **ADR-014** (Spec 011, T10 — Rutas HTTP REST del Hub Standalone vs `POST /publish` / `GET /catalogue`, 30-nov-2026): `pkg/hub/http_server.go` expone rutas versionadas `/api/v1/registry/register`, `/api/v1/registry/unregister`, `/api/v1/registry/list` y `/api/v1/discovery/tools` (además de `/healthz` y `/metrics`), apartándose de los nombres tentativos `POST /publish` y `GET /catalogue` de borradores previos. **Justificación**: (1) separa claramente la vista administrativa de catálogo (`/api/v1/registry/list`, usada también para el sondeo *stale-while-error* de `RemoteHubClient`) del endpoint de descubrimiento filtrado por RPI (`/api/v1/discovery/tools`); (2) usar `POST` en `/api/v1/discovery/tools` permite transportar `AdmitContext` (`tenant`, `roles`, `query` libre) en JSON estructurado sin límites de longitud ni exposición de contexto sensible en URLs/query strings; (3) las rutas `/api/v1/registry/{register,unregister}` facilitan aplicar autorización por namespace (`PublisherAuthorizer`, RF-14) y versionado explícito de la API HTTP del Hub.
- **ADR-015** (Spec 003, lector de esquemas, 20-nov-2026): se adapta el lector a lo que xolu ofrece en lugar de pedir un cambio en xolu o Seam. `/api/v1/schemas` lista solo nombres y el esquema de cada entidad sale de `/api/v1/schema/{entity}`; `XoluSchemaClient` hace ambas lecturas (en paralelo acotado, 404 omitido, 5xx falla la carga y se conserva la foto anterior) y el cargador expone `GetEntitySchemas()`. Los primitivos siguen siendo los 13 propios de molu. Los esquemas existen cuando la semilla 01 se carga con `--schemas` (Seam 0.4.5, xolu 0.31.0); las demás semillas siguen sin ellos y `describe` infiere. molu no valida `create`/`update` con ellos: xolu ya valida los tipos cuando hay esquema (`XOLU-VL001`, 400) y los esquemas de las semillas no traen `required` ni `additionalProperties`, así que no se ganaría nada. Ese rechazo ya se tipifica como `CONTRACT_VIOLATION` (T9.8, Spec 006, 30-nov-2026); sigue pendiente pedir que las semillas incluyan `required`.
- **ADR-016** (Spec 010, T12 — permisos de transiciones y casos agrupados en Issue Tracker, 26-nov-2026): (1) **Hijas agrupadas (`master_id > 0`)**: `AdvanceIssue` rechaza transiciones individuales sobre incidencias hijas con `XOLU-INVALID_TRANSITION` (`details.rule = "grouped_child"`, `details.master_id`, `details.state`, `details.source = "issue-tracker-publisher"`, HTTP 409) sin invocar la FSM, y `Issue`/`GetIssue` exponen `master_id` cuando existe en xolu, evitando desincronizar hijas respecto a su maestra sin depender de sesión de usuario; (2) **Permisos por `actor_id`/rol**: no se bloquea en el publicador porque MCP no transporta identidad ni rol de sesión verificados y las cuentas/roles viven en el almacén de cuentas de Seam (mismo criterio que ADR-012; el control de qué se ofrece por rol corresponde al Eje 1 mediante RPI en el Hub); (3) **Replicación maestro → hijas**: el publicador transiciona únicamente la incidencia maestra solicitada y no replica transiciones a sus hijas (límite conocido frente a la UI de Seam, evitando consultas OQL adicionales y fallos parciales entre múltiples máquinas FSM).
- **ADR-017** (Spec 010, alineación integral del publicador de Issue Tracker con el módulo real de incidencias, 26-nov-2026): análogo a ADR-011 en Work Orders, `publisher-issues` adopta el contrato real de datos y ciclo de vida de incidencias en xolu: definición única `seam_issue_lifecycle` reutilizada leyendo `definitions` (8 estados, `firstmatch`, 8 transiciones incluyendo `merge` $\rightarrow$ `duplicate`), mapeo de errores `XOLU-FSM*` a `XOLU-INVALID_TRANSITION` verbatim (reservando `SUBSTRATE_UNAVAILABLE` para fallos de red/5xx), categoría de activo `critico`/`normal` desde `Alta`/`High` y tablas SLA por defecto idénticas a la referencia (sin plantillas `slaMinutesFromTemplate`), documento `issues` con `channel="api"`, `reported_by`, `assignee` y `updated_at` sin clave `tenant`, `reason` obligatorio en `reject` (`payload.motivo` + `reject_reason`), y bloqueo de hijas agrupadas (`master_id > 0` $\rightarrow$ `rule="grouped_child"`, ADR-016). Verificado E2E por MCP (`TestIssues_E2E_SeamAlignment`) y contra xolu real (`TestRealXolu_*`).
- **ADR-018** (Spec 009/012, `ConfirmExecutionHeader` exige el booleano obligatorio explícito, 1-dic-2026): en la fase de ejecución, un ítem de cabecera booleano obligatorio que no se envía se rechaza con un error de validación del publicador (`ValidationError`, HTTP 400, campo `header_values.<tag>`: `required: send an explicit true or false`; el mismo trato que cualquier otro ítem obligatorio omitido, y el bridge lo devuelve como `domain publisher error (400)`, no como un código de la taxonomía) en vez de congelar la cabecera sin responderlo (`headerValues` en `pkg/publisher/orders/templates.go`; lo usan `ConfirmExecutionHeader` y el avance de órdenes con plantilla). **Por qué:** el benchmark (spec 014, `informe-final.md` §4) mostró que Sonnet y Gemini confirmaban la cabecera sin dar "recepción confirmada" y la orden avanzaba como si nadie tuviera que decidirlo; para un agente omitir no es decidir. **Se mantiene** que al crear la orden (`upon_creating`) una casilla sin marcar vale `false`, como el formulario de Seam, y que un `false` explícito es una respuesta válida y queda registrada. Es una divergencia deliberada con Seam solo para el camino de agentes. Descripción de la herramienta y `help/work_orders.md` lo documentan. Prueba: `TestConfirmExecutionHeader_RequiredBooleanMustBeExplicit`.

---
## Archivos Creados (Spec 001)

| Archivo | Descripción |
| :--- | :--- |
| `pkg/taxonomy/types.go` | Tipos base: `ErrorCode`, `TypedError`, `RetryMetadata`, prefijos, método `Error()` |
| `pkg/taxonomy/errors.go` | 6 constructores (`NewNotOffered`, `NewNotFound`, `NewEmpty`, `NewContractViolation`, `NewSubstrateUnavailable`, `NewSubstrateUnavailable`) + 3 wrappers verbatim (`WrapXoluNotFound`, `WrapXoluInvalidTransition`, `WrapXoluError`) + helpers `NowRFC3339`, `NextRetryRFC3339` |
| `pkg/taxonomy/errors_test.go` | 20+ tests unitarios: constructores, serialización JSON, wrappers, prefijos |
| `pkg/taxonomy/integration_test.go` | 9 tests de integración dedicados por cada código taxonomía + verbatim + no-colapso |
| `pkg/xolu/client.go` | Interfaz `XoluClient` (Walk, Find, Get, Ping) |
| `pkg/xolu/client_mock.go` | `MockXoluClient` con registro de llamadas |
| `pkg/mcp/transport.go` | Interfaz `MCPTransport` (Send, Receive, Close) |
| `pkg/mcp/transport_mock.go` | `MockMCPTransport` con registro de llamadas |
| `pkg/rpi/admit_score.go` | Interfaz `RPIProvider` (Admit, Score), structs `ToolCandidate`, `ScoredTool` (reescrito en spec 004) |
| `pkg/rpi/providers/admit_all.go` | Proveedor V1 `AdmitAllProvider` (admite todo, score 1.0) |
| `pkg/rpi/providers/static_context_rules.go` | Proveedor V1 `StaticContextRulesProvider` (stub con reglas por tenant/rol) |
| `docs/diagrams/001-taxonomy-sequence.mmd` | Diagrama de secuencia Mermaid con todos los flujos de error tipado |

---
 
## Archivos Creados/Modificados (Spec 002)
 
| Archivo | Descripción |
| :--- | :--- |
| `pkg/exec/probe.go` | Integración con taxonomía: `Check()` retorna `*taxonomy.TypedError` con `SUBSTRATE_UNAVAILABLE` y `RetryMetadata` completo; `ProbeState` añade `AttemptNumber`/`MaxAttempts` |
| `pkg/exec/probe_test.go` | 10 tests unitarios: `Check()` taxonomía, healthy/nil, recovery reset backoff, concurrencia (-race), integración probe down → SUBSTRATE_UNAVAILABLE |
| `pkg/xolu/client_mock.go` | Añadido `ReadyFunc`/`Ready()` para implementar interfaz `Pinger` |
| `docs/diagrams/002-xolu-probe-sequence.mmd` | Diagrama de secuencia Mermaid: arranque, operación normal, fallo→backoff, recuperación, gating tool call |
 
---
 
## Archivos Creados/Modificados (Spec 003)
 
| Archivo | Descripción |
| :--- | :--- |
| `pkg/schema/types.go` | Tipos de dominio: `PrimitiveSchema`, `StateMachine`, `Transition`, `PayloadType`, `Schemas` con tags JSON |
| `pkg/schema/client.go` | Interfaz `SchemaClient` + `XoluSchemaClient` (HTTP con timeouts, consulta a `/api/v1/schemas`, manejo 5xx/JSON inválido) |
| `pkg/schema/loader.go` | `SchemaLoader` completo: `Load` (retry/backoff), `Refresh`, `GetPrimitives`, `Run` (ticker), `Stop`, `swap` atómico con RWMutex |
| `pkg/schema/validation.go` | `ValidateInput` con `gojsonschema` → `ValidationResult` (valid/invalidFields), sin ciclo de imports |
| `pkg/schema/loader_test.go` | 15+ tests unitarios: carga, retry/backoff, max attempts, context cancellation, refresh atómico, diff add/remove, validación (éxito, required, type mismatch, enum, nested), concurrencia (-race) |
| `pkg/schema/client_test.go` | 5 tests: timeout, 5xx, JSON inválido, estructura inesperada, concurrencia loader+refresh |
| `pkg/config/config.go` | Añadidas `MOLU_FRONT_SCHEMA_REFRESH_INTERVAL`, `MOLU_FRONT_SCHEMA_RETRY_FLOOR`, `MOLU_FRONT_SCHEMA_RETRY_CEILING`, `MOLU_FRONT_SCHEMA_MAX_ATTEMPTS`, `MOLU_FRONT_SCHEMA_TIMEOUT` con defaults y validación |
| `pkg/config/config_test.go` | Tests para nuevos defaults y validación (floor > ceiling, maxAttempts negativo) |
| `cmd/molu/main.go` | Wiring: `Load()` al arranque, `Run()` en goroutine, SIGHUP handler → `Refresh()`, registro primitivos sin namespace |
| `pkg/taxonomy/integration_test.go` | Nuevo `TestIntegration_ContractViolation_InvalidInput`: flujo E2E schema validation → `CONTRACT_VIOLATION` con `details.fields[]` (Criterio 2) |
| `pkg/taxonomy/errors_test.go` | Helpers `requireTrue`, `requireFalse` |
| `docs/diagrams/003-schema-reader-sequence.mmd` | Diagrama Mermaid: arranque+retry, carga exitosa, registro MCP, tool call válido, tool call inválido → CONTRACT_VIOLATION, hot-reload SIGHUP, hot-reload intervalo |

---

## Archivos Creados (Spec 005, sesión 14-oct-2026)

| Archivo | Descripción |
| :--- | :--- |
| `pkg/hub/registry.go` | Commit `92355cf`. `ToolRegistration` y `Registry` en memoria, thread-safe (`sync.RWMutex`, índice por publicador + índice plano por nombre). `Register` valida convención de nombres (primitivo sin namespace, dominio `namespace.Nombre`), es idempotente por `(publisher_id, name)` y rechaza con `CONTRACT_VIOLATION` un nombre ya tomado por otro publicador. `Unregister` → `NOT_FOUND` con `details {publisher_id, name}`. `Lookup`/`List` devuelven copias profundas, ordenadas por nombre, `List` nunca retorna `nil`. Cubre RF-2, RF-3, RF-8 y RF-10 |
| `pkg/hub/registry_test.go` | Tests: registro (dominio y primitivo), payloads inválidos, duplicado idempotente, nombre de otro publicador, unregister/not found, listado por publicador y global, catálogo vacío, aislamiento de copias, acceso concurrente (-race) |
| `pkg/hub/publisher_api.go` | Commit `98a5411`. `PublisherAPI` agnóstica de transporte con las herramientas MCP `registry.register`, `registry.unregister`, `registry.list` (`Tools()` entrega descriptores con JSON Schema en orden estable; `Handle(method, params)` despacha). `decodeParams` es estricto (JSON mal formado, no-objeto, datos sobrantes, campos desconocidos o de tipo incorrecto → `CONTRACT_VIOLATION` con el campo infractor). Método desconocido → `NOT_OFFERED`. `registry.list` es vista administrativa sin filtro RPI y devuelve `{"tools":[]}` si está vacío |
| `pkg/hub/publisher_api_test.go` | Tests: register idempotente, violaciones de contrato por tabla, unregister y su `NOT_FOUND`, list administrativo (params vacío/null/`{}`), catálogo vacío, campo desconocido, método no ofrecido, descriptores de `Tools()` |


## Archivos Creados/Modificados (Spec 004, T-004.2 y T-004.3, sesión 16-oct-2026)

| Archivo | Descripción |
| :--- | :--- |
| `specs/004-rpi-admit-score/plan.md` | Plan técnico limitado a T-004.2 y T-004.3. Decisiones: `Admit`/`Score` devuelven `error` (D1), parámetro `actx` (D2), mock en `pkg/rpi` (D3), admit-all devuelve slice nuevo (D4), catálogo vacío → slice vacío no `nil` (D5) |
| `specs/004-rpi-admit-score/tasks.md` | T1–T4 completadas, cada una etiquetada con su tarjeta de Trello |
| `pkg/rpi/admit_score.go` | Tipos de la spec: `ToolCandidate` (+`Primitive`), `AdmitContext {Tenant, Roles, Query}`, `ScoredTool` (+`Rationale`); `RPIProvider` con `Admit/Score(ctx, AdmitContext, ...)`. Definiciones, RF-10 |
| `pkg/rpi/admit_score_test.go` | Nombres JSON de los tipos y embebido de `ToolCandidate` en `ScoredTool` |
| `pkg/rpi/provider_mock.go` | `MockRPIProvider` thread-safe (`AdmitFunc`/`ScoreFunc`, `AdmitCalls`/`ScoreCalls`, `Reset`), estilo `MockXoluClient`. RF-9 |
| `pkg/rpi/provider_mock_test.go` | Delegación, errores, "not implemented", `Reset` y concurrencia (-race) |
| `pkg/rpi/providers/admit_all.go` | `AdmitAllProvider` con firmas nuevas y aserción `rpi.RPIProvider`: `Admit` devuelve copia de todo, `Score` 1.0 conservando orden. RF-5, RF-7, RF-9 |
| `pkg/rpi/providers/admit_all_test.go` | Admite todo, catálogo vacío/`nil`, aislamiento de la entrada, Score 1.0 y orden, concurrencia (-race) |

Merge con spec 007 (`658def3`): `RPIProvider` conserva `SetLogger`/`SetMetrics` de la spec 007; `AdmitWithLogging`/`ScoreWithLogging` adaptados a `AdmitContext`; admit-all y `MockRPIProvider` implementan `SetLogger`, `SetMetrics`, `Logger()`, `Metrics()` (plan D6).

`pkg/rpi/providers/static_context_rules.go` no se tocó: conserva las firmas viejas (compila porque no declara la interfaz) y se adapta en T-004.4. `go test ./...` pasa completo. Con `-race` fallan `pkg/schema` (`TestLoaderConcurrency`) y `pkg/telemetry`/`pkg/telemetry_integration`: carreras preexistentes en `main`, no de la spec 004.

## Archivos Creados/Modificados (Spec 004, T-004.4 y T-004.5, sesión 21-oct-2026)

| Archivo | Descripción |
| :--- | :--- |
| `specs/004-rpi-admit-score/plan.md` / `tasks.md` | Ampliados a T-004.4 y T-004.5 (T5–T9). Decisiones D7 (`static-context-rules` implementa `Score` 1.0/0.0 por RF-6), D8 (claves `"tenant:rol"`), D9 (`rpi.Offer` en `pkg/rpi`) |
| `pkg/rpi/providers/static_context_rules.go` | `StaticContextRulesProvider` adaptado a `RPIProvider`: reglas `"tenant:rol"` → nombres, coincidencia exacta y case-sensitive, denegar por defecto, `Score` 1.0/0.0 con orden estable, telemetría como admit-all. `ParseStaticContextRules` lee el JSON de reglas. RF-5, RF-6, RF-9 |
| `pkg/rpi/providers/static_context_rules_test.go` | Formato de reglas, admisión, tests de rechazo (otra herramienta, tenant, rol, sin roles, tenant vacío, sin reglas, mayúsculas), aislamiento, `Score`, concurrencia (-race) |
| `pkg/rpi/offer.go` / `offer_test.go` | `rpi.Offer`: herramienta excluida por `Admit` → `taxonomy.NewNotOffered(tenant, tool)`; errores del proveedor sin cambios. RF-4 |
| `pkg/rpi_integration/not_offered_test.go` | Integración (Criterio 2): herramienta existente en `hub.Registry` rechazada por `static-context-rules` → exactamente `XOLU-MOLU-FRONT-NOT_OFFERED` (también en JSON); con rol permitido o admit-all se ofrece |

`go test -race ./...` pasa completo (Linux). Leer las reglas desde `MOLU_FRONT_RPI_RULES_FILE`/`MOLU_FRONT_RPI_RULES_JSON` y elegir el proveedor (RF-1) queda para su responsable; `ParseStaticContextRules` ya está disponible para eso. Quién llama a `rpi.Offer` en `tools/call` lo decide la tarjeta de ensamblado del Hub.

## Archivos Creados/Modificados (CI y Herramientas, sesión 15-oct-2026)

| Archivo | Descripción |
| :--- | :--- |
| `.github/workflows/ci.yml` | Workflow de GitHub Actions (`CI - Build & Test`) para verificar compilación (`make build`) y dependencias (`go mod verify`) automáticamente en cada push y pull request a `main`/`master`. |
| `makefile` | Añadido target `inspector` para compilar e iniciar directamente `@modelcontextprotocol/inspector` inyectando las variables de entorno de molu mediante flags `-e` (`MOLU_FRONT_XOLU_URL`, `MOLU_FRONT_XOLU_AUTH_MODE`, `MOLU_FRONT_XOLU_TOKEN_FILE` con ruta absoluta a `.token.dev`). |
| `.gitignore` | Añadido `.token.dev` y `*.dev` para evitar versionar tokens de prueba locales. |
| `README.md` | Creado README principal en la raíz con resumen del proyecto y guía paso a paso para ejecutar con MCP Inspector (vía `make inspector`, `npx` directo con flags `-e`, `go run` y UI web con variables de entorno mínimas requeridas). |
| `docs/README.md` | Actualizado con sección de inicio rápido para MCP Inspector y referencia al README raíz. |


**Pendiente de Spec 005**: `tools/list` con RPI (RF-4, RF-5, RF-6, RF-9), `tools/call` stub `NOT_OFFERED` (RF-7), carga del proveedor RPI y variables `MOLU_HUB_*` (RF-1), wiring MCP en `cmd/`, pruebas de integración de Criterios 2 y 7, diagrama `docs/diagrams/005-*.mmd` y `.pdf`. No existe aún `plan.md` ni `tasks.md` de la spec 005. La interfaz RPI de la spec 004 (T-004.2) ya está disponible para `tools/list`.

---

## Archivos Creados/Modificados (Documentación de Configuración, sesión actual)

| Archivo | Descripción |
| :--- | :--- |
| `docs/configuration.md` | Documentación completa de variables de entorno: Variables de Logging (`MOLU_FRONT_LOG_*`), Telemetría (`MOLU_FRONT_TELEMETRY_*`), Conexión a xolu (`MOLU_FRONT_*`), Schema (`MOLU_FRONT_SCHEMA_*` Spec 003), RPI (`MOLU_FRONT_RPI_*` Spec 004), y Hub (`MOLU_HUB_*` Spec 005). Incluye resumen por ambiente (desarrollo, staging, producción), validación de configuración y cheatsheet. Dependencias: specs 003, 004, 005, 006, 007. |

---

## Archivos Creados (Spec 007)

| Archivo | Descripción |
| :--- | :--- |
| `specs/007-telemetry-and-observability/spec.md` | Especificación funcional EARS con 14 RF: logging 4 dominios (sistema, aplicación, seguridad, red/acceso), correlación request_id (ULID/UUID v7) + trace_id (W3C traceparent), rotación por tamaño/tiempo, security log append-only flush síncrono, health/metrics en puerto 9090, propagación headers a xolu, ADR-007 |
| `specs/007-telemetry-and-observability/plan.md` | Plan técnico: 20+ archivos Go (`pkg/telemetry/*`, integración en `pkg/xolu`, `pkg/rpi`, `cmd/molu`), modelos/contratos, mapeo RF→implementación, decisiones técnicas (ADR-007), matriz de tests unitarios/integración/concurrencia |
| `specs/007-telemetry-and-observability/tasks.md` | 30 micro-tareas TDD (T1–T30) con criterios de aceptación "rojo→verde", cubriendo todos los RF y entregables de documentación |
| `pkg/telemetry/types.go` | Tipos base: `LogDomain` (system/application/security/network), `LogLevel`, `LogEntry` con campos base obligatorios, `RequestContext` con correlation IDs, `RetryMetadata` (reutiliza de taxonomy) |
| `pkg/telemetry/logger.go` | Interfaz `Logger` + implementación `zerologLogger` con 4 dominios, `WithContext`/`WithFields`, niveles configurables, security log flush síncrono, rotación integrada |
| `pkg/telemetry/logger_test.go` | 10 tests unitarios: JSON/console format, niveles, dominios, security sync, WithContext, WithFields, Level getter/setter, zero-alloc benchmark |
| `pkg/telemetry/rotation.go` | `LogRotator` con rotación por tamaño (configurable MB) + tiempo (días), compresión gzip async, limpieza por antigüedad, concurrencia segura (mutex), no pérdida de datos |
| `pkg/telemetry/rotation_test.go` | 6 tests: rotación por tamaño/tiempo, retención, compresión, concurrencia (-race), no pérdida de datos |
| `pkg/telemetry/metrics.go` | Interfaz `Metrics` + implementación Prometheus: contadores peticiones (component/method/tool/code), histogramas latencia (component/method), contadores errores (component/code), handler `/metrics` |
| `pkg/telemetry/metrics_test.go` | 4 tests con registry custom: contadores, histogramas, handler, multi-componente |
| `pkg/telemetry/health.go` | Interfaz `Health` + implementación: `/healthz` (ready/live), estado xolu basado en último ping exitoso (cache 30s), devuelve 503 si stale >30s |
| `pkg/telemetry/health_test.go` | 5 tests: ready/live inicial, xolu available/unavailable, métodos Ready/Live, cache TTL |
| `pkg/telemetry/middleware.go` | Middleware MCP: genera `request_id` (ULID), extrae/propaga `trace_id`/`span_id` (W3C traceparent), parsea method/tool del body JSON, setea headers `X-Request-ID`, `X-Trace-ID` en respuesta. **Ahora también**: volca trazas JSON estructuradas para cada petición/response MCP al dominio `network` (RF-2, RF-4) con `timestamp`, `level`, `component`, `request_id`, `trace_id`, `span_id`, `method`, `tool`, `latency_ms`, `status`. |
| `pkg/telemetry/middleware_test.go` | 6 tests: request_id (ULID), traceparent extraction/generation, propagación context, method/tool extraction, response headers |
| `pkg/telemetry/config.go` | Estructuras `Config` + `DefaultConfig` + `LoadConfigFromEnv`: todas las variables `MOLU_FRONT_LOG_*`, `MOLU_FRONT_TELEMETRY_*`, `MOLU_FRONT_SECURITY_LOG_*` con defaults y validación |
| `pkg/telemetry/config_test.go` | 4 tests: defaults, env parsing, validación (format/level/component/ports), telemetry defaults |
| `pkg/xolu/client.go` | `HTTPXoluClient` con logging integrado: `Walk`/`Find`/`Get`/`Ping` loggean latencia y código taxonomía, `Ready` para probe apuntando a `GET /ready` (endpoint oficial de readiness de xolu en Spec 002), inyección de `Logger` y `Metrics` |
| `pkg/rpi/admit_score.go` | Helpers `AdmitWithLogging`/`ScoreWithLogging`: log aplicaciones/seguridad con latencia, decision DENY si Admit vacío, integración con `Logger` y `Metrics` opcionales |
| `cmd/molu/main.go` | Wiring completo: `Logger`, `Metrics`, `Health`, servidor telemetry HTTP en puerto 9090 (`/metrics`, `/healthz`), `xolu.HTTPXoluClient` con logger/metrics, probe con `Ready`, health check periódico xolu, graceful shutdown |
| `pkg/telemetry_integration/integration_test.go` | 6 tests de integración: flujo MCP completo (4 dominios + métricas), error taxonomía + request_id, security auth DENY, xolu unavailable + health 503, shutdown, rotación bajo carga (-race) |
| `docs/deployment/007-telemetry-deployment.md` | Despliegue: orden tolerado, puertos (MCP 8080 / telemetry 9090), reintentos backoff, transportes stdio/streamable-http, verificaciones post-despliegue |
| `docs/configuration/007-telemetry-config.md` | Configuración: lista exhaustiva `MOLU_FRONT_LOG_*`, `MOLU_FRONT_TELEMETRY_*`, `MOLU_FRONT_SECURITY_LOG_*`, `MOLU_FRONT_XOLU_*`, defaults y justificación operativa por ambiente |
| `docs/runbook/007-telemetry-runbook.md` | Runbook: diagnóstico por 4 dominios, correlación request_id/trace_id (ULID/W3C), códigos taxonomía en logs, procedimiento SUBSTRATE_UNAVAILABLE, métricas Prometheus, health check, rotación |
| `docs/diagrams/007-telemetry-sequence.mmd` | Diagrama secuencia: petición MCP → middleware → 4 dominios + métricas + health check |
| `docs/diagrams/007-telemetry-error-sequence.mmd` | Diagrama error taxonomía: NOT_FOUND → correlación request_id en details + log network/error + métrica error |
| `docs/diagrams/007-telemetry-health-metrics.mmd` | Diagrama health/metrics: scrape /metrics, health check cache 30s, ping periódico xolu, backoff arranque |

---243

## Archivos Creados / Modificados (Spec 006 & Endpoints Xolu, sesión 16-oct-2026)

| Archivo | Descripción |
| :--- | :--- |
| `specs/005-catalog-and-hub/spec.md` | Actualizado para alinear contratos de primitivos sin namespace (`get`, `find`, `walk`) con operaciones reales y clarificar que el Hub no invoca a xolu (Eje 1: Qué se ofrece), delegando la ejecución a molu frontal. |
| `specs/006-mcp-server-stdio/spec.md` | Actualizado RF-3 y HU-2 con el mapeo exacto de los tres primitivos reales contra xolu (`GET /api/v1/{entity}/{id}`, `GET /api/v1/{entity}` / `POST /api/v1/oql/query`, `POST /api/v2/fsm/machine/{id}/walk` / `GET /api/v1/graph/...`) y mapeo a taxonomía tipada (`NOT_FOUND`, `EMPTY`, `INVALID_TRANSITION`). |
| `specs/006-mcp-server-stdio/plan.md` | Detallado `SubstrateExecutor`, enriquecido diagrama Mermaid con las 3 ramas de despacho a xolu y manejo de respuestas tipadas. |
| `specs/006-mcp-server-stdio/tasks.md` | T3 actualizada para validar contratos y ejecutar los tres primitivos reales de xolu (`get`, `find`, `walk`). |
| `pkg/mcp/server.go` | Implementación del servidor MCP: interfaces `PrimitiveProvider`, `HealthChecker`, `SubstrateExecutor`, loop JSON-RPC 2.0 sobre `stdio`, `HandleListTools` con formateo de herramientas sin namespace, fallback a `StandardPrimitives()`, `handleCallTool` con gating de salud `SUBSTRATE_UNAVAILABLE` (T3, RF-4), validación de existencia `NOT_OFFERED` (T3, RF-5), validación de contratos `CONTRACT_VIOLATION` con campos infractores (T4, RF-3), enrutamiento de ejecución y mapeo a taxonomía tipada (`NOT_FOUND`, `EMPTY`, `INVALID_TRANSITION` verbatim) (T5, RF-3), `ServeStdio` (RF-1, RF-2). En T6: `UpdatePrimitives()` con `sync.RWMutex` atómico, `SetOutput()`, `NotifyToolsListChanged()` emitiendo `notifications/tools/list_changed`, serialización protegida `writeMu` en `HandleMessage`, `NotifyToolsListChanged` y `Serve` (RF-6, RF-7, RF-8). |
| `pkg/mcp/primitives.go` | T2 (Spec 006): Definición de los 13 primitivos genéricos de xolu (§5.1: `describe`, `get`, `list`, `create`, `update`, `query`, `walk`, `machine_state`, `machine_history`, `cal_check`, `cal_openings`, `cal_propose`, `cal_confirm`) con JSON Schema Draft 2020-12, funciones `StandardPrimitives()`, `GetStandardPrimitive()`, `IsStandardPrimitive()` (RF-2, RF-8). |
| `pkg/mcp/primitives_test.go` | T2 (Spec 006): Tests unitarios verificando los 13 primitivos, tipos y propiedades de sus esquemas, ausencia estricta de namespace y neutralidad de dominio (RF-2, RF-8). |
| `pkg/mcp/server_test.go` | Tests unitarios para `initialize`, `tools/list` con esquemas, catálogo vacío, exposición de los 13 primitivos estándar (RF-1, RF-2); `tools/call` con `SUBSTRATE_UNAVAILABLE` (T3, RF-4), `NOT_OFFERED` (T3, RF-5), violaciones de contrato en tabla para múltiples primitivos `CONTRACT_VIOLATION` (T4, RF-3), tests T5 dedicados para entidades (`get` 404 → `NOT_FOUND`, `list` vacío → `EMPTY`, `create`, `update`), FSMs (`walk` rechazo de guarda → `INVALID_TRANSITION` verbatim, `machine_state` 404 → `NOT_FOUND`, `machine_history` vacío → `EMPTY`), consultas (`query` vacío → `EMPTY`), calendarios (`cal_check`, `cal_openings` vacío → `EMPTY`, `cal_propose`, `cal_confirm` 404 → `NOT_FOUND`) y `describe`. En T6: `TestServer_UpdatePrimitives_Notification` (notificación MCP `notifications/tools/list_changed`) y `TestServer_Concurrency` (concurrencia intensiva de lectura, llamada y actualización de herramientas bajo `-race`) (RF-6, RF-7, RF-8). |
| `pkg/mcp/server_e2e_test.go` | T7 (Spec 006): Test de integración punta a punta simulando el transporte `stdio` mediante `io.Pipe`, verificando ciclo de vida MCP completo (`initialize`, `tools/list` con los 13 primitivos estándar sin namespace, `tools/call` para múltiples primitivos contra `HTTPXoluClient` mockeado con mapeo a taxonomía tipada y hot-reload emitiendo `notifications/tools/list_changed`). (RF-1, RF-6). |
| `pkg/xolu/client.go` | T7 (Spec 006): Implementación de `Execute(ctx, primitive, args)` en `*HTTPXoluClient` satisfaciendo la interfaz `mcp.SubstrateExecutor` para los 13 primitivos genéricos (§5.1) hacia xolu REST/FSM/OQL/calendarios, con extracción de códigos de error de xolu o 404/500 hacia taxonomía y telemetría de latencia/métricas. |
| `pkg/xolu/client_test.go` | T7 (Spec 006): Tests unitarios para `Execute` con servidor HTTP de prueba simulando endpoints de xolu para entidades, FSM, consultas OQL, calendarios y mapeo de errores (`NOT_FOUND`, `INVALID_TRANSITION`, `SUBSTRATE_UNAVAILABLE`). |
| `pkg/xolu/client_mock.go` | T7 (Spec 006): Añadido `ExecuteFunc` e implementación de `Execute` en `MockXoluClient`. |
| `cmd/molu/main.go` | Conexión e instanciación de `mcp.NewServer()`, inyección de `Executor: xoluClient` (T7, RF-1), inicio de `ServeStdio(ctx)` en background, actualización de primitivos en `SIGHUP` emitiendo notificaciones `notifications/tools/list_changed` (RF-6), fallback de `loaderProvider` a `StandardPrimitives()` si xolu no devuelve primitivos. |
| `pkg/telemetry/logger.go` | Redirección de logs de consola/fallback de `os.Stdout` a `os.Stderr` para preservar el canal JSON-RPC puro en `stdio`. Protección con `sync.Once` de variables globales de `zerolog` para eliminar data races en pruebas paralelas. |
| `pkg/telemetry/middleware.go` | Generación de ULID con `crypto/rand.Reader` concurrente (eliminó data race de `ulid.DefaultEntropy`). |
| `pkg/schema/loader_test.go` & `client_test.go` | `MockSchemaClient` protegido con `sync.RWMutex` y método thread-safe `SetSchemas` (eliminó data race en `TestLoaderConcurrency`). |

---

## Spec 005 — T-005.4 «Ensamblar Hub con RPI y Transporte MCP» (sesión 23-oct-2026)

Plan en `specs/005-catalog-and-hub/tasks.md` (T1–T3). Dependencias cumplidas: `rpi.RPIProvider` (T-004.2) y `Registry`/`PublisherAPI` (T-005.2/3).

| Tarea | Estado | Archivos |
| :--- | :--- | :--- |
| **T1** `hub.Discovery` (catálogo → Admit → Score) | **Hecha** (`go test -race ./...` en verde) | `pkg/hub/discovery.go`, `pkg/hub/discovery_test.go` |
| **T2** `tools/list` de MCP consulta `hub.Discovery` | **Hecha** (`go test -race ./...` en verde) | `pkg/mcp/server.go`, `pkg/mcp/server_hub_test.go` |
| **T3** Wiring en `cmd/molu` + integración Criterio 7 | **Hecha** (`go test -race ./...` en verde; **T-005.4 completa**) | `pkg/config/config.go` (+test), `pkg/hub/rpi_provider.go` (+test), `pkg/hub_integration/tools_list_test.go`, `cmd/molu/main.go` |

`Discovery.ListTools(ctx, AdmitContext)`: tenant vacío → `CONTRACT_VIOLATION` (`fields: ["tenant"]`, sin consultar al proveedor, RF-9); nada admitido o catálogo vacío → `EMPTY` (RF-4); lo no admitido se omite sin rastro (RF-5); orden por score del proveedor (RF-6); errores del proveedor sin cambios.

**Decisiones confirmadas (23-oct-2026)**: `tenant`, `roles` y `query` llegan en los `params` de `tools/list` (spec 005), no por configuración; los primitivos de xolu no cambian en esta tarjeta. `docs/molu-part3-hub.md` dice «un hub por tenant»; si más adelante el tenant pasa a ser fijo por proceso, el cambio es local a T2/T3 y `Discovery` no se toca.

**T2 — contrato de `tools/list` con Hub**: `ServerConfig.Discovery` (interfaz `ToolDiscoverer`, la implementa `*hub.Discovery`). Con Discovery configurado, `tools/list` sirve el catálogo filtrado por RPI en orden de score; sin Discovery, el comportamiento anterior no cambia. `params` aceptan `tenant`, `roles`, `query` y el `cursor` estándar de MCP (ignorado); params mal formados → `CONTRACT_VIOLATION` (`fields: ["params"]`). Los errores tipados viajan completos en `error.data` (código y `details` intactos): `CONTRACT_VIOLATION` → JSON-RPC `-32602`, el resto de los tipados (p. ej. `EMPTY`) → `-32000`; un error no tipado → `-32603`.

**T3 — configuración y wiring**: `MOLU_HUB_RPI_PROVIDER` (`admit-all` | `static-context-rules`), `MOLU_HUB_RPI_RULES_FILE` y `MOLU_HUB_RPI_RULES_JSON` (excluyentes; el proveedor `static-context-rules` exige una de las dos; reglas sin proveedor o proveedor desconocido → error de configuración al arrancar). `hub.NewRPIProvider(name, rulesFile, rulesJSON)` construye el proveedor. **Sin `MOLU_HUB_RPI_PROVIDER` el descubrimiento queda desactivado** y `tools/list` sigue sirviendo los primitivos de xolu (desvío consciente de la spec 005, que propone `admit-all` por defecto, para no cambiar el comportamiento actual). Criterio 7 demostrado en `pkg/hub_integration`: el mismo catálogo y el mismo solicitante dan listas distintas solo por cambiar la config; también cubre `EMPTY` y `CONTRACT_VIOLATION` vía `tools/list` (Criterio 2).

**Pendiente tras T-005.4**: (1) el `Registry` de `cmd/molu` nace vacío y no hay camino MCP para publicar: `PublisherAPI` no está expuesta por ningún transporte (`tools/call` no existe aún), así que con el descubrimiento activado `tools/list` devuelve `EMPTY` hasta que se resuelva; (2) `tools/call` stub `NOT_OFFERED` (RF-7); (3) variables `MOLU_HUB_*` restantes de la spec 005 (transporte, puerto, auth, timeouts, logs); (4) diagrama `docs/diagrams/005-*.mmd`/`.pdf`; (5) documentar las variables nuevas en la guía de variables de entorno (Épica 9). Desbloquea T-007.2, T-008.2 y T-008.3.

---

## Hallazgo: `schema-reader` (Spec 003) no coincide con xolu real (verificado 23-oct-2026)

Probado con xolu **v0.30.44** (la más reciente; `Downloads/xolu-main`, compilada y levantada en local) y `bin/molu`:
- `GET /ready` → `{"status":"ready"}` (compatible con la sonda).
- `GET /api/v1/schemas` → `{"count":0,"schemas":[]}`: solo la lista de tipos de entidad con schema registrado (`[{"name":"asset"}, ...]`). `pkg/schema` espera `{"primitives":[...],"stateMachines":[...],"payloadTypes":[...]}`.
- Consecuencia: contra xolu real molu arranca sin error, pero `tools/list` (sin Hub) devuelve `[]` en vez de `walk`/`find`/`get`. Las pruebas con xolu falso lo ocultaban.
- Contexto: `docs/molu-part2-mcp-frontend.md` describe un «mapa semántico» armado desde varias rutas de xolu (schemas de entidades, FSM, generadores, eventos) y 13 herramientas fijas; el spec 003 (endpoint único con `primitives`) parece un diseño anterior que el spec 006 reemplaza. **Por confirmar con el equipo** (tarjeta «Ejecución de Primitivos», en progreso). No se tocó `pkg/schema`.
- Slack (canal del equipo, 19-oct): se eligió la propuesta A (capa externa del servidor MCP exponiendo primero las funciones nativas de xolu); las funciones de Seam se integran después.


## Verificación de `tools/call` contra xolu real v0.30.44 (24/25-oct-2026)
- **Requisito de xolu:** `/api/v2` está apagado por defecto. Para FSM hay que arrancar xolu con `XOLU_API_V2_ENABLED=true` y para calendario además `XOLU_CAL_ENABLED=true`.
- **Corregido:** las rutas `cal_*` de `HTTPXoluClient.Execute` eran `/api/v1/cal/*` y las reales son `/api/v2/cal/*` (`pkg/xolu/client.go`, `client_test.go`, `specs/006-.../spec.md` y `plan.md`). Tests de `pkg/xolu` y `pkg/mcp` en verde.
- **Corregido (T9.1, spec 006):** `doRequest` entiende el sobre anidado `{"error":{"code","message","status"}}` de xolu. Un 404 sale como `*xolu.HTTPError` (con `HTTPStatus()`), otros errores con código salen como `TypedError` con el código de xolu verbatim; `handleCallTool` mapea 404 a `NOT_FOUND` también en `walk` y `machine_history`. Verificado contra xolu real; `go test -race ./...` en verde.
- **Corregido (T9.5 y T9.2):** `list` ahora respeta `limit`, `offset` y `filter` (xolu usa `page`/`per_page` con máximo 100 y toma el resto de parámetros como filtros); `isEmptyCollection` reconoce la clave `data` de xolu. Los fixtures `items` de los tests se cambiaron al formato real. `go test -race ./...` en verde; probado contra xolu real y con un agente (Claude Code `-p` con molu como único servidor MCP).
- **Corregido (T9.3):** `HTTPXoluClient.Execute` adapta de forma transparente los parámetros de `cal_check`, `cal_openings`, `cal_propose` y `cal_confirm` para satisfacer las firmas reales de xolu (`calendar_id` a partir de `calendars[]`, `span: {start, end}`, `duration_ms` en milisegundos desde ISO `PT1H`, y `booking_id`).
- **Ejemplos cargados para Inspector MCP:** Se agregaron valores `"default"`, `"examples"` y descripciones en los esquemas JSON de los 13 primitivos en `pkg/mcp/primitives.go`, permitiendo que `@modelcontextprotocol/inspector` (`make inspector`) precargue los formularios con datos válidos de prueba (`person`, `skill`, OQL, FSM) listos para ejecución inmediata.
- **Resuelto (T9.6, decisión del 25-oct):** los fallos de `tools/call` se devuelven como resultado MCP `isError: true` con el error tipado como JSON en `content[0].text`, porque en `error.data` el agente solo veía el mensaje. Siguen como error JSON-RPC los fallos de protocolo (`params` mal formados, método desconocido, JSON inválido) y los errores de `tools/list` con Hub. Cambio en `pkg/mcp/server.go` (`executeTool`, `toolErrorResult`); tests nuevos en `server_iserror_test.go` y asserts viejos migrados. Verificado con un agente: lee los tres códigos. Sin commit.
- **Pendiente:**
  - `query` con `LIMIT n` devolvió `XOLU-QL004` en xolu; sin `LIMIT` funciona.
  - T9.3 sigue abierta tras verificar el commit `1f1edab` contra xolu real: `cal_confirm` usa `room-a` por defecto, `PT30M` se interpreta como 1 h, solo se usa el primer calendario y no hay tests (detalle en `tasks.md`). Un 500 de xolu se informa como `SUBSTRATE_UNAVAILABLE`.
  - `CONTRACT_VIOLATION` nombra el campo ausente como `(root)` en vez de `id`.

## `describe` con `scope` y `name` (Spec 006, T9.4; sesión 26-oct-2026)
Hecha, sin commit. `describe` ya no devuelve `/api/v1/schemas` (vacío con las semillas); arma el mapa semántico de la Parte 2 leyendo xolu en vivo. Detalle de comportamiento y límites en `specs/006-mcp-server-stdio/tasks.md` (T9.4).

| Archivo | Cambio |
|---------|--------|
| `pkg/xolu/describe.go` | Nuevo. `executeDescribe` (scopes `entities`, `machines`, `generators`, `events`, por defecto `all`; `name` sin distinguir mayúsculas; `unavailable` para grupos que xolu no ofrece en `all`; `NOT_FOUND` y `CONTRACT_VIOLATION` tipados). Rutas: `/api/v1/entities`, `/api/v1/schema/{entity}`, `/api/v2/fsm/def[/{id}]`, `/api/v2/gen/seq`, `/api/v2/event/def` |
| `pkg/xolu/describe_test.go` | Nuevo. 11 tests con un xolu falso con las formas reales (TDD: primero en rojo) |
| `pkg/xolu/client.go` | `Execute`: `describe` se despacha a `executeDescribe` |
| `pkg/xolu/client_test.go` | El falso xolu de `TestHTTPXoluClient_Execute_CalendarsAndDescribe` sirve `/api/v1/entities` en vez de `/api/v1/schemas` |
| `specs/006-mcp-server-stdio/tasks.md` | T9.4 marcada `[x]` |

- Verificado por MCP contra xolu real v0.30.44: `scope` por defecto (20 entidades, 2 máquinas), `name`, `NOT_FOUND`, `CONTRACT_VIOLATION`, y esquema incrustado tras promover `regions`. `go test -race ./...` en verde.
- Hallazgo: el `schema-reader` (spec 003, `pkg/schema`) sigue sin coincidir con xolu y **no se tocó**; `describe` ya no depende de él. Decisión sobre la spec 003 sigue por confirmar con el equipo.
- Límite: las semillas de Seam no registran esquemas, por lo que `describe` muestra `has_schema: false`. xolu rechaza `POST /api/v1/schema/{entity}` si la entidad ya tiene filas (409 `XOLU-ST009`): hay que registrar antes de sembrar, o promover con `POST /api/v1/entities/promote/strict/{entity}` con el esquema en el cuerpo. Se pide al equipo de Seam (mensaje redactado para Horacio, 26-oct-2026; sin enviar ni respuesta).
- **T9.7 (misma sesión): `describe` con `name` incluye `suggestion`** para entidades sin esquema, tomada de la ruta de xolu `GET /api/v1/entity/{type}/schema-suggestion` (descubierta en `pkg/server/schema_promotion_handlers.go` de xolu; solo SQLite). Va marcada `inferred: true` y nunca como `schema`; no se pide sin `name` (una petición por entidad); si xolu no puede, `suggestion_unavailable`; un 5xx se propaga. Ejemplo real: `assets` → 26 campos, 18 obligatorios. Archivos: `pkg/xolu/describe.go` (`addSuggestions`) y 4 tests nuevos en `pkg/xolu/describe_test.go`. Es una conjetura: los `enum` salen de los valores vistos y un campo presente en pocas filas sale opcional. Con T9.7 el problema de los campos queda cubierto sin depender de Seam; los esquemas registrados siguen siendo lo ideal.
- Pendiente menor: con `name` y un grupo no disponible (p. ej. `/api/v2` apagado) sin coincidencias, el resultado es `NOT_FOUND` y no menciona qué grupo no se pudo leer.
- `gofmt -l pkg/` lista muchos archivos que ya estaban sin formatear (no son de esta tarea); los nuevos y `client.go` están limpios.

## Calendario: T9.3 (Spec 006; sesión 28-oct-2026)
Hecha, sin commit. Detalle de decisiones y límites en `specs/006-mcp-server-stdio/tasks.md` (T9.3). El código del calendario sale de `Execute` a `pkg/xolu/calendar.go`.

| Archivo | Cambio |
|---------|--------|
| `pkg/xolu/calendar.go` | Nuevo. `executeCalendar`: sin calendario por defecto en `cal_confirm`; `duration` ISO 8601 (`PT30M`...) y violación si no se lee; `cal_check` con varios calendarios los intersecta y nombra los bloqueantes; `cal_openings`/`cal_propose` rechazan más de uno |
| `pkg/xolu/calendar_test.go` | Nuevo. 11 tests con un xolu falso con las formas reales (primero en rojo) |
| `pkg/xolu/client.go` | `Execute` despacha `cal_*` a `executeCalendar`; se quitaron los 4 casos inline |
| `pkg/mcp/server.go` | `NOT_FOUND` nombrando el calendario en `cal_check`/`cal_openings`/`cal_propose` (`firstCalendar`) |
| `pkg/mcp/primitives.go` | `cal_confirm`: `calendar_id` obligatorio (se aparta del §5.1.13) |
| `pkg/mcp/server_test.go`, `pkg/mcp/primitives_test.go`, `pkg/xolu/client_test.go` | 2 tests nuevos; se ajustaron los que usaban el comportamiento anterior |
| `specs/006-.../spec.md`, `tasks.md` | `cal_confirm` y T9.3 |

- Verificado por MCP contra xolu real v0.30.44 y `go test -race ./...` en verde.
- Hallazgos nuevos: xolu trabaja con un calendario por petición y no busca reservas por id; **no valida que el `bearer` exista** (cualquier valor distinto de 0 permite confirmar), así que el `bearer: 1` por defecto de `cal_propose` es un valor arbitrario de la demo (sigue ahí, decisión pendiente).
- Sigue abierto: `default`/`examples` de `primitives.go` con valores de la demo (`VH-001`, `bk-1001`, `assets`...), el 500 de xolu informado como `SUBSTRATE_UNAVAILABLE`, y `(root)` en lugar del campo en `CONTRACT_VIOLATION`.

## Spec 006 — T9.8: `XOLU-VL001` como `CONTRACT_VIOLATION` tipado (sesión 30-nov-2026)
- `pkg/xolu/client.go`: `parseXoluError` tolera `details` como slice, objeto o string (antes fallaba al esperar `map[string]any` sobre el array `["campo: motivo"]` de `XOLU-VL001` y devolvía texto plano); en `Execute` para `create` y `update`, `contractViolationFromXolu` mapea `XOLU-VL001` a `XOLU-MOLU-FRONT-CONTRACT_VIOLATION` con `details.fields`, `details.tenant` (desde `RequestContext`), `details.tool`, `details.xolu_code`, `details.xolu_message` y `details.xolu_details` verbatim sin fallar ante formatos de `details` desconocidos. Otros 400 con código de xolu siguen pasando verbatim.
- Tests: `TestHTTPXoluClient_Execute_ValidationFailed_VL001` (`pkg/xolu/client_test.go`), `TestServer_E2E_Stdio_CreateUpdateValidationFailed` (`pkg/mcp/server_e2e_test.go`) y verificación por MCP stdio con `bin/molu` contra xolu real (semilla 01 `--schemas`, 20 esquemas cargados, `create` y `update` sobre `assets` con `brand_id: "abc"`). `go test -race ./...` y `go vet ./...` en verde. Siguiente paso en Spec 006: **T8** (diagrama de secuencia y documentación operativa).

## Herramientas de desarrollo (25-oct-2026)
- `scripts/levantar-xolu.sh` (+ `make xolu-up` / `make xolu-down`): compila y arranca un xolu local con `XOLU_API_V2_ENABLED` y `XOLU_CAL_ENABLED`, y carga una semilla de Seam (por defecto la 01, Constructec). Opciones: `--seed 01..06`, `--reset`, `--no-seed`, `--port`, `stop`, `status`. Estado en `.dev-xolu/` (ignorado por git).
- Hay un script por sistema (26-oct-2026), con las mismas opciones:
  - `scripts/levantar-xolu.sh`: base (Linux). Usa `setsid`, que macOS no trae, así que **falla en macOS** (`nohup: setsid: No such file or directory`). Puerto por defecto 9090 (la cabecera todavía dice 9191).
  - `scripts/levantar-xolu-windows.sh`: Git Bash (`.exe`, `Scripts/` en el venv, `py -3`, `-X utf8`, `setsid` opcional). Puerto por defecto 9090.
  - `scripts/levantar-xolu-macos.sh`: copia del base con `setsid` opcional y la misma búsqueda de carpetas que el de Windows. Puerto por defecto **9191** porque `molu` abre sus métricas en el 9090 y chocaría. Probado en macOS: arranque, idempotencia, `stop`/`status`, carga desde cero de la semilla 01 y semilla 05 en otro puerto, y FSM v2 inicializadas.
- El `makefile` elige el script con `uname -s` (`Darwin` → macOS, `MINGW*/MSYS*/CYGWIN*` → Windows, otro → base); se fuerza con `XOLU_SCRIPT=`. Solo se verificó la rama de macOS; las de Windows y Linux no se ejecutaron. `make inspector` usa 9090 por defecto: en macOS hay que pasar `XOLU_URL=http://127.0.0.1:9191`.
- Necesita el código de xolu y las semillas de Seam, que no están en este repo: los busca en `../SEAM-CURE/` (el de Windows y el de macOS también en `SEAM-CURE/` dentro del repo) o se indican con `XOLU_SRC` (o `XOLU_BIN`) y `SEEDS_DIR`.
- Semillas: probadas la 01 (Constructec) y la 05 (Fairborne) en macOS. La 05 parece la 01 traducida al inglés (mismas cantidades y tipos, otros nombres y logins: `admin@fairborne-equipment.example` / `letsgetstarted`); `SEEDS-CATALOGO.md` solo documenta la 01 a la 04. No se probó `molu` contra la 05.
- Pendiente: un compañero (Gaston) reportó que la semilla no carga en su máquina; falta su `.dev-xolu/seed-<puerto>.log`. **Parche del 1-dic-2026 (hipótesis, sin reproducir en la máquina de desarrollo):** los tres scripts (`levantar-xolu*.sh`) comprobaban `python3 -c "import bcrypt, requests"` pero ejecutaban la semilla con `python3 -I`, que ignora los paquetes de `pip install --user`: la comprobación pasaba y la semilla fallaba. Ahora la comprobación usa `-I`, un venv a medias se recrea desde cero, `pip install` ya no se silencia (log en `.dev-xolu/pip-install.log`) y el error de la semilla sugiere `--reset`. Si sigue fallando, pedir su `seed-<puerto>.log` y su `pip-install.log`.

---

## Extensión: Contadores de Errores Tipados (Spec 007 — Error Metrics) — 25-oct-2026

**Objetivo**: Exponer contadores agregados Prometheus (`molu_errors_total{component="molu-front", code="<CÓDIGO>"}`) para cada uno de los 6 códigos de la taxonomía cuando el servidor MCP los emite.

**Decisión**: Implementado bajo **Spec 007** (telemetry-and-observability) porque la infraestructura de métricas ya existía allí y es coherente con la observabilidad.

### Archivos modificados

| Archivo | Cambio |
|---------|--------|
| `pkg/mcp/server.go` | +Campo `Metrics telemetry.Metrics` en `ServerConfig` y struct `Server`; +helper `incError(code)` que usa `taxonomy.StripPrefix` para obtener código base; +7 llamadas a `s.incError()` en `executeTool` (uno por cada código taxonomía) |
| `pkg/mcp/server_test.go` | +7 tests: `TestServer_MetricsConfig`, `TestServer_ErrorMetrics_SubstrateUnavailable`, `TestServer_ErrorMetrics_NotOffered`, `TestServer_ErrorMetrics_ContractViolation`, `TestServer_ErrorMetrics_NotFound`, `TestServer_ErrorMetrics_InvalidTransition`, `TestServer_ErrorMetrics_Empty` |
| `cmd/molu/main.go` | +Inyección `Metrics: metrics` en `mcp.ServerConfig` |

### Puntos de instrumentación en `executeTool`

1. **Health check falla** → `SUBSTRATE_UNAVAILABLE`
2. **`!isToolOffered`** → `NOT_OFFERED`
3. **Validación schema (proveedor/fallback)** → `CONTRACT_VIOLATION`
4. **Mapeo 404** → `NOT_FOUND` (casos: `get`, `machine_state`, `cal_confirm`, `machine_history`, `walk`)
5. **Guarda FSM (walk)** → `INVALID_TRANSITION`
6. **`isEmptyCollection`** → `EMPTY` (casos: `list`, `query`, `machine_history`, `cal_openings`)

### Detalles técnicos

- **Código base**: `taxonomy.StripPrefix(te.Code)` convierte `XOLU-MOLU-FRONT-CONTRACT_VIOLATION` → `CONTRACT_VIOLATION`, `XOLU-INVALID_TRANSITION` → `INVALID_TRANSITION`
- **Componente**: `telemetry.ComponentMoluFront` (`"molu-front"`)
- **Solo errores**: Por decisión, no se cuentan peticiones exitosas (`OK`), solo errores

### Tests de validación

Todos los 6 tests de integración pasan:
```bash
go test -v ./pkg/mcp/... -run "TestServer_ErrorMetrics"
# PASS: SubstrateUnavailable, NotOffered, ContractViolation, NotFound, InvalidTransition, Empty
```

### Suite completa
```bash
go test ./...  # Todo en verde
```

### Pendiente
- T46: Este registro en MEMORY.md ✓

## Actualización de README.md (sesión actual)
- **Descripción**: Se añadió sección "Primitivas del Sistema" con las 13 primitivas genéricas contra xolu, enfatizando su neutralidad de dominio y que nunca llevan namespace.
- **Guía de ejecución multiplataforma**: Se mejoró la sección "Comandos Principales" con instrucciones claras por SO (Linux, macOS, Windows) para compilar y ejecutar el programa, incluyendo variables de entorno requeridas y scripts de xolu por plataforma.
- **Archivo modificado**: `readme.md` (líneas 110-149 aproximadamente).

---

## Entorno Local y Herramientas de Desarrollo

### Actualización de Datos Precargados para MCP Inspector (Semilla 01 — Constructec)
- **Alineación con datos reales de la semilla 01 (`seed-01-constructec.py`)**:
  - Se actualizaron los esquemas JSON de los 13 primitivos en `pkg/mcp/primitives.go` para que `@modelcontextprotocol/inspector` precargue valores válidos y reales del sustrato:
    - `describe`: `scope: "all"`, `name: ""` (con ejemplos de scope `entities` y `name: "assets"`).
    - `get`: `entity_type: "assets"`, `id: 1` (devuelve Excavadora CAT 320 GC — EXC-001).
    - `list`: `entity_type: "assets"`, `filter: {"status": "active"}`.
    - `create`: `entity_type: "brands"`, `data: {"code": "VOL", "name": "Volvo"}`.
    - `update`: `entity_type: "assets"`, `id: 1`, `changes: {"criticality": "Alta"}`.
    - `query`: `language: "oql"`, `query: "SELECT id, name, status, criticality FROM assets WHERE status = 'active'"`.
    - `walk`: `machine_id: "1"`, `input: "qr_scan"` (transiciona la FSM entre `disponible` y `en_uso`).
    - `machine_state`: `machine_id: "1"`.
    - `machine_history`: `machine_id: "1"`, `limit: 20`.
    - `cal_check`: `calendars: ["VH-001"]`, `start: "2026-10-26T10:00:00Z"`, `end: "2026-10-26T11:00:00Z"`.
    - `cal_openings`: `calendars: ["VH-001"]`, `duration: "PT1H"`, `from: "2026-10-26T08:00:00Z"`, `to: "2026-10-26T18:00:00Z"`, `objective: "earliest"`.
    - `cal_propose`: `calendars: ["VH-001"]`, `booking_id: "bk-1001"`, `payload: {"title": "Mantenimiento Preventivo VH-001"}`.
    - `cal_confirm`: `booking_id: "bk-1001"`.
  - En `pkg/xolu/client.go`:
    - `cal_propose`: Inyecta `bearer: 1` por defecto cuando no se especifica (requerido por el motor de calendarios de xolu para permitir la confirmación a `binding`).
    - `cal_confirm`: Resuelve o adopta `"VH-001"` por defecto en lugar del valor previo genérico.
  - En `scripts/levantar-xolu.sh`:
    - Auto-inicialización de definiciones FSM v2 (`Ciclo de Vida — Vehículo` id: 1 con triggers `qr_scan`/`custom_driver`, y `Ciclo de Vida — Maquinaria Pesada` id: 2) e instancias de máquinas asociadas.
    - Registro de calendarios (`VH-001` y `room-a`) y propuesta inicial de reserva `bk-1001` para que `cal_confirm` sea ejecutable inmediatamente en la UI del inspector tras resetear xolu.

---

## Archivos Creados (Spec 008 — Execution Bridge, T1–T7)

| Archivo | Descripción | RF Cubiertos |
| :--- | :--- | :--- |
| `specs/008-execution-bridge/spec.md` | Especificación funcional EARS para invocación de funciones de dominio del Hub vía HTTP passthrough | Todos |
| `specs/008-execution-bridge/plan.md` | Plan técnico: arquitectura `pkg/bridge`, modelos `AuthMetadata`, interfaces `ToolLookup`/`SecretResolver`/`DomainCaller`/`DomainExecutor`, secuencia Mermaid | Todos |
| `specs/008-execution-bridge/tasks.md` | 8 micro-tareas TDD (T1 a T8) | Todos |
| `pkg/bridge/types.go` | Definición de interfaces `ToolLookup`, `SecretResolver`, `DomainCaller`, `DomainExecutor`, tipos `AuthMetadata`, `AuthMode` y centinela `ErrSecretNotFound` | RF-5, RF-6, RF-13 |
| `pkg/bridge/resolver.go` | `EnvSecretResolver` y `NormalizeTokenRef`: normalización de `token_ref` a `MOLU_FRONT_TOKEN_<REF>` y soporte para archivos de secretos `_FILE` | RF-5, RF-6, RF-13 |
| `pkg/bridge/resolver_test.go` | Tests unitarios: normalización, variables directas, archivo `_FILE`, precedencia de archivo, error de secreto inexistente y neutralidad de dominio (cero menciones al término prohibido) | RF-5, RF-6, RF-13 |
| `pkg/bridge/validator.go` | `ValidateDomainInput(schema, args)` con `gojsonschema`: devuelve `CONTRACT_VIOLATION` con `details.fields[]` nombrando la propiedad infractora (también en `required` y `additionalProperties`, anidadas con `a.b`, no `(root)`). `tenant`/`tool` quedan vacíos en el error: T4 los completa. Schema vacío acepta todo; schema que no compila devuelve error simple (defecto del publicador, no del agente) | RF-3, RF-4 |
| `pkg/bridge/validator_test.go` | Tests por tabla: válido, anidado, requeridos faltantes, tipo erróneo, propiedad extra, args nil/vacíos, schema nil/vacío, schema inválido | RF-3, RF-4 |
| `pkg/bridge/caller.go` | `HTTPDomainCaller`: ejecución HTTP POST JSON con timeout configurable, correlación (`X-Request-ID`, `traceparent`), headers de autenticación (`Bearer`, `apikey`, `none`), mapeo a taxonomía tipada (`NOT_FOUND`, `SUBSTRATE_UNAVAILABLE`, `EMPTY`), y preservación verbatim de sobres de error xolu (`XOLU-*`) | RF-7, RF-8, RF-9, RF-10, RF-11, RF-13 |
| `pkg/bridge/caller_test.go` | Tests unitarios contra `httptest.Server`: POST 200 con payload, correlación W3C/ULID, auth headers y resolución previa con `CONTRACT_VIOLATION`, status 404 $\rightarrow$ `NOT_FOUND`, status 5xx/timeout/no-JSON $\rightarrow$ `SUBSTRATE_UNAVAILABLE`, colecciones vacías $\rightarrow$ `EMPTY`, sobres verbatim xolu (`XOLU-INVALID_TRANSITION`, etc.) | RF-7, RF-8, RF-9, RF-10, RF-11, RF-13 |
| `pkg/bridge/bridge.go` | `ExecutionBridge`: orquestador que implementa `DomainExecutor`, realiza lookup de herramienta, gating de admisión RPI (`rpi.Offer`), validación de schema (`ValidateDomainInput`), extracción de endpoint/auth, enriquecimiento de correlación y despacho a través de `DomainCaller` con telemetría | RF-1, RF-2, RF-3, RF-4, RF-12, RF-13 |
| `pkg/bridge/bridge_test.go` | Tests unitarios del bridge: `NOT_OFFERED` ante herramienta desconocida o exclusión RPI, `CONTRACT_VIOLATION` ante schema inválido o falta de endpoint, llamada exitosa passthrough y prueba de estrés concurrente con 25 goroutines | RF-1, RF-2, RF-3, RF-4, RF-12, RF-13 |
| `pkg/mcp/server.go` | Integración del Execution Bridge en el servidor MCP: añadido `CatalogLookup` y `DomainExecutor` en `ServerConfig`, actualización de `isToolOffered` para nombres con namespace (`.`) y despacho de llamadas en `executeTool` | RF-1, RF-2, RF-7, RF-12, RF-13 |
| `pkg/mcp/server_domain_test.go` | Tests unitarios de integración MCP: llamadas exitosas a funciones de dominio con resultado en `CallToolResult`, propagación de `CONTRACT_VIOLATION`, rechazo `NOT_OFFERED` y convivencia sin interferencias con los 13 primitivos nativos | RF-1, RF-2, RF-7, RF-12, RF-13 |
| `pkg/config/config.go` | Adición de variable `MOLU_FRONT_DOMAIN_CALL_TIMEOUT` (default `30s`) y validación de duración positiva | RF-7 |
| `pkg/config/config_test.go` | Tests de defaults y validación para `MOLU_FRONT_DOMAIN_CALL_TIMEOUT` | RF-7 |
| `cmd/molu/main.go` | Cableado en el frontal MCP: instanciación de `hub.NewRegistry`, `bridge.NewExecutionBridge` y `bridge.NewHTTPDomainCaller` inyectados en `mcp.NewServer` | RF-1, RF-7, RF-12, RF-13 |
| `pkg/bridge_integration/bridge_integration_test.go` | 11 pruebas de integración dedicadas E2E (§2.4 y Criterio 2): ciclo completo `tools/call` sobre stdio cubriendo éxito, `NOT_OFFERED` (catálogo y RPI), `CONTRACT_VIOLATION` (schema y secreto), `NOT_FOUND`, `SUBSTRATE_UNAVAILABLE` (5xx y timeout), `EMPTY` e `INVALID_TRANSITION` verbatim en sobre `isError: true` | RF-2, RF-4, RF-8, RF-9, RF-10, RF-11, RF-12, RF-13 |

**T7 completada** (05-nov-2026): `go test -v -race ./...` y `make build` en verde. Siguiente paso: T8 (Diagrama de secuencia Mermaid y documentación operativa).

---

## Archivos Creados y Modificados (Spec 009 — Hub Standalone y Publicador de Work Orders, T1–T4)

| Archivo | Descripción | RF Cubiertos |
| :--- | :--- | :--- |
| `specs/009-work-orders-publisher/spec.md` | Especificación de Hub Standalone (`bin/hub`), cliente remoto en `molu` y publicador de Work Orders | Todos |
| `specs/009-work-orders-publisher/plan.md` | Plan técnico con arquitectura de servicios, diagramas y contratos HTTP | Todos |
| `specs/009-work-orders-publisher/tasks.md` | Desglose en 9 tareas de implementación TDD (T1 a T9) | Todos |
| `pkg/hub/http_server.go` | `HubHTTPServer`: servidor HTTP REST exponiendo `/api/v1/registry/register`, `/unregister`, `/list`, `/api/v1/discovery/tools` y `/healthz` con taxonomía tipada | RF-2, RF-3, RF-4, RF-13, RF-14 |
| `pkg/hub/http_server_test.go` | Tests unitarios y de concurrencia: endpoints de salud, registro, desregistro, validación de schemas, taxonomía `EMPTY`/`CONTRACT_VIOLATION`/`NOT_FOUND`, y concurrencia segura | RF-2, RF-3, RF-4, RF-13, RF-14 |
| `cmd/hub/main.go` | Binario ejecutable del Hub Standalone: configuración por variables de entorno `MOLU_HUB_*`, inicio del servidor HTTP y graceful shutdown ante `SIGINT`/`SIGTERM` | RF-1, RF-13, RF-14 |
| `cmd/hub/main_test.go` | Test unitario de arranque, endpoint `/healthz` y apagado ordenado del Hub | RF-1, RF-13, RF-14 |
| `pkg/hub/client.go` | `RemoteHubClient`: cliente HTTP para Molu que implementa `mcp.CatalogLookup` (`Lookup`) y `mcp.ToolDiscoverer` (`ListTools`) con propagación de taxonomía tipada (`EMPTY`, `CONTRACT_VIOLATION`, `SUBSTRATE_UNAVAILABLE`) | RF-5, RF-13, RF-14 |
| `pkg/hub/client_test.go` | Tests unitarios y de concurrencia: `ListTools`, `Lookup`, propagación de errores de contrato, detección de catálogo vacío y resiliencia ante servidor no disponible con 25 goroutines concurrentes | RF-5, RF-13, RF-14 |
| `pkg/config/config.go` & `config_test.go` | Adición de `MOLU_FRONT_HUB_URL` con precedencia sobre `MOLU_HUB_URL`, soporte de auth `none` para entorno desacoplado | RF-5 |
| `cmd/molu/main.go` | Cableado condicional: si `MOLU_FRONT_HUB_URL` está configurada conecta con `RemoteHubClient`; si no, usa `Registry` en memoria | RF-5 |

| `makefile` | Target `build` compila `bin/molu` y `bin/hub`; target `inspector` adaptado con `HUB_URL`, `DEFAULT_TENANT` y telemetría en 9095 | RF-1, RF-5 |

**T4 completada** (06-nov-2026): Fase 1 terminada. Siguiente paso: T5 (Fase 2: Dominio y Operaciones de Work Orders en `pkg/publisher/orders/service.go`).

**T5–T9 completadas** (09-nov-2026): Spec 009 implementada. `bin/publisher-orders` (`pkg/publisher/orders`, `cmd/publisher-orders`, vars `MOLU_PUBLISHER_*`: `HTTP_ADDR` `:8092`, `HUB_URL`, `XOLU_URL`, `API_TOKEN[_FILE]`, `XOLU_TOKEN[_FILE]`, `PUBLIC_URL`). El token de `API_TOKEN` debe coincidir con `MOLU_FRONT_TOKEN_ORDERS_API_TOKEN` de molu. Criterio 1 cubierto por `TestCriterio1_E2E` (xolu simulado). Siguiente paso: verificar contra un xolu real y cerrar documentación y diagramas pendientes.

**Verificado contra xolu real** (09-nov-2026, xolu v0.30.44, `make xolu-up`-style en :9494): recorrido completo con `bin/hub`, `bin/publisher-orders` y `bin/molu` por stdio; FSM003/FSM004 llegan verbatim como `XOLU-INVALID_TRANSITION`; SIGTERM al publicador desregistra las 3 herramientas. Diferencias xolu real vs doc: la definición exige `determinism` (FSM006), la entidad inline no está implementada (se crea la entidad y se enlaza con `ref`), los errores FSM usan el sobre anidado `{"error":{"code","message"}}` y no traen `state`/`available_inputs`/`detail`. Test opt-in: `MOLU_REAL_XOLU_URL=http://127.0.0.1:9494 go test -run TestRealXolu ./pkg/publisher/orders/`.

---

## Archivos Creados y Modificados (Spec 010 — Publicador de Issue Tracker, T1–T5)

| Archivo | Descripción | RF Cubiertos |
| :--- | :--- | :--- |
| `specs/010-issue-tracker-publisher/spec.md` | Especificación del Publicador de Issue Tracker (`bin/publisher-issues`) | Todos |
| `specs/010-issue-tracker-publisher/plan.md` | Plan técnico con arquitectura, diagramas y contratos de Issue Tracker | Todos |
| `specs/010-issue-tracker-publisher/tasks.md` | Desglose en 5 tareas de implementación TDD (T1 a T5, todas completadas) | Todos |
| `pkg/publisher/issues/types.go` | Tipos de dominio `Issue`, structs de petición/respuesta y funciones de cálculo de plazos SLA | RF-1 |
| `pkg/publisher/issues/service.go` | `IssueService`: creación de incidencias (`CreateIssue`), consulta (`GetIssue`), avance de ciclo de vida con FSM (`AdvanceIssue`), resolución de criticidad de activos y cálculo SLA | RF-1, RF-2, RF-3, RF-4, RF-7 |
| `pkg/publisher/issues/service_test.go` | 9 tests unitarios y de concurrencia: validaciones, cálculo SLA, activo crítico, `NOT_FOUND`, `XOLU-INVALID_TRANSITION` verbatim, `SUBSTRATE_UNAVAILABLE` y 20 goroutines concurrentes | RF-1, RF-2, RF-3, RF-4, RF-7, RF-9, RF-10 |
| `pkg/publisher/issues/server.go` | `Server`: servidor HTTP en `:8093` con middleware Bearer Auth, endpoints `/create`, `/advance`, `/get`, `/healthz` y propagación de errores tipados | RF-1, RF-2, RF-3, RF-6, RF-7 |
| `pkg/publisher/issues/server_test.go` | 9 tests HTTP: `/healthz`, Bearer 401, 405 Method Not Allowed, 200 create con SLA, 400 Bad Requests, 404 Get bare, 409 verbatim FSM, 503 con retry metadata y `X-Request-ID` | RF-1, RF-2, RF-3, RF-6, RF-7, RF-9, RF-10 |
| `pkg/publisher/issues/registrar.go` | `Registrar`: auto-registro de herramientas (`issues.CreateIssue`, `issues.AdvanceIssue`, `issues.GetIssue`) en el Hub remoto, backoff exponencial ante reintentos y desregistro en shutdown | RF-5, RF-8 |
| `pkg/publisher/issues/registrar_test.go` | 7 tests de auto-registro: publicación de 3 herramientas con esquemas, idempotencia, reintentos en backoff, no reintento de 400, límite de intentos, cancelación de context y desregistro total | RF-5, RF-8, RF-9, RF-10 |
| `pkg/publisher/issues/substrate_http.go` | `HTTPSubstrate`: cliente REST hacia xolu para entidades (`issues`, `assets`) y máquinas FSM v2 (`seam_issue_lifecycle`) | RF-1, RF-2, RF-3, RF-4, RF-7 |
| `cmd/publisher-issues/main.go` | Binario ejecutable del publicador de Issue Tracker: variables de entorno `MOLU_PUBLISHER_ISSUES_*`, escucha HTTP, auto-registro en Hub y apagado ordenado | RF-5, RF-9, RF-10 |
| `cmd/publisher-issues/main_test.go` | Tests de binario: validación de configuración requerida, arranque, publicación, healthz y desregistro total ante shutdown | RF-5, RF-8, RF-9, RF-10 |
| `makefile` | Target `build` actualizado para compilar `bin/publisher-issues` junto con `bin/molu`, `bin/hub` y `bin/publisher-orders` | RF-5 |
| `pkg/bridge_integration/issues_e2e_test.go` | Prueba de integración punta a punta: MCP Client stdio $\rightarrow$ Molu $\rightarrow$ Hub Standalone $\rightarrow$ Issue Tracker Publisher $\rightarrow$ xolu. Verificación de tools/list, creación con SLA, lectura y rechazo de FSM verbatim | RF-1 a RF-10 |

**T5 completada** (12-nov-2026): Spec 010 totalmente implementada y validada de punta a punta. Todos los tests en verde bajo `-race`. Siguiente paso: verificación con xolu real o documentación según prioridades del equipo.

**Ajustes de alineación con Seam (26-nov-2026 — T6–T14 completadas, Spec 010 cerrada)**:
- **T14**: `extractItems` en `pkg/publisher/issues/substrate_http.go` reconoce `definitions` (xolu 0.31.0), evitando definiciones duplicadas; verificado en `substrate_http_test.go` y `real_xolu_test.go` (`TestRealXolu_SingleDefinition`).
- **T6**: `parseXoluError` y `xoluClientError` en `substrate_http.go`/`service.go` mapean `XOLU-FSM*` y `409` a `XOLU-INVALID_TRANSITION` verbatim y distinguen 4xx de dominio de `SUBSTRATE_UNAVAILABLE` (5xx / transporte); verificado en `substrate_http_test.go` y `real_xolu_test.go` (`TestRealXolu_InvalidTransition`).
- **T7**: `DefinitionName` unificado a `seam_issue_lifecycle` (`types.go`, `service.go`), FSM idéntica a Seam en `substrate_http.go` (8 estados, `firstmatch`, 8 transiciones incluyendo `merge` desde `reported`/`triaged`/`in_progress` hacia `duplicate`) y enum/descripción de `issues.AdvanceIssue` actualizado en `registrar.go`; verificado en `substrate_http_test.go` (`TestHTTPSubstrate_EnsureMachineDefinition_SeamLifecycle`) y `registrar_test.go` (`TestIssueRegistrar_AdvanceIssueSchemaIncludesMerge`). 
- **T8**: `AssetCategoryCritico` (`"critico"`), `AssetCategoryNormal` (`"normal"`) y `AssetCategoryFromCriticality` en `types.go`/`service.go` mapean `"Alta"`/`"High"` $\rightarrow$ `"critico"` y `"Media"`/`"Baja"`/`"Medium"`/`"Low"`/vacío/ilegible/ausente $\rightarrow$ `"normal"`, conservando `NOT_FOUND` cuando `asset_id > 0` no existe; verificado en `service_test.go` (`TestCreateIssue_AssetCriticalityMapping`, `TestCreateIssue_WithCriticalAsset`) y `issues_e2e_test.go` (`TestIssues_E2E`). 
- **T9**: `firstResponseSLA` y `resolutionSLA` en `types.go` (`DefaultSLAFirstResponseMinutes` y `DefaultSLAResolutionMinutes`) alineados exactamente con las tablas de Seam (`critico`: 60/120/240/240 def. 120 y 240/1440/1440/2880 def. 1440; `normal`: 120/240/480/480 def. 240 y 1440/2880/4320/10080 def. 2880). Seam permite sobrescribir minutos por plantilla de incidencia (`slaMinutesFromTemplate`); el publicador documenta y utiliza únicamente estas tablas por defecto. Verificado en `service_test.go` (`TestDefaultSLATables_MatchSeam`, `TestCreateIssue_WithCriticalAsset`). 
- **T10**: `CreateIssue` (`service.go`, `types.go`) escribe `channel = "api"` (`DefaultIssueChannel`; decisión documentada frente a los canales válidos de Seam `app`, `qr`, `api`), guarda `reported_by` y `assignee` desde `reporter_id` cuando > 0 (y los omite si falta), y deja de escribir `tenant` dentro del documento `issues`; `decodeIssue` lee `channel`, `AdvanceIssue` actualiza `state` y `updated_at`, y `registrar.go` documenta `channel="api"` y `assignee` en `issues.CreateIssue`. Verificado en `service_test.go` (`TestCreateIssue_SeamDocumentFields`). 
- **T11**: `AdvanceIssueRequest.Reason` (`reason`) y `Issue.RejectReason` (`reject_reason`) en `types.go`; `AdvanceIssue` (`service.go`) exige `reason` no vacío cuando `transition == "reject"` (si falta retorna `MOLU-CONTRACT_VIOLATION` con `fields: ["reason"]`, HTTP 400 sin invocar la FSM), envía `{"motivo": reason, "actor": actor_id}` a xolu y persiste `reject_reason`; en las demás transiciones `reason` se ignora de forma documentada (en `registrar.go`, `service.go` y `MEMORY.md`) y se sigue enviando `actor` cuando `actor_id > 0`. `decodeIssue` lee `reject_reason`. Verificado en `service_test.go` (`TestAdvanceIssue_RejectWithReason`), `server_test.go` (`TestIssueServer_Advance_RejectRequiresReasonHTTP400`) y `registrar_test.go` (`TestIssueRegistrar_AdvanceIssueSchemaIncludesReason`).
- **T12**: Decisión ADR-016 y bloqueo de hijas agrupadas (`RF-3`, `RF-11`): `Issue.MasterID` (`master_id,omitempty`) en `types.go` y lectura en `decodeIssue` (`service.go`); `AdvanceIssue` rechaza incidencias con `master_id > 0` antes de invocar la FSM devolviendo HTTP 409 `XOLU-INVALID_TRANSITION` con `details: {rule: "grouped_child", master_id, state, source: "issue-tracker-publisher"}`, documentado también en `registrar.go`, `spec.md` y `plan.md`. No se bloquea por `actor_id`/rol ni se replican transiciones del maestro a sus hijas desde el publicador (límites conocidos en ADR-016). Verificado en `service_test.go` (`TestAdvanceIssue_GroupedChildAndPermissions`) y `server_test.go` (`TestIssueServer_Advance_GroupedChildReturnsHTTP409`).
- **T13**: Añadida `TestRealXolu_SeamAlignmentFullLifecycle` en `pkg/publisher/issues/real_xolu_test.go` (cubriendo `Alta`/`Media` $\rightarrow$ `critico`/`normal`, tablas SLA de 120/1440 y 480/4320 min, claves de documento sin `tenant`, definición única `seam_issue_lifecycle` con `merge` $\rightarrow$ `duplicate`, rechazo con `reason`/`motivo`/`reject_reason`, bloqueo `grouped_child` e interoperabilidad cruzada leyendo y cerrando una incidencia con `channel="app"`), verificada en vivo contra xolu real (`3/3` `TestRealXolu_*` en verde bajo `-race`); actualizado `fakeXoluIssues` a las 8 transiciones reales (`XOLU-FSM004`) y añadida `TestIssues_E2E_SeamAlignment` en `pkg/bridge_integration/issues_e2e_test.go`; registrado **ADR-017** y cerrada la Spec 010 (`14/14` tareas).



---
## Alineación con Work Orders real (17-nov-2026)

Fuente: rama `work_orders` de `Gastonaso15/seam-CURE` (`internal/ui/workorders.go`). Cambios en `pkg/publisher/orders`: `lifecycle.go` (definición real), `types.go` (`EntityType=work_orders`, `AssignedTo`, `Template`, `Substrate` con `CreateEntity`/`PatchEntity`/`ListEntities`), `service.go` (crear máquina → entidad → PATCH tras walk; `ListTemplates`), `substrate_http.go` (OQL para listar), `registrar.go` y `server.go` (4.ª herramienta `work_orders.ListTemplates`, ruta `/api/v1/orders/templates`; el cuerpo vacío cuenta como «sin argumentos»). Se quitó `cancel` y `order_completed`. `AdvanceOrder` exige `technician_signature` para `complete`.

Verificado contra xolu real v0.30.44 (`MOLU_REAL_XOLU_URL=... go test -run TestRealXolu ./pkg/publisher/orders/`): FSM003 y FSM004 llegan verbatim, el documento `work_orders` queda con `state`, `machine_id` y `technician_signature` como los deja Seam, y `ListTemplates` lee una plantilla con `workflow_states`. xolu responde 400 `XOLU-QL004` (no 404) cuando `work_order_templates` aún no existe.

**Órdenes con plantilla (17-nov-2026, ADR-012):** archivos `pkg/publisher/orders/templates.go` (lectura de plantilla, validación de cabecera, activos y asignación) y `template_orders.go` (`createTemplateOrder`, `advanceTemplateOrder`). Nuevos campos de `CreateOrder`: `template_id`, `template_version`, `assignment_type`, `responsible_type`, `responsible_id`, `header_values`, `asset_ids`; de `AdvanceOrder`: `header_values`, `workflow_index`. `ListTemplates` devuelve ahora `header_items`, límites de activos y `supported`. Verificado contra xolu real v0.30.44 (`TestRealXolu_TemplateOrder`), incluido el 409 de `_version`, y por MCP (`TestCriterio1_E2E_TemplateOrder`).

**Pendiente:** `ClaimOrder`/backlog (sin él, una orden `board_posting` no se puede avanzar desde molu), bloques y almacén móvil (con ellos, las plantillas de demo de Seam quedan fuera: las 3 tienen bloques), asignación directa de usuarios, guardar sin avanzar (`intent=save` de Seam).

---

## Archivos Creados y Modificados (Spec 011 — Cierre de Brechas y Entregables Normativos, T1–T6)

| Archivo | Descripción | RF Cubiertos |
| :--- | :--- | :--- |
| `specs/011-deliverables-closure/spec.md`, `plan.md`, `tasks.md` | Especificación aprobada (RF-1 a RF-14), plan técnico y 10 tareas TDD | Todos |
| `pkg/rpi/admit_score.go` | Definición de `Capabilities{Admit, Score}` y método `Capabilities()` en `RPIProvider` | RF-7 |
| `pkg/rpi/providers/admit_all.go`, `static_context_rules.go`, `pkg/rpi/provider_mock.go` | Declaración de capacidades (`{Admit: true, Score: false}` en V1; configurable en mock) | RF-7 |
| `pkg/rpi/score_double_test.go` | Test double `scoringOnlyDouble` demostrando composición `Admit` → `Score` y las garantías de §2.5 (partición por tenant, sin padding, `SUBSTRATE_UNAVAILABLE`, sin tipos internos) | RF-6, RF-7, RF-8 |
| `docs/rpi-extensibility.md` | Nota de diseño formal de extensibilidad de la etapa `Score` (§2.5) | RF-8 |
| `pkg/hub/registry.go`, `registry_test.go`, `http_server.go` | Conjunto `reservedPrimitives` (`IsReservedPrimitive`) y `RegisterExternal` rechazando colisiones con primitivos genéricos (`CONTRACT_VIOLATION`, `fields: ["name"]`) | RF-5 |
| `pkg/hub/auth.go`, `auth_test.go`, `http_server.go`, `http_server_test.go`, `cmd/hub/main.go` | `PublisherAuthorizer` (mapa `token -> []namespace` con `MOLU_HUB_PUBLISHER_TOKENS_JSON`/`_FILE`, 401/403 `NOT_OFFERED`, modo abierto) + telemetría completa (`pkg/telemetry`, correlación `X-Request-ID`/`traceparent`, `/metrics`) en Hub Standalone | RF-4, RF-14 |
| `pkg/hub/client.go`, `client_test.go` | `RemoteHubClient` con caché thread-safe del catálogo (`sync.RWMutex`), `StartPolling(ctx, interval)` con retención del último catálogo válido (stale-while-error, log en dominio Network vía `SetLogger`), `Lookup` desde caché con refresco bajo demanda, y retención por contexto de la última respuesta válida de `ListTools` ante `SUBSTRATE_UNAVAILABLE` (`EMPTY` no se enmascara) | RF-2 |
| `pkg/mcp/server.go`, `server_hub_test.go`, `pkg/hub_integration/tools_list_test.go` | `tools/list` con Hub devuelve la superficie unificada: los 13 primitivos (en su orden) y luego las funciones de dominio admitidas en el orden de relevancia del RPI; `EMPTY` del Hub devuelve solo los primitivos; `CONTRACT_VIOLATION`/`SUBSTRATE_UNAVAILABLE` y el tenant vacío sin `DefaultTenant` siguen como error tipado; ante colisión de nombre gana el primitivo (§2.6). Corrige el hallazgo de que con Hub los primitivos quedaban ocultos | RF-1 |
| `pkg/mcp/http_transport.go`, `http_transport_test.go` | Transporte `streamable-http` sobre `Server.HandleMessage` (misma taxonomía que stdio): `POST /mcp` (JSON, o un evento SSE con `Accept: text/event-stream`; notificación → 202), `GET /mcp` (stream SSE con apertura, heartbeat y `notifications/tools/list_changed`; suscriptor lento descarta en vez de bloquear), auth `none`/`bearer` (comparación en tiempo constante; `mtls` se rechaza al arrancar por no estar implementado), `Close()` que termina los streams para el apagado ordenado | RF-3 |
| `cmd/molu/transport.go`, `transport_test.go`, `main.go` | `serveTransport` elige `stdio` o `streamable-http` (`MOLU_FRONT_HTTP_ADDR`, token desde `MOLU_FRONT_HTTP_BEARER_TOKEN_FILE`; si no se puede leer, el arranque falla); apagado ordenado de 5 s; `main` inicia `remoteHub.StartPolling` con `MOLU_FRONT_CATALOGUE_POLL_INTERVAL` y `SetLogger` | RF-2, RF-3 |

**T3 completada** (20-nov-2026): `go test -race ./...` en verde.

**T4 completada**: `go test -race ./...` en verde. Siguiente paso: T5 (Superficie unificada en `tools/list`). El arranque del sondeo en `cmd/molu` (`StartPolling` con `MOLU_FRONT_CATALOGUE_POLL_INTERVAL`) queda para T6.

**T5 completada**: `go test -race ./...` en verde y verificada contra el stack real (13 primitivos + 4 `work_orders.*`). Siguiente paso: T6 (Transporte `streamable-http` y wiring en `cmd/molu`).

**T6 completada**: `go test -race ./...` en verde y verificada contra el stack real (401 sin token, `tools/list` con 17 herramientas, `tools/call` por SSE, stream GET, apagado en 0 s con un stream abierto). Siguiente paso: T7 (Guía de despliegue de 4 procesos y `docs/configuration.md`).

**T7 completada (30-nov-2026)**: creada `docs/deployment.md` (stack de 4 procesos `xolu`, `hub`, `publisher-orders`, `molu`, orden tolerado con backoff, transportes `stdio` y `streamable-http`, `molu_help`, verificación post-arranque) y sincronizada `docs/configuration.md` 1:1 con las 63 variables efectivas de `pkg/config/config.go`, `pkg/telemetry/config.go`, `pkg/bridge/resolver.go`, `cmd/hub/main.go`, `cmd/publisher-orders/main.go` y `cmd/publisher-issues/main.go`. Siguiente paso: **T8** (`docs/runbook.md`).

**T8 completada (30-nov-2026)**: ampliado `docs/runbook.md` con procedimientos operativos para los 6 códigos de taxonomía §2.4 y `XOLU-MOLU-FRONT-TIMEOUT`, distinción corte transitorio vs. intervención manual en `xolu`, diagnóstico de retención *stale-while-error* del catálogo en `RemoteHubClient`, y corrección de enlaces rotos (`configuration.md`, `deployment.md`, `rpi-extensibility.md`). Siguiente paso: **T9** (diagramas `.mmd` y renderizado `.pdf`).

**T9 completada (30-nov-2026)**: creados los 6 nuevos `.mmd` (`006-mcp-server-sequence.mmd`, `008-execution-bridge-sequence.mmd` y `009-work-orders-{create,get,advance,list-templates}.mmd`), corregida la línea 31 de `001-taxonomy-sequence.mmd`, y renderizados los **12 `.pdf`** con `-b white` en `docs/diagrams/`. Siguiente paso: **T10** (ADRs 013 y 014, cierre de T8 en Specs 006/008 y validación integral final).

**T10 completada (30-nov-2026 — Spec 011 cerrada 10/10)**: registrados **ADR-013** (JSON-RPC directo en `pkg/mcp` vs `go-sdk`) y **ADR-014** (rutas HTTP REST del Hub `/api/v1/registry/*` y `/api/v1/discovery/tools` vs `/publish`/`/catalogue`); actualizados `README.md`, `specs/006-mcp-server-stdio/{spec,tasks}.md` (T8 cerrada) y `specs/008-execution-bridge/{spec,tasks}.md` (T8 cerrada), y marcada `specs/011-deliverables-closure/spec.md` como `implementada`. Validación integral en verde: `go test -count=1 -race ./...`, `go vet ./...`, `make build` (4 binarios) y chequeo de neutralidad de dominio.

## Spec 013 — T1: Mapeo de catálogo a ≥ 5 tipos de componente (sesión 30-nov-2026)
- `pkg/openui/component.go`: añadido `ComponentDef.ToolName` para preservar el nombre MCP original (`walk`, `work_orders.CreateOrder`, etc.), `classifyComponentType` por verbo real (extrayendo la operación tras `.`) entre `Query`, `Mutation`, `Table`, `Card`, `Chart` y `Generic`, `toOpenUIComponentName` (PascalCase único) y desambiguación en `MapCatalogToLibrary`.
- `pkg/openui/prompt_test.go`: levantada la brecha `TestMapToolCandidateToComponent_NamespacedVerbs` (sin `t.Skip`) y añadido `TestMapCatalogToLibrary_AtLeastFiveTypesAndUniqueNames`. Siguiente paso: **T2** (prompt determinista y compacto ≤ 50%).

## Spec 013 — T2: System Prompt determinista y compacto (sesión 30-nov-2026)
- `pkg/openui/component.go`: `GenerateSystemPrompt` y `formatFunctionParams` ordenan claves de mapas para salida determinista; `formatSchema` emite firmas tipadas compactas (`campo:tipo!`) ordenadas alfabéticamente con resumen de descripción (`truncateSummary`, 100 runes).
- `pkg/openui/prompt_test.go`: levantada la brecha `TestGeneratePrompt_Deterministic` (50 iteraciones) y añadido `TestGeneratePrompt_CompactSizeAndSignatures` verificando ratio `<= 50%` sobre 49 herramientas. Siguiente paso: **T3** (parser completo).

## Spec 013 — T3: Parser completo de OpenUI Lang (sesión 30-nov-2026)
- `pkg/openui/parser.go`: añadidos tokens `@`, `+`, `-`, `*`, `/`, `{`, `}`, `:`; corregido `parseExpression` (solo operadores infijos reales, sin devorar la statement siguiente); soporte de listas `[...]`, objetos `{...}`, llamadas `Nombre(args...)` con args posicionales/nombrados, accesos `a.b`, acciones `@Run`/`@Set`/`@Reset` (`ElementNode.Actions` / `ActionCall`), `StripCodeFences`, y evaluación desde `root` resolviendo `$variables`, forward references y detección de ciclos.
- `pkg/openui/parser_test.go`: levantadas las brechas `TestParse_ComponentCalls` y `TestParse_MultipleStatements` (sin `t.Skip`) y añadidos tests de programa completo, ciclos y aritmética/fences. Siguiente paso: **T4** (cliente MCP y ejecutor `@Run`).

## Spec 013 — T4: Cliente MCP y ejecutor de acciones `@Run` (sesión 30-nov-2026)
- `pkg/openui/mcp_client.go`: `MCPCaller`, `HTTPMCPClient` (`streamable-http` Bearer/JSON/SSE), `StdioMCPClient` (`StartStdioMCPClient` / `NewPipeMCPClient`) y `ExecuteAction` (`@Run`), preservando los 6 códigos de taxonomía (§2.4) como `*taxonomy.TypedError` sin acoplar el núcleo de `molu`.
- `pkg/openui/mcp_client_test.go`: pruebas contra `mcp.Server` real sobre HTTP y `io.Pipe` cubriendo `tools/list`, `@Run`, `401`, concurrencia y los 6 códigos tipados bajo `-race`.

### Spec 013 — T5 (Adaptadores LLM Gemini y Claude + factory desde entorno + integración opt-in)
- `pkg/openui/llm.go` (**RF-6, RF-8**): interfaz `LLMClient` (`Generate`), clientes HTTP estándar `GeminiClient` (`generateContent` con `x-goog-api-key`), `ClaudeClient` (`v1/messages` con `x-api-key` y `anthropic-version`), `OllamaClient` y factory `NewLLMClientFromEnv` (`OPENUI_LLM_PROVIDER`/`OPENUI_LLM`, `GEMINI_API_KEY`, `ANTHROPIC_API_KEY`, `OLLAMA_MODEL`), limpiando fences vía `StripCodeFences`.
- `pkg/openui/llm_test.go`: pruebas unitarias con `httptest.Server` validando request/response y errores HTTP para Gemini y Claude, además de `TestNewLLMClientFromEnv`.
- `pkg/openui/integration_test.go`: `TestLLMIntegration` opt-in con aserciones reales (`res.Root != nil`, `len(res.Errors) == 0`), omitiéndose limpiamente sin credenciales (`go test -race ./... && go vet ./...` en verde).

### Spec 013 — T6 (Servidor HTTP del sidecar `cmd/openui-demo`)
- `cmd/openui-demo/main.go` (**RF-1, RF-5, RF-6, RF-7, RF-8**): binario independiente desacoplado (`loadConfigFromEnv`, cliente MCP `stdio`/`http`, `/healthz`, `/api/catalog` con métricas de compactación, `/api/generate` con `GeneratePrompt` + `LLMClient` + `openui.Parse`, `/api/run` vía `openui.ExecuteAction` preservando verbatim los 6 códigos §2.4 y cierre limpio de transporte stdio).
- `cmd/openui-demo/main_test.go`: pruebas con stubs MCP/LLM cubriendo env config, `/healthz`, `/`, `/api/catalog`, `/api/generate` (incluyendo 503 sin LLM y 400 sin query), los 6 códigos §2.4 en `/api/run` y concurrencia bajo `-race`.

### Spec 013 — T7 (UI web autocontenida embebida)
- `cmd/openui-demo/web/index.html` (**RF-7, RF-8**): interfaz autocontenida (cero CDN/npm) con selector de `tenant`/`roles`, explorador del catálogo admitido (Eje 1), ratio de compactación prompt/JSON, entrada LLM (`/api/generate`), ejemplo interactivo offline (`/api/parse`), renderizado recursivo (`Stack`, `Card`, `CardHeader`, `Table`, `Form`/`Query`/`Mutation`, `Chart` SVG, `Button`, `$variables` reactivas con `@Set`/`@Reset`), ejecución `@Run` directa e interactiva (`/api/run`) y panel de diagnóstico tipado §2.4 (Eje 2).
- `cmd/openui-demo/main.go` & `main_test.go`: embebido `//go:embed web/index.html`, DTO `catalogComponent` legible (`Type` string), `POST /api/parse` y tests verificando HTML `200 OK`, cero dependencias externas y neutralidad.

### Spec 013 — T8 (Diagrama `.mmd`/`.pdf`, Makefile opcional y cierre de Spec 013)
- `makefile`: agregado target opcional `build-openui-demo` (`go build -o bin/openui-demo ./cmd/openui-demo`), preservando exactamente los 4 binarios entregables en `make build`.
- `docs/diagrams/013-openui-sequence.mmd` & `.pdf`: diagrama de secuencia del flujo completo desacoplado (descubrimiento Eje 1 RPI + prompt compacto `<= 50%`, generación/fallback `/api/parse`, y ejecución `@Run` Eje 2 + taxonomía §2.4 verbatim), renderizado con `mmdc -b white` (`189K`).
- Validación final integral: `make build`, `make build-openui-demo`, `go test -count=1 -race ./...`, `go vet ./...`, chequeo de cero imports de `pkg/openui` en núcleo y neutralidad en verde. Spec 013 cerrada (`Estado: completada`).
- **Corrección visual en vivo (30-nov-2026)**: detectados y corregidos dos bugs desde captura del navegador: (1) `pkg/openui/parser.go` (`evalActionCall` y `StateRef` en `evaluateExpression`) ahora preserva `$var` como arg 0 de `@Set`/`@Reset` y adjunta `state_ref` al `ElementNode` resuelto (`TestParse_SetActionPreservesTargetVarNameAndStateRef`); (2) `cmd/openui-demo/web/index.html` aplana hijos `List` en `renderChartNode` (barras SVG funcionando) y resetea `state.bindings` al cargar un nuevo programa; recompilado `bin/openui-demo` y tests `-race` en verde.
- **Modelo Gemini por defecto (30-nov-2026)**: actualizado `defaultGeminiModel` en `pkg/openui/llm.go` a `gemini-3.5-flash-lite` (configurable también sin recompilar vía `OPENUI_GEMINI_MODEL`), validado en `pkg/openui/llm_test.go` y recompilado `bin/openui-demo`.
- **Acciones en botones y componentes generados (30-nov-2026)**: corregido `pkg/openui/parser.go` (`evalComponentCall` promueve acciones `@Run`/`@Set` pasadas por referencia `act` o argumento nombrado `onClick:`/`action:` hacia `node.Actions`, cubierto por `TestParse_ButtonWithNamedActionAndRefAction`), actualizado el ejemplo en `pkg/openui/component.go` con `Button(..., @Run(...))` explícito, y mejorado `cmd/openui-demo/web/index.html` (`collectNodeActions`, resolución de `Component.Name -> ToolName`, componentes de catálogo ejecutables directamente y diagnóstico `NO_ACTION_BOUND` cuando un botón no tiene `@Run`; además lectura de `props.items` en `renderChartNode` para mostrar las barras SVG).
- **Gráficas SVG y panel visual en vivo (30-nov-2026)**: mejorado `cmd/openui-demo/web/index.html` con tarjetas `KPI`, gráficas SVG multipaleta (`bar` con grilla y etiquetas, `donut` con leyenda y porcentajes, `line` con área) y panel automático `Live Data Visualization` (`renderLiveResultVisual`) que al ejecutar `@Run` con resultados tabulares (`orders`, `issues`, `entities`, etc.) dibuja KPIs, donut + barras por estado/prioridad y tabla interactiva; actualizado `pkg/openui/component.go` para orientar a Gemini sobre `Chart`/`KPI` y recompilado `bin/openui-demo`.
- **Sample integral dinámico + formularios reales de Schema (30-nov-2026)**: agregado `buildCompleteSampleProgram()` en `cmd/openui-demo/web/index.html` que al pulsar `Load Sample` genera un dashboard OpenUI Lang con KPIs reales, 3 gráficas (`donut`, `bar`, `line`), acciones rápidas (`describe`, `work_orders.ListOrders`, `issues.ListIssues`, `NOT_OFFERED`, `@Set`/`@Reset`) y tarjetas por cada namespace incluyendo **todas las herramientas presentes en `molu`** (y fallback offline con los 13 primitivos + `molu_help`); añadidos `extractSchemaFields` y `coerceInputValue` para que tanto la barra lateral como cada componente generado muestren los campos reales de `InputSchema.properties` (con `*` en obligatorios y conversión tipada int/num/bool/JSON); recompilado `bin/openui-demo` y tests `-race` en verde.

## Sesión 1-dic-2026 — OpenUI con datos reales, arreglos del publicador y scripts de semilla
- **`XOLU-FSM005` → `INVALID_TRANSITION`** (`pkg/publisher/orders/service.go`, commit `a4e10fc`): xolu responde `409 XOLU-FSM005` cuando una máquina ya está en estado terminal (por ejemplo, avanzar una orden completada); `classify` solo conocía `FSM003`/`FSM004`, el publicador devolvía 500 y el bridge lo mostraba como `SUBSTRATE_UNAVAILABLE`, ocultando el rechazo de la FSM (Criterio 1). Prueba: `TestClassify_TerminalStateFSM005IsInvalidTransition`. El fake de pruebas sigue devolviendo `FSM003` para el estado terminal: no refleja a xolu real.
- **`index.html` roto por un merge** (commit `10e06f8`): el commit `171ea22` dejó restos del código viejo mezclados con el nuevo (3 llaves sin cerrar, bucles sobre `Object.keys(Props)` que dibujaban `type`/`properties`/`additionalProperties` como campos y una referencia suelta a `k`): la página no cargaba el catálogo. Regla para el equipo: ejecutar `node --check` sobre el script antes de subir (se extrae del `<script>` del HTML).
- **Vistas generadas con datos reales** (commit `eb793c8`, `cmd/openui-demo/web/index.html`): las consultas `List*` del programa generado se ejecutan solas (máx. 6), `Count`/`Filter` se evalúan con las filas reales, el gráfico se agrupa por los valores reales del campo (estados), se muestra una tabla con filas debajo de cada consulta, los argumentos numéricos se ajustan al mínimo/máximo del esquema (el modelo pedía `limit: 1000` y el tope es 200: `CONTRACT_VIOLATION`) y un error de consulta se muestra en lugar de quedarse en "Loading live data…". Los conteos son sobre las filas traídas (tope de 200).
- **Tenant y roles por defecto**: `/healthz` publica `default_tenant` y `default_roles`; la UI los usa (antes fijaba `demo`).
- **Prompt del sistema** (commit `d8853d6`, `pkg/openui/component.go`): el ejemplo traía `values: [12, 8]` y el modelo inventaba números; ahora el ejemplo usa `Count(of: Filter(...))` y hay una regla de no inventar datos y respetar los máximos (limit ≤ 200). Medido con Gemini: 0 de 5 generaciones con números a mano tras el cambio.
- **Gemini**: `gemini-2.5-flash` está retirado para cuentas nuevas (404); funcionan `gemini-3.5-flash-lite` (por defecto), `gemini-3-flash-preview` y `gemini-3.5-flash`. Atención en zsh: `$m:generateContent` se interpreta como modificador y rompe la URL; usar `${m}:generateContent`.
- **Prueba de punta a punta (1-dic-2026)**: UI en Chrome + Gemini → molu → hub → publisher → xolu: crear orden (`HTTP 200`), `start`, `complete` sin firma (rechazo de guarda `INVALID_TRANSITION`), `complete` con firma, avanzar orden completada (`INVALID_TRANSITION`), orden inexistente (`NOT_FOUND`), herramienta no ofrecida (`NOT_OFFERED`), y lectura directa en xolu. Quedó la orden `4229807941052387` ("Prueba E2E defensa") en el xolu de desarrollo.
- **`ConfirmExecutionHeader`**: ver ADR-018.
- **Scripts de semilla**: ver el pendiente de Gaston en "Herramientas de desarrollo".
- **Local (no versionado, en `.dev-xolu/`, ignorado por git)**: `openui-demo.sh start|stop|status` (arranca el demo con Gemini leyendo `.dev-xolu/gemini.key`) y `mcp-stack.sh`. **Para levantar todo: `./.dev-xolu/levantar-todo.sh`** (idempotente; compila, arranca xolu :9595, hub :8091, publisher :8092, seam :8080 y openui-demo :8095 con Gemini, y verifica cada pieza y una consulta de punta a punta por UI → molu → hub → publisher → xolu; sale con código 1 si algo falla y dice qué log mirar). Opciones: `--demo` (BORRA los datos de xolu y deja la demo limpia con `demo-reset.sh`), `status` (solo verifica) y `stop` (apaga todo). `demo-reset.sh` ahora termina con `.dev-xolu/demo_orders.py`, que crea 9 órdenes simples en estados variados (4 `draft`, 3 `in_progress`, 2 `completed`) además de la de tablero: con eso el gráfico "por estado" de OpenUI muestra 4 barras (total 10). Estos scripts viven en `.dev-xolu/`, ignorado por git: no se comparten con el equipo.
- **Pendientes que siguen**: rúbrica de V2 y planilla del benchmark (spec 014), textos de `molu_help` como `.seed` en xolu (spec 016) y el mensaje de `NOT_OFFERED` que muestra `tenant ""` aunque el tenant enviado era `default`.
- **Spec 012 cerrada en papel (1-dic-2026)**: se escribió `specs/012-work-orders-mcp-coverage/plan.md` (capas, archivos y responsabilidades, decisiones, verificación y límites), el `Estado` de la spec pasó de "Borrador" a "Completada" y se marcó resuelta la decisión del booleano obligatorio (ADR-018). Al escribir el plan se comprobó RF-7: el núcleo cumple el ADR-004 (0 menciones de Seam fuera de las pruebas) pero los publicadores conservan los nombres de definiciones FSM `seam_*`, necesarios para interoperar con Seam; se anotó la precisión bajo RF-7 en `spec.md`. Enviar el informe a Slack y los pedidos abiertos a WO quedaron fuera de alcance por decisión del equipo.

## Sesión 3-dic-2026 — Script de arranque y empaquetado standalone (`scripts/standalone.sh`)
- **`scripts/standalone.sh`**: script portátil (sin requerir Go ni el árbol fuente) para empaquetar y levantar los servicios ya compilados desde cualquier carpeta nueva, conectándose **obligatoriamente** a un `xolu` corriendo de fondo (`XOLU_URL`, por defecto `http://127.0.0.1:9090` o `--xolu-url <URL>`, sin incluir ni gestionar un binario propio de `xolu`):
  - **`pack <destino>`**: copia en `<destino>/` el propio `standalone.sh`, los binarios disponibles en `bin/` (`hub`, `molu`, `publisher-orders`, `publisher-issues`, `openui-demo`), los temas Markdown de dominio (`help/*.md` para `molu_help`) y `.env.example`.
  - **Modo `--no-molu` (`ENABLE_MOLU=false`) + `mcp-config` para Antigravity**: verifica `xolu` activo (`/ready`), genera los secretos compartidos en `runtime/secrets/`, levanta `hub` (`:8091`), `publisher-orders` (`:8092`) y `publisher-issues` (`:8093`), deja `molu` sin iniciar para que Antigravity arranque `bin/molu` directamente por `stdio`, y genera `runtime/mcp_config.json` (también imprimible con `./standalone.sh mcp-config`) listo para pegar en `~/.gemini/config/mcp_config.json`.
  - **Modo completo (por defecto)**: levanta además `molu` en `streamable-http` (`:8090/mcp`, telemetría en `:9095/healthz` para no colisionar con `xolu` en `:9090`) y `openui-demo` (`:8095` si el binario existe). Incluye `status`, `logs [-f]`, `stdio`, `restart` y `stop` (apagado inverso con `SIGTERM` sin tocar el `xolu` de fondo).
- **Actualización de `README.md` (3-dic-2026)**: documentadas las **50 herramientas MCP** actuales (`13` primitivas genéricas + `molu_help` + `33` funciones `work_orders.*` agrupadas por subdominio + `3` funciones `issues.*`), las rutas HTTP del Hub Standalone, `molu` (`streamable-http`) y `openui-demo`, y el flujo de empaquetado/arranque autónomo con `scripts/standalone.sh` (`pack`, `start --no-molu`, `mcp-config`).
- **Separación `README.md` y `DEPLOY.md` (3-dic-2026)**: extraído todo el contenido de compilación, variables mínimas, arranque de `xolu` por SO, MCP Inspector y despliegue standalone (`scripts/standalone.sh`) a [`DEPLOY.md`](./DEPLOY.md) en la raíz (actualizando también la referencia en `docs/README.md`), dejando [`README.md`](./README.md) enfocado en la visión general, especificación, las 50 herramientas MCP y los endpoints HTTP.

## Sesión 10-dic-2026 — Spec 017: Modo Presentación al Cliente en OpenUI Demo
- **Spec 017 clarificada, planificada y desglosada**:
  - [`specs/017-openui-client-presentation/spec.md`](specs/017-openui-client-presentation/spec.md) (`Estado: aprobada`): incorporadas las decisiones del usuario (solo modo conectado real para `@Run` contra `molu`/`xolu`, textos de presentación y presets en **español** manteniendo código/tests en inglés, dominio `work_orders` + `issues` + primitivos `walk`/`find`/`get`).
  - [`specs/017-openui-client-presentation/plan.md`](specs/017-openui-client-presentation/plan.md) y [`specs/017-openui-client-presentation/tasks.md`](specs/017-openui-client-presentation/tasks.md): plan técnico y tareas **T1–T5** creados.
- **T1 completada (RF-6)**:
  - [`pkg/openui/parser.go`](pkg/openui/parser.go): `evalComponentCall` ahora registra en `ElementNode.State[na.Key]` la referencia `$var` cuando un argumento nombrado es `StateRef` (cubierto por `TestParse_NamedArgStateRefPreserved` en [`pkg/openui/parser_test.go`](pkg/openui/parser_test.go)).
  - [`cmd/openui-demo/main.go`](cmd/openui-demo/main.go): `parseResponse` y `generateResponse` incluyen `initial_state` extraído vía `extractInitialState(res.Meta)` sin claves duplicadas `$` (cubierto por `TestDemoServer_ParseAndGenerateInitialState` en [`cmd/openui-demo/main_test.go`](cmd/openui-demo/main_test.go)).
  - Verificación: `go test -v -race ./pkg/openui/... ./cmd/openui-demo/...` en verde (`TestLLMIntegration` omitida sin API key). Nota: en la corrida global `go test -race ./...` falló preexistentemente `TestServeHTTP_BearerTokenFromFile` en `cmd/molu` (timeout de shutdown, ajeno a T1).
- **T2 completada (RF-3, RF-6, RF-7)**:
  - [`cmd/openui-demo/web/index.html`](cmd/openui-demo/web/index.html): agregado botón `#presentationBtn` (`Modo Presentación` / `Volver a Workbench`), CSS `body.presentation-mode` (oculta `axis1Panel`, `axis2Panel`, prompt y editor conservando `state.bindings` y `state.queryData`), banner `#presentationRunBanner` con resultados y códigos §2.4 verbatim, hidratación `state.initialBindings` desde `data.initial_state`, `@Reset($var)` restaurando el valor inicial y `resolvePropValue(node, propKey)` resolviendo props ligadas a `$var` en formularios, `KPI`, `Chart`, `Card` y `Button`.
  - [`cmd/openui-demo/main_test.go`](cmd/openui-demo/main_test.go): añadido `TestDemoServer_EmbeddedUI_PresentationModeAndStateHydration`; `node --check` sobre el `<script>` embebido y `go test -v -race ./pkg/openui/... ./cmd/openui-demo/...` en verde.
- **T3 completada (RF-4, RF-5)**:
  - [`cmd/openui-demo/web/index.html`](cmd/openui-demo/web/index.html): implementados `renderTabsNode` (`Tabs`/`Tab` con estado local o binding `$tab` vía `@Set`), `renderBadgeNode` (`Badge` con variantes `ok`/`warn`/`err`/`info`), `Divider`, y `renderTableNode` mejorada con buscador instantáneo (`ui-table-search`), filtrado reactivo `filterField`/`filterValue` ligado a `$var` y selección de fila (`applyRowSelection`, `selectTo`/`selectField`) que propaga el ID a `$var` y al formulario `@Run`.
  - Tests: añadido `TestParse_TabsAndBadgeProgram` en [`pkg/openui/parser_test.go`](pkg/openui/parser_test.go) y `TestDemoServer_EmbeddedUI_InteractiveComponents` en [`cmd/openui-demo/main_test.go`](cmd/openui-demo/main_test.go); `node --check` y `go test -v -race ./pkg/openui/... ./cmd/openui-demo/...` en verde.
- **T4 completada (RF-2, RF-8)**:
  - [`cmd/openui-demo/web/index.html`](cmd/openui-demo/web/index.html): agregada barra `.presentation-bar` con `#presetSelect`, botones `◀`/`▶`/`Cargar Escenario` y `PRESENTATION_PRESETS` con los 4 escenarios en español sobre `work_orders`, `issues` y `walk`/`find`/`get` (1. Resumen Ejecutivo con datos precargados, `Tabs` y tabla filtrable; 2. Operación en Vivo contra `xolu`; 3. Guardas FSM y rechazo `INVALID_TRANSITION`; 4. Aislamiento por rol/tenant `NOT_OFFERED` y taxonomía §2.4).
  - [`cmd/openui-demo/main_test.go`](cmd/openui-demo/main_test.go): añadido `TestDemoServer_EmbeddedUI_PresentationPresets`; validación JS (`node --check` + evaluación de `PRESENTATION_PRESETS`) y `go test -v -race ./pkg/openui/... ./cmd/openui-demo/...` en verde.
- **T5 completada — Validación integral y cierre de Spec 017 (RF-1, RF-7, RF-8)**:
  - [`cmd/openui-demo/main_test.go`](cmd/openui-demo/main_test.go): añadido `TestDemoServer_EmbeddedUI_PresetProgramsParseCleanly`, que extrae los 4 programas de `PRESENTATION_PRESETS` de `embeddedIndexHTML` y verifica que `openui.Parse` los parsea sin errores.
  - Verificación integral tras la última edición: `node --check` sobre el `<script>` embebido (exit 0), `go test -count=1 -v -race ./pkg/openui/... ./cmd/openui-demo/...` en verde (`TestLLMIntegration` omitida sin API key), `go test -count=1 -race ./...` en verde en todos los paquetes del repositorio, `go vet ./...`, `make build`, `make build-openui-demo`, chequeo de cero imports de `pkg/openui` en núcleo y neutralidad (cero menciones a "Seam" en producción de `pkg/openui` y `cmd/openui-demo`). Spec 017 marcada como `implementada`.
- **Ajuste en vivo de presets y `@Run` con `$var` (`cmd/openui-demo/web/index.html`)**: añadido `resolveActionArgs` para resolver `"$var"` dentro de argumentos `@Run` al hacer clic, captura automática del `order_id`/`id`/`machine_id` devuelto por `CreateOrder`/`ListOrders` hacia `$fsmOrder` (y `$ordenViva`), y corregidos los parámetros reales de primitivos (`list` con `entity_type`, `get` con `entity_type`+`id`, `walk` con `machine_id`) en los escenarios 1 y 3 para evitar `NOT_FOUND` con IDs ficticios como `"1"`; `node --check`, `go test -count=1 -v -race ./pkg/openui/... ./cmd/openui-demo/...` y `make build-openui-demo` en verde.

## Sesión 11-dic-2026 — Cierre §2.3.1: Cobertura 33/33 Diagramas Work Orders y Alineación Docs
- **Diagramas de secuencia Work Orders (`docs/diagrams/012-work-orders-*.{mmd,pdf}`)**: creados y renderizados con `@mermaid-js/mermaid-cli` (`mmdc` 12.2.0) los **29 pares `.mmd` + `.pdf`** faltantes de Spec 012 (`ListOrders`, `ClaimOrder`, `AssignOrder`, `ConfirmExecutionHeader`, `ExecuteBlock`, `GetTemplate`, `CreateTemplate`, `PublishTemplateVersion`, `SetTemplateEnabled`, CRUD de `Crews`/`Outsourced`/`Warehouses`/`Consumables`, `ListLowStock`, `RegisterMovement`, `RecordOrderConsumable`, `SettleOrderConsumable`), completando **33/33 funciones `work_orders.*`** (42 pares `.mmd`/`.pdf` totales en `docs/diagrams/`).
- **Alineación histórica**: actualizado [`docs/deployment/007-telemetry-deployment.md`](docs/deployment/007-telemetry-deployment.md) con los valores vigentes (`MOLU_FRONT_HTTP_ADDR=:8090`, `MOLU_FRONT_PING_INTERVAL=30s`, `MOLU_FRONT_STARTUP_MAX_ATTEMPTS=60`) y enlaces a [`docs/deployment.md`](docs/deployment.md) y [`docs/configuration.md`](docs/configuration.md).
