# Tareas: Spec 013 — Integración OpenUI Desacoplada (Demo para Defensa)

Una tarea por vez, con TDD (`go test -v -race ./...`). Al terminar cada una: marcar `[x]`, actualizar `MEMORY.md` y parar para confirmación.

- [ ] **T1. Mapeo de catálogo a ≥ 5 tipos de componente sin perder nombre de herramienta.** RF-2, RF-8
  - **Archivos**: `pkg/openui/component.go`, `pkg/openui/prompt_test.go`
  - **Qué hacer**: Clasificar por verbo real (extrayendo el nombre tras `.` cuando tiene namespace) entre `Query`, `Mutation`, `Table`, `Card`, `Chart` y `Generic`; conservar nombre OpenUI único (`Name`) y el identificador MCP exacto (`ToolName`); levantar `TestMapToolCandidateToComponent_NamespacedVerbs_KnownGap` y probar ≥ 5 tipos distintos sobre un catálogo representativo (primitivos + `work_orders.*` + `issues.*`).
  - **Hecho cuando**: `go test -v -race ./pkg/openui/...` pasa con el test de nombres con namespace en verde (sin `t.Skip`).

- [ ] **T2. System Prompt determinista y compacto (≤ 50% del tamaño JSON).** RF-3, RF-8
  - **Archivos**: `pkg/openui/component.go`, `pkg/openui/prompt.go`, `pkg/openui/prompt_test.go`
  - **Qué hacer**: Ordenar mapas de funciones y propiedades en `GenerateSystemPrompt` / `formatFunctionParams`; reemplazar el volcado crudo `formatSchema` por firmas tipadas compactas (`Tool(arg:type!, ...)` + descripción corta) de modo que el prompt pese `<= 50%` del JSON equivalente; levantar `TestGeneratePrompt_Deterministic_KnownGap` y añadir test de ratio de bytes con catálogo de ~49 herramientas.
  - **Hecho cuando**: `go test -v -race ./pkg/openui/...` pasa con determinismo en 30+ repeticiones, ratio `<= 50%` y `< 10 ms` para 200 herramientas.

- [ ] **T3. Parser completo de OpenUI Lang (multi-línea, llamadas, listas, acciones y forward references).** RF-4, RF-8
  - **Archivos**: `pkg/openui/parser.go`, `pkg/openui/parser_test.go`
  - **Qué hacer**: Añadir tokens `@`, `+`, `-`, `*`, `/`; corregir el bug del bucle de `parseExpression` que devoraba la siguiente statement; soportar listas `[...]`, llamadas `Nombre(args...)`, accesos `a.b`, acciones `@Run`/`@Set`/`@Reset` y resolución de forward references con guardia anti-ciclos; levantar `TestParse_ComponentCalls_KnownGap` y `TestParse_MultipleStatements_KnownGap` manteniendo intactos los límites contra entradas hostiles.
  - **Hecho cuando**: `go test -v -race ./pkg/openui/...` pasa evaluando programas multi-línea reales (`Stack([header, form, tbl])`, `$vars`, `@Run(...)`) sin `t.Skip` ni data races.

- [ ] **T4. Cliente MCP y ejecutor de acciones `@Run` contra `molu`.** RF-1, RF-5, RF-8
  - **Archivos**: `pkg/openui/mcp_client.go`, `pkg/openui/mcp_client_test.go`
  - **Qué hacer**: Implementar `MCPClient` (soportando `stdio` subproceso y `streamable-http` hacia `molu`) con `FetchCatalog(ctx, tenant, roles)` y `CallTool(ctx, tenant, roles, name, args)` que parsea `isError: true` a `*taxonomy.TypedError` preservando intactos los 6 códigos de taxonomía (§2.4); validar desacoplamiento total respecto al núcleo de `molu`.
  - **Hecho cuando**: `go test -v -race ./pkg/openui/...` pasa probando `tools/list`, `tools/call` exitoso y propagación de los 6 códigos tipados contra un `mcp.Server` real en memoria / HTTP de prueba.

- [ ] **T5. Adaptadores LLM (`Gemini` y `Claude`) + pruebas con `httptest.Server` e integración.** RF-6, RF-8
  - **Archivos**: `pkg/openui/llm.go`, `pkg/openui/llm_test.go`, `pkg/openui/integration_test.go`
  - **Qué hacer**: Definir interfaz `LLMClient` e implementar `GeminiClient` (`generateContent`) y `ClaudeClient` (`v1/messages`) con `net/http` estándar + factory desde env (`OPENUI_LLM_PROVIDER`, `GEMINI_API_KEY`, `ANTHROPIC_API_KEY`) y limpieza de code fences; actualizar `integration_test.go` para soportar Gemini/Claude/Ollama con aserciones reales (omitiéndose limpiamente sin credenciales).
  - **Hecho cuando**: `go test -v -race ./pkg/openui/...` pasa validando request/response y manejo de errores de ambos proveedores vía `httptest.Server`.

- [ ] **T6. Servidor HTTP del sidecar `cmd/openui-demo` (backend de la demo).** RF-1, RF-5, RF-6, RF-7, RF-8
  - **Archivos**: `cmd/openui-demo/main.go`, `cmd/openui-demo/main_test.go`
  - **Qué hacer**: Implementar binario independiente que conecta con `molu` (`OPENUI_MOLU_TRANSPORT=stdio|http`, `OPENUI_MOLU_CMD` / `OPENUI_MOLU_URL`, `OPENUI_DEMO_ADDR=:8095`) y expone `/api/catalog`, `/api/generate` (catálogo → prompt → LLM → `Parse`), `/api/run` (ejecuta herramienta vía `molu` preservando taxonomía), `/healthz` y archivos estáticos embebidos.
  - **Hecho cuando**: `go test -v -race ./cmd/openui-demo/...` verifica los endpoints API con mocks de MCP y LLM, y compila limpio con `go build ./cmd/openui-demo`.

- [ ] **T7. UI web autocontenida embebida para la defensa ante el tribunal.** RF-7, RF-8
  - **Archivos**: `cmd/openui-demo/web/index.html`, `cmd/openui-demo/main.go`, `cmd/openui-demo/main_test.go`
  - **Qué hacer**: Crear interfaz HTML/CSS/JS autocontenida (`//go:embed web/index.html`, sin dependencias externas/CDN obligatorias) con: selector de `tenant`/`roles`, entrada de prompt en lenguaje natural, renderizado interactivo de `ElementNode` (`Stack`, `Card`, `Table`, `Form`/`Query`/`Mutation`, `Chart`, texto y `$variables`), disparo de `@Run` contra `/api/run` mostrando respuestas y errores tipados (`INVALID_TRANSITION`, `CONTRACT_VIOLATION`, `NOT_OFFERED`, etc.) y visor opcional del código OpenUI Lang generado.
  - **Hecho cuando**: `cmd/openui-demo/main_test.go` verifica entrega HTML (`200 OK`) y `go test -v -race ./...` pasa en verde.

- [ ] **T8. Diagrama de secuencia `.mmd`/`.pdf`, Makefile opcional y cierre de Spec 013.** RF-1 a RF-8
  - **Archivos**: `docs/diagrams/013-openui-sequence.mmd`, `docs/diagrams/013-openui-sequence.pdf`, `makefile`, `specs/013-openui-integration/spec.md`, `MEMORY.md`
  - **Qué hacer**: Añadir target opcional `build-openui-demo` en `makefile` (sin alterar `make build` de los 4 binarios normativos), generar diagrama de secuencia `.mmd` y renderizar `.pdf` con `-b white`, verificar cero imports de `pkg/openui` desde el núcleo, pasar `go test -count=1 -race ./...`, `go vet ./...`, neutralidad y actualizar `MEMORY.md`.
  - **Hecho cuando**: Todos los criterios de finalización de `spec.md` están en verde y marcados `[x]`.
