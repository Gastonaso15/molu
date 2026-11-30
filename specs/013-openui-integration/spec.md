# Spec 013 — Integración OpenUI Desacoplada (Demo para Defensa)

Estado: aprobada (diseño desacoplado acordado el 30-nov-2026)

## Contexto y objetivo

Esta especificación define la integración de **OpenUI** (Generative UI en formato **OpenUI Lang**) como un **sidecar / cliente de demostración totalmente desacoplado** (`cmd/openui-demo` sobre `pkg/openui`), sin tocar ni acoplar los binarios entregables al cliente (`bin/molu`, `bin/hub`, `bin/publisher-orders`, `bin/publisher-issues`).

De este modo:
- **Entrega al cliente**: `molu` y el Hub permanecen 100% libres de código, flags o dependencias de OpenUI; pueden compilarse y desplegarse exactamente como especifica la entrega normativa.
- **Defensa ante el tribunal**: `cmd/openui-demo` se conecta a `molu` como un cliente MCP estándar (`stdio` o `streamable-http`), transforma el catálogo recibido de `tools/list` en un system prompt compacto de OpenUI Lang, invoca un LLM configurable (Gemini o Claude), parsea el programa devuelto y lo renderiza en una UI web liviana autocontenida que ejecuta acciones `@Run` directamente contra `molu` (`tools/call`).

## Usuarios / Actores

- **Tribunal / Operador de demo**: Interactúa con una UI web liviana servida por `cmd/openui-demo` para demostrar en vivo la arquitectura de `molu`, el Hub y `xolu`.
- **cmd/openui-demo (sidecar cliente MCP)**: Actúa como cliente MCP estándar frente a `molu`, genera prompts OpenUI Lang, llama al LLM (Gemini / Claude) y ejecuta acciones `@Run` vía `tools/call`.
- **molu (frontal MCP)**: Se ejecuta sin modificaciones, exponiendo los 13 primitivos genéricos + funciones de dominio admitidas por el Hub/RPI.
- **LLM externo (Gemini / Claude)**: Genera programas compactos en OpenUI Lang a partir del catálogo admitido.

## Ejes de Control Involucrados

- **Eje 1 (Qué se ofrece)**: `cmd/openui-demo` consulta `tools/list` en `molu` enviando `tenant` y `roles` seleccionados en la demo. El catálogo filtrado por RPI del Hub se convierte en la librería de componentes OpenUI ofrecida al LLM; si un usuario o script intenta ejecutar `@Run` sobre una herramienta fuera de alcance, `molu` responde `NOT_OFFERED` y la UI muestra el diagnóstico tipado.
- **Eje 2 (Qué puede ejecutarse)**: Cada botón o formulario generado en OpenUI Lang con `@Run(herramienta, ...)` dispara `tools/call` en `molu`, atravesando `ExecutionBridge` y las FSMs de `xolu`. Cualquier rechazo de guarda (`INVALID_TRANSITION` verbatim) o de esquema (`CONTRACT_VIOLATION`) se refleja tipado en la interfaz sin intervención del LLM.

## Convención de Nombres

- **Desacoplamiento estricto**: `pkg/openui` y `cmd/openui-demo` pueden importar contratos públicos de `pkg/rpi` y `pkg/taxonomy`, pero **ningún paquete del núcleo** (`cmd/molu`, `cmd/hub`, `pkg/mcp`, `pkg/hub`, `pkg/bridge`, `pkg/config`, `pkg/xolu`, `pkg/rpi`) puede importar `pkg/openui`.
- **Componentes OpenUI**: Cada `ToolCandidate` mapea a un nombre de componente válido en OpenUI Lang (ej. `work_orders.CreateOrder` → `WorkOrdersCreateOrder` o `WorkOrders_CreateOrder`), preservando en el descriptor el nombre exacto de la herramienta MCP (`work_orders.CreateOrder`, `walk`, `list`, etc.) para que `@Run` invoque `tools/call` sin ambigüedades.
- **Categorías de componente (≥ 5)**: `Query`, `Mutation`, `Table`, `Card`, `Chart` y `Generic`.

## Definiciones

- **ComponentLibrary**: Colección ordenada y determinista de `ComponentDef` generada desde el `tools/list` de `molu`, junto con transformaciones (`Count`, `Sum`, `Filter`, `Each`) y acciones (`@Run`, `@Set`, `@Reset`).
- **System Prompt Compacto**: Texto de instrucciones OpenUI Lang generado deterministamente a partir del catálogo cuyo tamaño en bytes no supera el **50%** del JSON equivalente (`[]ToolCandidate` / `tools/list`).
- **OpenUI Lang Parser**: Analizador léxico, sintáctico y evaluador en Go que produce un árbol `ElementNode` a partir de programas multi-línea con literales, listas `[...]`, llamadas a componentes `Nombre(...)`, accesos `a.b`, variables `$var` y acciones `@Run` / `@Set` / `@Reset`.
- **Sidecar `cmd/openui-demo`**: Binario independiente opcional que une: cliente MCP (`stdio`/`streamable-http`) + `pkg/openui` + adaptador LLM (Gemini/Claude) + UI web embebida (`//go:embed`, cero `npm`).

## Requisitos funcionales (en notación EARS)

- **RF-1 (Desacoplamiento total del producto entregable)**: EL SISTEMA mantendrá `cmd/molu`, `cmd/hub`, `cmd/publisher-*` y `pkg/{mcp,hub,bridge,config,xolu,rpi,schema,taxonomy,telemetry}` completamente libres de importaciones, variables o referencias a `pkg/openui`; `make build` seguirá produciendo exactamente los 4 binarios normativos.
- **RF-2 (Mapeo de catálogo a ≥ 5 tipos de componente)**: CUANDO `MapCatalogToLibrary` recibe herramientas con o sin namespace (`walk`, `list`, `work_orders.CreateOrder`, `work_orders.ListOrders`, etc.), EL SISTEMA clasifica las herramientas entre `Query`, `Mutation`, `Table`, `Card`, `Chart` y `Generic` usando el verbo real (tras el `.` si tiene namespace) y conserva nombres de componente únicos vinculados al nombre MCP original.
- **RF-3 (System Prompt determinista y compacto)**: CUANDO `GeneratePrompt` genera un prompt desde un catálogo, EL SISTEMA producirá exactamente la misma salida ante invocaciones repetidas y su longitud será `<= 50%` del tamaño JSON del catálogo de entrada.
- **RF-4 (Parser completo y seguro)**: CUANDO `Parse` recibe un programa OpenUI Lang multi-línea con definiciones, listas, llamadas a componentes, `$variables` y acciones `@Run`/`@Set`/`@Reset`, EL SISTEMA construirá el árbol `ElementNode` resolviendo referencias hacia adelante; SI recibe entrada malformada, hostil o superior a los límites (`1 MiB` / `500` niveles), ENTONCES fallará con gracia retornando `Errors` descriptivos sin pánicos ni bucles infinitos.
- **RF-5 (Cliente MCP y ejecución `@Run`)**: CUANDO el sidecar inicia o recibe una interacción `@Run(tool, args)`, EL SISTEMA consumirá `tools/list` y `tools/call` de `molu` (vía `stdio` o `streamable-http`), propagando `tenant`/`roles` y preservando los 6 códigos de la taxonomía tipada (`NOT_OFFERED`, `NOT_FOUND`, `EMPTY`, `INVALID_TRANSITION`, `CONTRACT_VIOLATION`, `SUBSTRATE_UNAVAILABLE`).
- **RF-6 (Proveedores LLM Gemini y Claude)**: CUANDO `cmd/openui-demo` solicita generación al LLM, EL SISTEMA soportará tanto la API de **Gemini** (`OPENUI_LLM_PROVIDER=gemini`, `GEMINI_API_KEY`) como la API de **Claude** (`OPENUI_LLM_PROVIDER=claude`, `ANTHROPIC_API_KEY`) detrás de una interfaz `LLMClient` mockeable.
- **RF-7 (UI web autocontenida para la defensa)**: MIENTRAS `cmd/openui-demo` esté ejecutándose, EL SISTEMA servirá una interfaz web embebida (sin Node/npm) que permita seleccionar `tenant`/`roles`, enviar consultas al LLM, inspeccionar la UI generada y ejecutar `@Run` contra `molu` mostrando resultados o errores tipados.
- **RF-8 (Neutralidad y concurrencia)**: EL SISTEMA garantizará cero ocurrencias de la palabra restringida de producto en código/prompts de `pkg/openui` y `cmd/openui-demo`, y pasará `go test -v -race ./...` sin carreras de datos.

## Requisitos no funcionales

- **Rendimiento**: `GeneratePrompt` en `< 10 ms` para 200 herramientas.
- **Concurrencia**: `Parse`, `GeneratePrompt` y el servidor HTTP de `cmd/openui-demo` completamente seguros bajo `-race`.
- **Cero dependencias Node/npm**: Todo el backend y la UI embebida corren con la librería estándar de Go 1.27+.
- **Neutralidad de dominio**: Prohibido mencionar "Seam" en código, constantes, defaults o system prompts generados.

## Casos límite

- Catálogo vacío recibido de `molu`: `GeneratePrompt` genera librería válida con componente `root` placeholder.
- LLM responde texto plano o OpenUI Lang inválido o envuelto en bloques markdown ` ``` `: el extractor limpia fences opcionales y `Parse` retorna diagnóstico en `Errors` sin pánico; la UI muestra el error y la respuesta cruda.
- LLM invoca en `@Run` una herramienta inexistente o no admitida para el `tenant`/`roles` activos: `molu` responde `NOT_OFFERED` y la UI lo presenta con claridad para demostrar el Eje 1.
- `xolu` rechaza transición FSM o `XOLU-VL001`: `molu` devuelve `INVALID_TRANSITION` o `CONTRACT_VIOLATION` y la UI muestra el diagnóstico verbatim para demostrar el Eje 2 y la taxonomía.
- Sin API key de Gemini/Claude configurada: `cmd/openui-demo` informa el error claro de configuración al intentar generar (o permite modo inspección/ejecución manual directa).

## Fuera de alcance

- Modificar el protocolo o los endpoints de `cmd/molu`, `cmd/hub` o los publicadores de dominio.
- Implementar un runtime completo de React/TypeScript (`@openuidev/react-lang`) dentro de `molu`.
- Persistencia de sesiones de chat o historial en base de datos en `cmd/openui-demo`.

## Criterios de finalización

- [ ] `pkg/openui` con mapeo ≥ 5 tipos, prompt determinista y ≤ 50% del JSON, parser completo multi-línea/llamadas/acciones, y los 4 tests `*_KnownGap` convertidos en pruebas reales en verde.
- [ ] Cliente MCP (`stdio` y `streamable-http`) + ejecutor `@Run` con preservación de los 6 códigos de taxonomía tipada (§2.4).
- [ ] Adaptadores LLM (`Gemini` y `Claude`) cubiertos con tests unitarios (`httptest.Server`) y prueba de integración opt-in con aserciones.
- [ ] Binario independiente `cmd/openui-demo` con UI web embebida funcional contra un `molu` real.
- [ ] Cero acoplamiento en `cmd/molu` y paquetes core; `go test -v -race ./...`, `go vet ./...`, `make build` y chequeo de neutralidad en verde.
- [ ] Diagrama de secuencia `.mmd` y `.pdf` (`docs/diagrams/013-openui-sequence.{mmd,pdf}`) y [MEMORY.md](../../MEMORY.md) actualizados.

---

## Histórico de verificación previa (26-nov-2026)

El prototipo inicial de `pkg/openui` ya cuenta con protección contra bucles infinitos con `$variables` y entradas hostiles (límites `1 MiB` y `500` niveles), neutralidad verificada, rendimiento `< 10 ms` y concurrencia segura. Las 4 brechas documentadas entonces (`TestGeneratePrompt_Deterministic_KnownGap`, `TestMapToolCandidateToComponent_NamespacedVerbs_KnownGap`, `TestParse_ComponentCalls_KnownGap` y `TestParse_MultipleStatements_KnownGap`) pasan a ser los objetivos de las tareas T1–T3 del nuevo diseño desacoplado.
