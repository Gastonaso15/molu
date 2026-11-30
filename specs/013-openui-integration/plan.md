# Plan Técnico: Spec 013 — Integración OpenUI Desacoplada (Demo para Defensa)

## Principio de Desacoplamiento

Ningún archivo bajo `cmd/molu/`, `cmd/hub/`, `cmd/publisher-*` o `pkg/{mcp,hub,bridge,config,xolu,rpi,schema,taxonomy,telemetry}` se modifica ni importa `pkg/openui`. Toda la funcionalidad vive en `pkg/openui/` y en el binario opcional de demostración `cmd/openui-demo/` (compilable con `make build-openui-demo` o `go run ./cmd/openui-demo`).

---

## Archivos y Responsabilidades

| Archivo | Responsabilidad |
| :--- | :--- |
| `pkg/openui/component.go` | Mapeo corregido de `ToolCandidate` → `ComponentDef` (≥ 5 tipos: `Query`, `Mutation`, `Table`, `Card`, `Chart`, `Generic`, extrayendo el verbo tras el namespace `.` y preservando `ToolName` MCP único) y `GenerateSystemPrompt()` determinista con `formatSchema` compacto (≤ 50% del JSON). |
| `pkg/openui/prompt.go` | `GeneratePrompt(PromptOptions)` determinista y compacto (firmas concisas tipo `CreateOrder(title: string, ...)` en lugar de dumps verbosos de Go `map[...]`). |
| `pkg/openui/parser.go` | Tokenizer extendido (`@`, `+`, `-`, `*`, `/`, `[`, `]`, `(`, `)`, `,`, `.`), parser Pratt corregido (sin devorar statements contiguas), soporte de listas `[...]`, llamadas `Nombre(arg1, ...)`, accesos `a.b`, acciones `@Run`/`@Set`/`@Reset` y evaluador con resolución de forward references y bindings. |
| `pkg/openui/prompt_test.go` & `parser_test.go` | Tests unitarios y de concurrencia (`-race`) incluyendo los 4 casos antes marcados `*_KnownGap`, comprobación de ratio `<= 50%` contra catálogo real de ~49 herramientas y evaluación de `@Run`/`@Set`/`@Reset`. |
| `pkg/openui/mcp_client.go` & `_test.go` | Cliente MCP ligero (`stdio` subproceso o HTTP `streamable-http` hacia `molu`) implementando `FetchCatalog(ctx, tenant, roles)` (`tools/list`) y `CallTool(ctx, tenant, roles, name, args)` (`tools/call`), decodificando `isError: true` a `*taxonomy.TypedError` o resultado JSON. |
| `pkg/openui/llm.go` & `llm_test.go` | Interfaz `LLMClient` (`Generate(ctx, systemPrompt, userPrompt) (string, error)`) con adaptadores `GeminiClient` (REST `generateContent`) y `ClaudeClient` (Messages API), limpiador de bloques ` ``` `, configurables por env y probados con `httptest.Server`. |
| `pkg/openui/integration_test.go` | Prueba de integración opt-in (`OPENUI_LLM_PROVIDER` / `GEMINI_API_KEY` / `ANTHROPIC_API_KEY` / `OLLAMA_MODEL`) con aserciones reales sobre el árbol `ParseResult` (se omite limpiamente si no hay credenciales ni Ollama). |
| `cmd/openui-demo/main.go` & `main_test.go` | Servidor HTTP local del demo (`:8095` por defecto): conecta por MCP a `molu`, expone `/api/catalog`, `/api/generate`, `/api/run`, `/healthz` y sirve la UI web embebida. |
| `cmd/openui-demo/web/index.html` | Frontend estático autocontenido (`//go:embed`, cero `npm`): selector de `tenant`/`roles`, prompt en lenguaje natural, renderer recursivo de `ElementNode` (`Stack`, `Card`, `Table`, `Query`/`Form`, `Mutation`, `Chart`, texto/variables `$`), ejecución `@Run` interactiva y panel de diagnóstico tipado + árbol/código OpenUI Lang. |
| `docs/diagrams/013-openui-sequence.mmd` & `.pdf` | Diagrama de secuencia del flujo desacoplado: `Tribunal (Browser) -> cmd/openui-demo -> molu (MCP) -> LLM -> Parser -> @Run -> molu -> Hub/xolu`. |

---

## Modelos y Contratos

### 1. Mapeo herramienta → componente (`ComponentDef`)
```go
type ComponentDef struct {
    Name        string         // Nombre válido OpenUI Lang único (ej. "WorkOrdersCreateOrder", "List")
    ToolName    string         // Nombre exacto MCP para @Run (ej. "work_orders.CreateOrder", "list")
    Type        ComponentType  // Query | Mutation | Table | Card | Chart | Generic
    Params      []ParamSpec    // Resumen compacto {Name, Type, Required} extraído de InputSchema
    Actions     []string       // @Run, @Set, @Reset
    Description string         // Descripción corta (acotada para eficiencia de tokens)
}
```
- **Regla de clasificación por verbo** (sobre el nombre sin namespace; p. ej. `work_orders.ListOrders` → `listorders`):
  - `chart*` | `graph*` | `metric*` | `report*` → `ComponentChart`
  - `list*` | `table*` | `grid*` | `search*` | `find*` | `history*` → `ComponentTable`
  - `get*` | `describe*` | `machine_state` | `check*` | `openings*` → `ComponentCard` (o `ComponentQuery` para `query*` / `cal_check` / `cal_openings`)
  - `query*` | `cal_*` (lectura) → `ComponentQuery`
  - `create*` | `update*` | `advance*` | `claim*` | `assign*` | `register*` | `record*` | `settle*` | `publish*` | `set*` | `execute*` | `confirm*` | `walk` | `cal_propose` | `cal_confirm` → `ComponentMutation`
  - Resto → `ComponentGeneric`
  *(Garantiza ≥ 5 tipos distintos en cualquier catálogo con CRUD + consultas/primitivos).*

### 2. Compactación del System Prompt (≤ 50% del JSON)
En lugar de volcar `fmt.Sprintf("%s: %v", k, v)` con todo el JSON Schema crudo:
- Se emite una línea compacta por herramienta:
  `WorkOrdersCreateOrder[Mutation] -> "work_orders.CreateOrder"(title:str!, template_id:str, ...) // <resumen ≤ 80 chars>`
- Para 49 herramientas reales (~49.7 KB en JSON), esto reduce el prompt a ~6–12 KB (~15–25% del JSON), muy por debajo del tope del 50%, y manteniendo orden lexicográfico en todos los slices/mapas.

### 3. AST y Runtime del Parser (`pkg/openui/parser.go`)
- Nuevos `TokenType`: `TokenAt` (`@`), `TokenPlus`, `TokenMinus`, `TokenStar`, `TokenSlash`.
- `ExpressionNode` soporta además:
  - `Type: "Call"` (`Identifier`: nombre del componente o `@Run`/`@Set`/`@Reset`, `Args`: `[]*ExpressionNode`)
  - `Type: "List"` (`Items`: `[]*ExpressionNode`)
  - `Type: "Member"` (acceso `a.b.c`)
- `ElementNode` representa componentes reales (`Type: "Stack" | "CardHeader" | "Table" | "Form" | "WorkOrdersCreateOrder" | ...`, `Props`, `Children`, `Action` cuando hay `@Run`/`@Set`/`@Reset`), resolviendo identificadores definidos en cualquier orden (forward references) sin ciclos infinitos (`visited` guard en evaluación).

### 4. Diagrama de Secuencia (Mermaid)

```mermaid
sequenceDiagram
    autonumber
    participant User as Tribunal (Navegador)
    participant Demo as cmd/openui-demo (:8095)
    participant Molu as molu (MCP stdio/HTTP)
    participant LLM as Gemini / Claude API
    participant Xolu as Hub + Publicadores + xolu

    User->>Demo: Selecciona tenant/roles y envía consulta
    Demo->>Molu: tools/list {tenant, roles}
    Molu-->>Demo: Superficie admitida (primitivos + dominio)
    Demo->>Demo: MapCatalogToLibrary + GeneratePrompt (≤50% JSON)
    Demo->>LLM: System Prompt + consulta del usuario
    LLM-->>Demo: Programa OpenUI Lang
    Demo->>Demo: openui.Parse(programa) -> ElementNode tree
    Demo-->>User: Renderiza UI interactiva (Table/Card/Form/Chart)

    User->>Demo: Clic en acción @Run(tool, args)
    Demo->>Molu: tools/call {name, arguments, tenant, roles}
    Molu->>Xolu: Ejecución (Eje 1 RPI + Eje 2 FSM/Bridge)
    Xolu-->>Molu: Resultado OK o error tipado (§2.4)
    Molu-->>Demo: CallToolResult (o isError con JSON tipado)
    Demo-->>User: Actualiza UI o muestra código tipado verbatim
```

---

## Matriz de Cobertura de Requisitos

| RF | Implementación | Verificación |
| :--- | :--- | :--- |
| **RF-1** | Sin cambios ni imports en núcleo `cmd/molu`, `cmd/hub`, `pkg/*` | `grep -rn openui cmd/molu cmd/hub pkg/` (solo `pkg/openui`) |
| **RF-2** | `pkg/openui/component.go` | `TestMapToolCandidateToComponent*` (≥ 5 tipos en catálogo real) |
| **RF-3** | `pkg/openui/component.go`, `prompt.go` | `TestGeneratePrompt_Deterministic`, `TestGeneratePrompt_CompactSize` |
| **RF-4** | `pkg/openui/parser.go` | `TestParse_ComponentCalls`, `TestParse_MultipleStatements`, `TestParse_ActionsAndLists`, `TestParse_TerminatesOnHostileInput` |
| **RF-5** | `pkg/openui/mcp_client.go` | `TestMCPClient_ListAndCall_StdioAndHTTP`, preservación de los 6 códigos §2.4 |
| **RF-6** | `pkg/openui/llm.go` | `TestLLMClients_GeminiAndClaude` (`httptest.Server`) + `integration_test.go` |
| **RF-7** | `cmd/openui-demo/main.go`, `web/index.html` | `cmd/openui-demo/main_test.go` (`/api/catalog`, `/api/generate`, `/api/run`, UI embebida) |
| **RF-8** | Neutralidad y `-race` | `go test -v -race ./...` + chequeo de neutralidad |
