# Tareas: Spec 017 — Modo Presentación al Cliente e Interactividad Avanzada en OpenUI Demo

- [x] **T1. Propagar referencias `$var` en `ElementNode.State` e hidratar `initial_state` en `/api/parse` y `/api/generate`.** RF-6
  - Hecho cuando: existen tests en `pkg/openui/parser_test.go` (`TestParse_NamedArgStateRefPreserved`) y `cmd/openui-demo/main_test.go` (`TestDemoServer_ParseAndGenerateInitialState`) que pasan en verde con `go test -v -race ./pkg/openui/... ./cmd/openui-demo/...`.

- [x] **T2. Implementar Modo Presentación, banner de resultados §2.4 e hidratación/resolución reactiva de `$var` en `cmd/openui-demo/web/index.html`.** RF-3, RF-6, RF-7
  - Hecho cuando: la UI permite alternar Modo Presentación sin perder `state.bindings`, muestra resultados y códigos tipados (§2.4) en un banner claro dentro del canvas, restaura `@Reset($var)` al valor inicial y pasa `node --check` sobre el `<script>` embebido.

- [x] **T3. Implementar componentes `Tabs`/`Tab`, `Badge`, `Divider` y `Table` filtrable/seleccionable en tiempo real en `cmd/openui-demo/web/index.html`.** RF-4, RF-5
  - Hecho cuando: `Tabs`/`Tab` conmutan vistas (con y sin `$var`), `Table` filtra en vivo por buscador local y por `filterField`/`filterValue` ligado a `@Set($var, ...)`, permite seleccionar fila propagando `$var` / precargando formularios, y pasa `node --check`.

- [x] **T4. Agregar selector de 4 escenarios precargados en español (`work_orders`, `issues`, `walk`/`find`/`get`) y botones rápidos de presentación.** RF-2, RF-8
  - Hecho cuando: el selector carga en un clic los 4 escenarios (resumen ejecutivo con datos precargados, operación en vivo, flujo FSM con rechazo `INVALID_TRANSITION`, aislamiento por rol/tenant `NOT_OFFERED`), sin menciones a la palabra restringida de producto y pasando `node --check`.

- [x] **T5. Validación integral de neutralidad, desacoplamiento, tests HTML/Go y compilación.** RF-1, RF-7, RF-8
  - Hecho cuando: `cmd/openui-demo/main_test.go` valida marcadores de presentación en `embeddedIndexHTML`, `go test -v -race ./...`, `go vet ./...`, `make build`, `make build-openui-demo`, `node --check` y el chequeo de cero imports de `pkg/openui` en núcleo pasan en verde, y `MEMORY.md` queda actualizado.
