# Plan Técnico: Spec 012 — Cobertura MCP del módulo Work Orders

> Plan redactado el 1-dic-2026, **después** de implementar las tareas T1–T22. Describe lo que quedó construido y por qué, no una intención futura. El detalle de cada decisión está en `spec.md` (§2, §7, §8) y el avance por tarea en `tasks.md`.

## Principio de diseño

El publicador (`pkg/publisher/orders`, binario `cmd/publisher-orders`) es el **único** lugar donde vive la lógica de Work Orders. `molu` y el Hub no la conocen: el publicador registra sus funciones `work_orders.*` en el Hub y el Execution Bridge las llama por HTTP con `token_ref`. Por eso:

- Nada de lo de esta spec toca `cmd/molu`, `cmd/hub` ni `pkg/{mcp,hub,bridge,...}`; solo se amplía el publicador y su registro.
- Las reglas de dominio reproducen las de la rama `work_orders` de seam-CURE (RF-1) y se escriben contra xolu con las mismas convenciones (`_version`, unidades ×100, `Commit` atómico).
- **Neutralidad (RF-7, ADR-004):** el núcleo (`molu`, Hub, bridge y demás paquetes de `pkg/`) no menciona a Seam fuera de las pruebas. El publicador sí conserva los nombres de las definiciones FSM `seam_*` y dos descripciones: son identificadores de xolu que tienen que coincidir con los de Seam para que su pantalla pueda leer las órdenes (ver la precisión bajo RF-7 en `spec.md`).

## Capas del publicador

```
Agente MCP ──► molu ──► Hub (catálogo) ──► Execution Bridge ──HTTP──► server.go
                                                                         │
                                                              service.go (reglas de dominio)
                                                                         │
                                                       Substrate (interfaz) ──► substrate_http.go ──► xolu REST
```

- `Substrate` es una interfaz: las pruebas unitarias usan un xolu simulado (`fakeSubstrate`) y las `TestRealXolu_*` usan el cliente HTTP contra un xolu real.
- Los errores del dominio son tipos propios (`NotFoundError`, `TransitionError`, `ValidationError`, `UnavailableError`) que `server.go` traduce a HTTP: 404, 409 (`INVALID_TRANSITION` con `details.rule`), 400 y 503. El bridge los convierte a la taxonomía tipada (§2.4) conservando el diagnóstico de xolu verbatim (RF-3).

## Archivos y responsabilidades

| Archivo | Responsabilidad |
| :--- | :--- |
| `types.go` | Tipos del paquete y documentación del publicador piloto. |
| `service.go` | `Service`: lógica de dominio; `classify` traduce errores de xolu a errores del dominio (incluye `XOLU-FSM003/004/005` → `INVALID_TRANSITION`). |
| `substrate_http.go` | `HTTPSubstrate`: cliente REST de xolu (entidades, `Commit`, máquinas FSM, `creation_token`); los fallos de transporte son `UnavailableError`. |
| `server.go` | Servidor HTTP del publicador: rutas `/api/v1/orders/*`, autenticación `Bearer`, `respond` (traducción de errores). |
| `registrar.go` | Registro de las 33 funciones en el Hub (esquema JSON de entrada, descripción semántica, `token_ref`; RF-6), con reintentos mientras el Hub no responde. |
| `lifecycle.go`, `templates.go`, `template_orders.go`, `blocks_create.go`, `blocks_advance.go` | Creación y avance de órdenes simples y con plantilla; fases de cabecera (`upon_creating` / `upon_executing`); bloques con su máquina FSM y predecesores sin ciclos, en un único `Commit` (máx. 25 registros). |
| `execution.go` | Ejecución de bloques al estilo de `25e7fa7`: `ConfirmExecutionHeader`, `ExecuteBlock`, avance con máquina propia de la orden (T20). |
| `list_orders.go`, `order_detail.go`, `template_detail.go` | Lecturas: `ListOrders` (filtros combinables y `backlog`), `GetOrder` completo (bloques, almacén móvil, historial, consumibles), `ListTemplates`/`GetTemplate`. |
| `claim.go`, `assign.go` | Reclamar una orden del tablero y asignarla/reasignarla (usuario, cuadrilla o tercerizado) con control de `_version`. |
| `people.go`, `people_write.go` | Cuadrillas y tercerizados: lectura y escritura. |
| `inventory.go`, `inventory_write.go`, `movement.go` | Almacenes y consumibles; `RegisterMovement` (`entry`/`exit`/`transfer`/`adjust`, unidades ×100, recibo idempotente por `request_id`, RF-5); `ListLowStock`. |
| `consumption.go` | `RecordOrderConsumable` y `SettleOrderConsumable` (T21): carga al almacén móvil y liquidación, con registros `work_order_consumptions`. |
| `template_write.go`, `template_enabled.go` | `CreateTemplate`, `PublishTemplateVersion` (versión+1, `latest`) y `SetTemplateEnabled`. |
| `help/*.md` | Textos de `molu_help` del dominio (carpeta `MOLU_FRONT_HELP_DIR`, spec 016). |

## Decisiones de diseño que condicionan el resto

1. **Atomicidad con `Commit` (RF-2).** Toda escritura multi-entidad (orden + bloques + almacén móvil; consumible + movimiento + recibo; consumo + movimiento) va en un solo `Commit` de xolu. Una orden sin nada que anexar no puede usar `Commit` (xolu responde `XOLU-CM003`): se crea con un create simple y `creation_token`.
2. **Concurrencia optimista.** Toda modificación usa `_version`; un cambio concurrente devuelve `INVALID_TRANSITION` con `details.rule=stale_state`.
3. **Dos modos de orden.** Con plantilla (estados de la plantilla; desde T20, máquina FSM propia por orden) y simple (FSM del ciclo de vida). Las órdenes con plantilla abiertas antes de T20 conservan la ruta antigua (un solo PATCH); Seam ya no puede ejecutarlas en su pantalla.
4. **Reemplazo, no coexistencia, del consumo.** `ConsumeFromOrder`/`ReturnLeftovers` (T12) se reemplazan por `RecordOrderConsumable`/`SettleOrderConsumable` (T21) porque el consumo antiguo dejaba movimientos que Seam no asocia a la orden y saltaba las reglas de cabecera y responsable.
5. **Booleano obligatorio explícito** (ADR-018, 1-dic-2026): al confirmar la cabecera de ejecución, un ítem booleano obligatorio omitido se rechaza; al crear la orden, una casilla sin marcar sigue valiendo `false`.
6. **Idempotencia donde hay reintentos.** Movimientos por `request_id` (mismo id con otro contenido: `request_reused`); liquidación repetida con el mismo valor no escribe; asignación idéntica devuelve `already_assigned`.

## Orden de implementación (resumen de `tasks.md`)

| Fase | Tareas | Contenido |
| :--- | :--- | :--- |
| 0 | T1 | Verificar contra xolu real lo ya publicado. |
| 1 | T2–T6 | Lecturas: órdenes, plantillas, cuadrillas, tercerizados, almacenes, consumibles, stock bajo. |
| 2 | T7–T10 | Ciclo de vida y asignación: reclamar, `CreateOrder` con bloques, avance, asignar. |
| 3 | T11–T12 | Stock y almacén móvil. |
| 4 | T13–T15 | Escritura de configuración: cuadrillas, tercerizados, almacenes, consumibles, plantillas. |
| 5 | T16–T17 | Registro en el Hub y E2E por MCP. |
| 6 | T19–T22, T18 | Actualización al commit `25e7fa7`: habilitar plantillas, ejecución de bloques, consumo y liquidación, `latest`; cierre con el informe de brechas. |

## Verificación

- **Unitarias** contra el xolu simulado en cada archivo `*_test.go` (RF-8), con `-race`.
- **Contra xolu real:** 18 pruebas `TestRealXolu_*` (listados, ciclo con bloques, almacén móvil de punta a punta, `SetTemplateEnabled`, etc.).
- **E2E por MCP** (T17) con `bin/molu` por `stdio`, actualizado en T20 y T21; y, desde la spec 013, una prueba manual de punta a punta desde la interfaz OpenUI (crear una orden en lenguaje natural, avanzarla y ver el rechazo de la máquina de estados).
- **Neutralidad (RF-7):** `grep -rniE seam` sobre `cmd/molu`, `cmd/hub` y `pkg/{mcp,hub,bridge,config,xolu,rpi,schema,taxonomy,telemetry}` (sin `_test.go`) debe seguir vacío. En `pkg/publisher` solo se esperan los nombres de definiciones FSM `seam_*` y dos descripciones.
- **Cobertura frente al correo de Granero:** `informe-brechas.md` (16 de 16 funciones con herramienta; 9 completas y 7 con un faltante que depende de Seam).

## Riesgos y límites conocidos

- La identidad del que actúa (`user_id`) la informa el cliente y no se verifica (igual que `ClaimOrder`).
- La firma del técnico no se recoge en el avance de las órdenes con máquina propia; `signed` en `GetOrder` solo es válido para órdenes antiguas.
- No se replica la comprobación de Seam de que el estado de la máquina coincida con el de la orden al cargarla (el sustrato no expone leer una máquina); sí se comprueba el estado que devuelve el `fsm_walk`.
- El fake de pruebas responde `XOLU-FSM003` para una máquina en estado terminal, mientras que xolu real responde `XOLU-FSM005`; el caso real está cubierto por una prueba directa de `classify`.
- Los listados de catálogos filtran en memoria sobre un máximo de 500 filas (catálogos pequeños) y `ListOrders` tiene un tope de 200 por llamada.
