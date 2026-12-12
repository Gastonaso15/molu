# Plan Técnico: Spec 017 — Modo Presentación al Cliente e Interactividad Avanzada en OpenUI Demo

## Archivos y Responsabilidades

- `pkg/openui/parser.go`:
  - Propagar referencias a `$variables` usadas en argumentos nombrados (`NamedArgs`) hacia `ElementNode.State` (`map[string]any`, clave `propName -> "$varName"`), preservando además el valor evaluado inicial en `ElementNode.Props`.
  - Asegurar que `ParseResult.Meta["state"]` exponga únicamente claves limpias de variables `$var` (sin duplicación ambigua) o normalizadas para hidratar el estado inicial del cliente.
- `pkg/openui/parser_test.go`:
  - Pruebas unitarias y de concurrencia (`-race`) verificando que `filterValue: $estado`, `activeTab: $tab` y bindings iniciales en `$var = "..."` quedan preservados en `ElementNode.State` y `ParseResult.Meta["state"]`.
- `cmd/openui-demo/main.go`:
  - Ampliar `parseResponse` y `generateResponse` con el campo opcional `InitialState map[string]any` (`json:"initial_state,omitempty"`) extraído de `ParseResult.Meta["state"]`.
  - Mantener intactos los contratos actuales de `/healthz`, `/api/catalog`, `/api/parse`, `/api/generate` y `/api/run`.
- `cmd/openui-demo/main_test.go`:
  - Pruebas unitarias para `POST /api/parse` y `POST /api/generate` validando `initial_state` y `root.state`, además de comprobar que `embeddedIndexHTML` incluye los marcadores clave de Modo Presentación y presets sin menciones prohibidas.
- `cmd/openui-demo/web/index.html`:
  - **Barra de Escenarios y Modo Presentación**: selector de 4 escenarios precargados en español (`buildPresentationPresets()`) + botón de alternancia `Modo Presentación` (colapsa columnas laterales y visor de código mediante clase CSS en `<body>`/`<main>`, mostrando un banner flotante/integrado para resultados de `@Run` y errores tipados §2.4 cuando los paneles laterales están ocultos).
  - **Hidratación y resolución reactiva de `$var`**: hidratar `state.bindings` y `state.initialBindings` desde `data.initial_state`; resolver dinámicamente props vinculados vía `node.state[propName]` (`resolvePropValue(node, key)`); actualizar `@Reset($var)` para restaurar `initialBindings[key]` si existía.
  - **Componentes interactivos nuevos**:
    - `Tabs` / `Tab`: barra de pestañas con soporte tanto de estado local como de binding reactivo `@Set($tab, "...")`.
    - `Badge`: píldora visual de estado/prioridad con variantes de color semánticas.
    - `Divider`: separador visual de secciones.
    - `Table` avanzada: buscador local instantáneo en cabecera, filtrado reactivo mediante `filterField` + `filterValue` (ligado a `$var` o literal), y selección de fila (`selectTo: "$var"` / `selectField: "id"` / `rowAction`) que dispara `@Set` o precarga automáticamente el campo correspondiente en formularios y panel `@Run`.

## Modelos y Contratos

- **Extensión de `ElementNode` (`pkg/openui/parser.go`)**:
  - `ElementNode.State` (`json:"state,omitempty"`) almacena pares `propKey -> "$varName"` cuando un argumento nombrado en `evalComponentCall` es `ExpressionNode{Type: "StateRef"}` (ej. `Table(rows: [...], filterField: "estado", filterValue: $filtro)` produce `node.Props["filterValue"] = "TODAS"` y `node.State["filterValue"] = "$filtro"`).
- **Extensión de `parseResponse` / `generateResponse` (`cmd/openui-demo/main.go`)**:
  - Campo nuevo `InitialState map[string]any` (`json:"initial_state,omitempty"`), construido filtrando claves `$var` desde `ParseResult.Meta["state"]` sin el prefijo `$`.

## Funciones Puras e Interfaces Desacopladas

- La lógica de extracción de `initial_state` en `cmd/openui-demo/main.go` será una función pura (`extractInitialState(meta map[string]any) map[string]any`) testeable sin red.
- Ningún paquete del núcleo (`cmd/molu`, `cmd/hub`, `cmd/publisher-*`, `pkg/{mcp,hub,bridge,config,xolu,rpi,schema,taxonomy,telemetry}`) importa `pkg/openui` ni se modifica en esta spec.

## Flujo de Interacción (Mermaid)

```mermaid
sequenceDiagram
    actor Presenter as Presentador / Cliente
    participant UI as index.html (OpenUI Renderer)
    participant Sidecar as cmd/openui-demo
    participant Molu as molu (MCP Server)

    Presenter->>UI: Selecciona escenario precargado y activa Modo Presentación
    UI->>Sidecar: POST /api/parse { program }
    Sidecar->>Sidecar: openui.Parse(program) -> ElementNode + state refs + initial_state
    Sidecar-->>UI: 200 OK { root, initial_state }
    UI->>UI: Hidrata state.bindings y renderiza Tabs, Charts, KPIs y Table filtrable
    opt El escenario incluye consultas *.List*
        UI->>Sidecar: POST /api/run { tenant, roles, tool: "work_orders.ListOrders" }
        Sidecar->>Molu: tools/call
        Molu-->>Sidecar: Resultado real o error tipado (§2.4)
        Sidecar-->>UI: JSON resultado / TypedError
    end
    Presenter->>UI: Clic en filtro (@Set) / pestaña (Tab) / fila de Table
    UI->>UI: Actualiza state.bindings y re-renderiza tabla/formularios al instante (<50 ms)
    Presenter->>UI: Clic en acción @Run (p. ej. walk o CreateOrder)
    UI->>Sidecar: POST /api/run { tenant, roles, tool, args }
    Sidecar->>Molu: tools/call
    Molu-->>Sidecar: Resultado o INVALID_TRANSITION / NOT_OFFERED / CONTRACT_VIOLATION
    Sidecar-->>UI: Muestra diagnóstico tipado en banner de presentación y panel Axis 2
```

## Concurrencia y Resiliencia

- `pkg/openui/parser.go` sigue sin estado mutable compartido entre llamadas a `Parse`; cada invocación instancia su propio `Parser` y `evalContext`.
- `cmd/openui-demo/web/index.html` protege las consultas asíncronas de escenarios con `state.runToken` para descartar respuestas obsoletas si el presentador cambia rápido de escenario.
- Cero dependencias externas en runtime: todo servido desde `//go:embed web/index.html`.

## Decisiones Técnicas y Alternativas Descartadas

- **Decisión 1 — Preservar referencias `$var` en `ElementNode.State` en lugar de re-parsear en el navegador**:
  - *Justificación*: Mantener el parser en Go como única fuente de verdad simplifica el JS del navegador y garantiza coherencia con los tests Go bajo `-race`.
  - *Alternativa descartada*: Escribir un segundo parser de OpenUI Lang en JavaScript; descartado por duplicar lógica y arriesgar divergencias.
- **Decisión 2 — Modo Presentación controlado por estado CSS en la misma página (`index.html`)**:
  - *Justificación*: Permite alternar instantáneamente entre la vista ejecutiva limpia y los paneles técnicos (Eje 1, Eje 2, código OpenUI) si el cliente pregunta cómo funciona por debajo, conservando variables y datos cargados.
  - *Alternativa descartada*: Servir una ruta `/present` separada; descartado porque perdería el paso fluido de vista limpia a inspección técnica en vivo.
- **Decisión 3 — Solo modo conectado a `molu`/`xolu` para `@Run`**:
  - *Justificación*: Según definición explícita del usuario, `@Run` debe reflejar siempre ejecuciones reales y errores tipados auténticos (§2.4), mientras los datos precargados viven en los programas OpenUI Lang de los escenarios o en datos semilla de `xolu`.

## Matriz de Cobertura de Requisitos

| Requisito | Implementación | Verificación |
| :--- | :--- | :--- |
| **RF-1** (Desacoplamiento núcleo) | Sin cambios en `cmd/molu`, `cmd/hub`, `pkg/` core | `go build ./...`, `make build`, verificación de imports |
| **RF-2** (4 escenarios precargados ES) | `cmd/openui-demo/web/index.html` (`PRESENTATION_PRESETS`) | `TestDemoServer_EmbeddedUIPresentationFeatures` + revisión JS `node --check` |
| **RF-3** (Modo Presentación) | `cmd/openui-demo/web/index.html` (CSS `.presentation-mode` + toggle + toast) | `TestDemoServer_EmbeddedUIPresentationFeatures` + `node --check` |
| **RF-4** (`Tabs` / `Tab`) | `cmd/openui-demo/web/index.html` (`renderTabsNode`) | `node --check` + parse de escenario con `Tabs`/`Tab` en `TestParse_*` |
| **RF-5** (`Table` filtrable y seleccionable) | `cmd/openui-demo/web/index.html` (`renderTableNode` + `applyRowSelection`) | `node --check` + `TestParse_TableFilterAndSelectStateRefs` |
| **RF-6** (Propagación `$var` en props e `initial_state`) | `pkg/openui/parser.go` + `cmd/openui-demo/main.go` | `TestParse_NamedArgStateRefPreserved`, `TestDemoServer_ParseReturnsInitialState` |
| **RF-7** (Taxonomía §2.4 en presentación) | `cmd/openui-demo/web/index.html` (`showRunResult` / `showRunError` + banner presentación) | `TestDemoServer_RunTypedErrorPreserved` + verificación visual/JS |
| **RF-8** (Neutralidad y concurrencia) | Todo `pkg/openui` y `cmd/openui-demo` | `go test -v -race ./...`, `go vet ./...`, chequeo de neutralidad |

## Estrategia de Tests

- Tests Go unitarios y de concurrencia: `go test -v -race ./pkg/openui/... ./cmd/openui-demo/...` y suite completa `go test -v -race ./...`.
- Validación de JavaScript embebido: extracción del `<script>` de `cmd/openui-demo/web/index.html` y ejecución de `node --check` (si `node` está disponible en el entorno).
- Compilación de verificación: `make build`, `make build-openui-demo` y `go vet ./...`.
