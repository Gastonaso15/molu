# molu

An MCP sidecar for [xolu](https://github.com/ha1tch/xolu). molu reads the live schema of a xolu instance, exposes it as [Model Context Protocol](https://modelcontextprotocol.io) tools, and lets AI agents perform structured business operations against the substrate with the guarantees xolu already provides.

molu is agnostic with respect to vertical application. Domain-specific functions are published to a companion component — the **molu hub** — by domain applications that own their own business logic. molu discovers those functions and presents them to the agent alongside its generic primitives.

---

## Especificación

La especificación completa del sistema está organizada en tres partes en el directorio [`docs/`](./docs):

- [**Part 1 — Motivation and design**](./docs/molu-part1-motivation-and-design.md)
- [**Part 2 — The MCP frontend**](./docs/molu-part2-mcp-frontend.md)
- [**Part 3 — The molu hub**](./docs/molu-part3-hub.md)

---

## Primitivas del Sistema

Molu expone 13 primitivas genéricas contra xolu. Estas primitivas son neutrales en cuanto a dominio y **nunca llevan namespace** (a diferencia de las funciones de dominio publicadas al Hub, que siempre llevan el formato `namespace.Nombre`, ej. `work_orders.CreateOrder`).

Las 13 primitivas estándar definidas en §5.1 son:

1. **describe** — Lee mapas semánticos / esquemas operativos del sustrato.
2. **get** — Recupera una entidad específica por tipo e ID.
3. **list** — Enumera entidades de un tipo dado con filtros y paginación opcionales.
4. **create** — Crea una nueva entidad de un tipo dado.
5. **update** — Actualiza campos de una entidad existente con concurrencia optimista.
6. **query** — Ejecuta una consulta OQL o Sulpher contra el sustrato.
7. **walk** — Ejecuta una transición de estado FSM.
8. **machine_state** — Lee el estado actual, variables y estado terminal de un FSM.
9. **machine_history** — Lee el historial de transiciones de un FSM.
10. **cal_check** — Verificación preliminar de disponibilidad a través de calendarios sin reservar.
11. **cal_openings** — Encuentra huecos de tiempo libres a través de calendarios dado duración, rango y objetivo.
12. **cal_propose** — Crea una propuesta de booking en el plano tentativo.
13. **cal_confirm** — Confirma una propuesta de booking en el plano vinculante.

### Herramienta de Orientación Contextual (`molu_help`)

Además de las 13 primitivas de sustrato, `molu` expone de forma nativa (habilitada por defecto mediante `MOLU_FRONT_HELP_ENABLED=true`):

14. **`molu_help`** — Devuelve documentación operativa por tema (`topic` opcional). Sin argumentos devuelve el índice general (`overview`) y la lista de temas disponibles:
    - **Temas integrados en el binario**: `overview`, `primitives`, `errors`.
    - **Temas de dominio (vía `MOLU_FRONT_HELP_DIR`)**: `work_orders`, `work_orders.execution`, `work_orders.inventory`, `issues`.

---

## Funciones de Dominio Publicadas en el Hub (36 métodos)

Cuando `molu` se conecta al Hub (`MOLU_FRONT_HUB_URL`), `tools/list` presenta una **superficie unificada** compuesta por las herramientas nativas sin namespace seguidas de las funciones de dominio admitidas por el proveedor RPI (`admit-all` o `static-context-rules`), que **siempre llevan el formato `namespace.Nombre`**.

### 1. Publicador de Órdenes de Trabajo (`bin/publisher-orders` — 33 métodos `work_orders.*`)

#### Ciclo de vida y asignación de órdenes (6)
- **`work_orders.CreateOrder`** — Crea una orden simple (`draft → in_progress → completed`) o basada en la versión vigente y habilitada de una plantilla (`template_id`, `assignment_type`, `responsible_type`, `header_values`, `asset_ids`, `block_responsibles`, `extra_consumable_ids`), abriendo bloques y almacén móvil en un `Commit` atómico.
- **`work_orders.GetOrder`** — Obtiene el detalle completo de una orden: estado, responsable/reclamante, confirmación y valores de cabecera, bloques ordenados con predecesores y respuestas, existencias del almacén móvil, consumibles registrados/liquidados e historial FSM (órdenes simples).
- **`work_orders.ListOrders`** — Lista órdenes (más recientes primero) filtrando por `state`, `template_id`, `assignment_type`, `responsible_type` + `responsible_id`, `asset_id`, `created_from`/`created_to`, `backlog=true` (bolsa de trabajo sin reclamar) y `limit`.
- **`work_orders.AdvanceOrder`** — Avanza el estado de una orden (`start` o `complete`), validando guardas de firma, confirmación previa de cabecera de ejecución (`ConfirmExecutionHeader`), finalización de bloques (`ExecuteBlock`) y concurrencia optimista (`_version`).
- **`work_orders.ClaimOrder`** — Reclama una orden publicada en la bolsa de trabajo (`board_posting`) para un usuario elegible o representante de cuadrilla/tercerizado (`user_id`, `responsible_id`), protegido contra carreras con `_version`.
- **`work_orders.AssignOrder`** — Asigna o reasigna una orden abierta a un `user`, `crew` o `third_party` (`direct_assignment`), o la devuelve a la bolsa de trabajo (`board_posting`).

#### Ejecución de cabecera y bloques (2)
- **`work_orders.ConfirmExecutionHeader`** — Confirma y congela los ítems de cabecera de fase `upon_executing` (exigiendo booleanos obligatorios explícitos) antes de iniciar bloques o avanzar la orden.
- **`work_orders.ExecuteBlock`** — Inicia (`start`), guarda respuestas parciales (`save`) o completa (`complete`) un bloque de la orden respetando predecesores y validando tipos por línea en el mismo `Commit` que su máquina de estados.

#### Plantillas de órdenes de trabajo (5)
- **`work_orders.ListTemplates`** — Lista plantillas (por defecto solo versiones `latest`; `include_old_versions=true` incluye históricas) con sus estados, ítems de cabecera, bloques, consumibles, límites de activos e indicador `supported`.
- **`work_orders.GetTemplate`** — Lee una plantilla completa resolviendo nombres de consumibles y acciones configuradas.
- **`work_orders.CreateTemplate`** — Crea la versión 1 (`latest=true`) validando estados, cabecera, grafo acíclico de bloques (tope 25 registros por `Commit`), consumibles, acciones, reglas y numeración.
- **`work_orders.PublishTemplateVersion`** — Publica de forma atómica una nueva versión (`version+1`, `latest=true`) desactivando `latest` en `previous_template_id` bajo control `_version`.
- **`work_orders.SetTemplateEnabled`** — Habilita o deshabilita la versión vigente de una plantilla para impedir o permitir nuevas órdenes (`template_disabled`).

#### Cuadrillas internas y proveedores tercerizados (8)
- **`work_orders.ListCrews`** — Lista cuadrillas internas filtrando por `name`, `responsible_user_id` o `member_user_id`.
- **`work_orders.GetCrew`** — Obtiene una cuadrilla resolviendo los nombres del responsable y sus integrantes.
- **`work_orders.CreateCrew`** — Crea una cuadrilla activa con responsable y al menos 2 miembros activos distintos.
- **`work_orders.UpdateCrew`** — Actualiza parcialmente una cuadrilla existente bajo control `_version`.
- **`work_orders.ListOutsourced`** — Lista proveedores tercerizados filtrando por `name` o `responsible_user_id`.
- **`work_orders.GetOutsourced`** — Obtiene un proveedor tercerizado con el nombre de su cuenta representante e indicador `has_signature`.
- **`work_orders.CreateOutsourced`** — Registra un proveedor tercerizado con cuenta representante y firma opcionales.
- **`work_orders.UpdateOutsourced`** — Actualiza parcialmente un proveedor tercerizado (permite desvincular representante con `""`/`"0"`).

#### Almacenes, consumibles, movimientos y liquidación en órdenes (12)
- **`work_orders.ListWarehouses`** — Lista almacenes fijos y móviles (`name`, `enabled`, `mobile`).
- **`work_orders.GetWarehouse`** — Obtiene un almacén con su responsable y detalle de existencias actuales.
- **`work_orders.CreateWarehouse`** — Crea un almacén fijo validando coordenadas GPS (`lat,lng`) y usuario responsable activo.
- **`work_orders.UpdateWarehouse`** — Actualiza un almacén fijo (rechaza deshabilitar con `warehouse_has_stock` si conserva saldo).
- **`work_orders.ListConsumables`** — Lista consumibles con stock total y bandera `low_stock` (`name`, `enabled`, `consumable_type_id`, `low_stock`).
- **`work_orders.GetConsumable`** — Obtiene un consumible y su desglose de stock por almacén (fijos y móviles).
- **`work_orders.CreateConsumable`** — Crea un ítem consumible con unidad (`unit_id`), tipo opcional y umbral `stock_min`.
- **`work_orders.UpdateConsumable`** — Actualiza metadatos y umbrales de un consumible (las cantidades solo cambian vía movimientos).
- **`work_orders.ListLowStock`** — Lista alertas de stock en o por debajo de `stock_min`, ordenadas por mayor faltante (`warehouse_id`, `consumable_id`).
- **`work_orders.RegisterMovement`** — Registra movimientos atómicos (`entry`, `exit`, `transfer`, `adjust`) con precisión centesimal e idempotencia por `request_id` (`movement_request`).
- **`work_orders.RecordOrderConsumable`** — Carga o descarta consumibles en el almacén móvil de una orden en ejecución (`confirm`, `add`, `more`, `skip`) en un único `Commit` con su registro de consumo.
- **`work_orders.SettleOrderConsumable`** — Liquida un consumible al finalizar la orden registrando lo consumido (`used`, salida definitiva) y devolviendo el sobrante a `return_warehouse_id`.

---

### 2. Publicador de Seguimiento de Incidencias (`bin/publisher-issues` — 3 métodos `issues.*`)

- **`issues.CreateIssue`** — Crea una incidencia operativa (`title`, `description`, `priority`, `severity`, `asset_id`, `reporter_id`), resuelve la categoría de criticidad del activo (`critico` / `normal`), calcula plazos SLA de primera respuesta y resolución e inicializa su máquina de estados de 8 estados (`reported`).
- **`issues.GetIssue`** — Recupera una incidencia por `issue_id` incluyendo estado actual, plazos SLA, marca de primera respuesta, `reject_reason` y vínculo de agrupación (`master_id`).
- **`issues.AdvanceIssue`** — Ejecuta una transición del ciclo de vida (`triage`, `start`, `hold`, `resume`, `resolve`, `close`, `reject`, `merge`). Exige `reason` obligatorio en `reject`, registra primera respuesta en `start`, bloquea transiciones individuales sobre incidencias hijas agrupadas (`master_id > 0` → `grouped_child`) y propaga rechazos de guarda `XOLU-INVALID_TRANSITION` verbatim.

---

### 3. Endpoints HTTP del Hub, Transporte MCP y Sidecar OpenUI

- **Hub Standalone (`bin/hub`, por defecto `:8091`)**:
  - `POST /api/v1/registry/register` | `POST /api/v1/registry/unregister` | `POST /api/v1/registry/list` (equivalentes HTTP de `registry.register`, `registry.unregister`, `registry.list`)
  - `POST /api/v1/discovery/tools` (catálogo filtrado y puntuado por RPI `Admit`/`Score`)
  - `GET /healthz` y `GET /metrics`
- **Frontal `molu` en modo `streamable-http` (por defecto `:8090`, telemetría `:9090`/`:9095`)**:
  - `POST /mcp` (JSON-RPC 2.0 y respuestas SSE) y `GET /mcp` (stream SSE para `notifications/tools/list_changed`)
  - `GET /healthz` y `GET /metrics`
- **Sidecar Web OpenUI (`bin/openui-demo`, opcional con `make build-openui-demo`, por defecto `:8095`)**:
  - `GET /` (UI web embebida), `GET /healthz`, `GET /api/catalog`, `POST /api/generate`, `POST /api/parse`, `POST /api/run`

---

## Desarrollo, Despliegue y Documentación

- **Tests y cobertura**: `make test` (`go test -v -race ./...`) y `make coverage`.
- **Ejecución local, MCP Inspector y Despliegue Standalone**: ver [**DEPLOY.md**](./DEPLOY.md).
- **Documentación técnica y operativa**:
  - [Arquitectura de Despliegue (4 procesos)](./docs/deployment.md)
  - [Configuración Exhaustiva de Variables](./docs/configuration.md)
  - [Runbook Operativo](./docs/runbook.md)
  - [Extensibilidad RPI (`Score`)](./docs/rpi-extensibility.md)
  - [Diagramas de secuencia (`.mmd` y `.pdf`)](./docs/diagrams)

---

## Licencia

Apache 2.0. Ver [LICENSE](https://www.apache.org/licenses/LICENSE-2.0).
