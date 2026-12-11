# Spec 017 — Modo Presentación al Cliente e Interactividad Avanzada en OpenUI Demo

Estado: implementada

## Contexto y objetivo

La integración OpenUI actual ([Spec 013](../013-openui-integration/spec.md)) ofrece un banco de pruebas técnico (`cmd/openui-demo`) orientado a depuración y defensa académica. Para realizar presentaciones comerciales o demostraciones guiadas ante clientes con datos precargados y alta interactividad sin depender de edición manual de código ni de la latencia/variabilidad del LLM en vivo, se extiende `cmd/openui-demo` (y la propagación de referencias `$var` en `pkg/openui` si aplica) manteniendo **100% desacoplado** el núcleo entregable (`cmd/molu`, `cmd/hub`, `cmd/publisher-*` y `pkg/{mcp,hub,bridge,config,xolu,rpi,schema,taxonomy,telemetry}`).

## Usuarios / Actores

- **Presentador / Operador comercial**: Conduce la demo frente al cliente alternando entre escenarios precargados, activando el modo presentación limpio y disparando filtros, pestañas o ejecuciones `@Run` en un clic.
- **Cliente espectador**: Visualiza métricas, gráficos, tablas filtrables, formularios y diagnósticos tipados en tiempo real dentro de una interfaz ejecutiva sin ruido técnico de desarrollo.
- **Sidecar `cmd/openui-demo`**: Sirve la UI web embebida, gestiona presets precargados en español, parsea programas OpenUI Lang (`POST /api/parse`) y delega siempre las ejecuciones `@Run` a `molu` (`POST /api/run`) sin simulador offline.
- **`molu` + Hub + `xolu` (en modo conectado)**: Responden a `tools/list` y `tools/call` manteniendo intactos el Eje 1 (RPI), el Eje 2 (FSM/Bridge) y la taxonomía tipada (§2.4).

## Historias de usuario

- **HU-1**: Como presentador, quiero elegir entre varios escenarios precargados en OpenUI Lang desde un selector rápido para recorrer distintas capacidades del producto sin copiar ni pegar código durante la reunión.
- **HU-2**: Como presentador, quiero activar un "Modo Presentación" que oculte los paneles técnicos (catálogo crudo, editor de código, JSON de depuración) para mostrar al cliente una aplicación limpia y enfocada, pudiendo reabrir el detalle técnico bajo demanda.
- **HU-3**: Como cliente/operador, quiero interactuar con pestañas (`Tabs`), tablas con búsqueda/filtrado instantáneo ligado a `@Set($var, ...)` y selección de filas que precarguen formularios o acciones `@Run`, viendo resultados y gráficos actualizados al instante.
- **HU-4**: Como presentador, quiero contar con escenarios y datos precargados realistas en español (sobre `work_orders`, `issues` y primitivos `walk`/`find`/`get`) para mostrar gráficos y tablas al instante y ejecutar acciones `@Run` reales contra `molu`/`xolu` durante la demostración.

## Ejes de Control Involucrados

- **Eje 1 (Qué se ofrece)**: Al cambiar `tenant` / `roles` (o usar presets de control de acceso), `cmd/openui-demo` sigue consultando `tools/list` en `molu`; intentar invocar herramientas fuera de alcance devuelve `NOT_OFFERED` sin colapsar el diagnóstico.
- **Eje 2 (Qué puede ejecutarse)**: Las acciones `@Run` en botones o filas seleccionadas atraviesan `ExecutionBridge` y las FSMs de `xolu`, preservando `INVALID_TRANSITION` verbatim y `CONTRACT_VIOLATION` con campos infractores.

## Convención de Nombres de Herramienta

- Se mantiene estrictamente la convención §2.6: primitivos genéricos sin namespace (`walk`, `find`, `get`, `list`, `describe`, etc.) y funciones de dominio con `namespace.Nombre` (`work_orders.ListOrders`, `work_orders.CreateOrder`, `issues.ListIssues`, etc.).
- Los nuevos componentes visuales de presentación en OpenUI Lang (`Tabs`, `Tab`, `Badge`, `Divider`, filtros reactivos en `Table`) son componentes de UI declarativa y no alteran ni crean herramientas MCP en `molu`.

## Definiciones

- **Escenario / Preset**: Programa OpenUI Lang precargado y autocontenido (con título, descripción breve y datos iniciales embebidos o consultas en vivo) seleccionable desde la barra de presentación.
- **Modo Presentación**: Estado visual de `cmd/openui-demo/web/index.html` que colapsa las columnas laterales técnicas (Axis 1 y Axis 2) y el visor de código, maximizando el canvas interactivo y mostrando controles mínimos de navegación entre escenarios.
- **Binding Reactivo `$var` en Props**: Propagación de referencias `$variable` en propiedades de componentes (como `filterValue`, `activeTab`, `selectedId` o texto dinámico) para que `@Set($var, val)` y `@Reset($var)` re-evalúen filtros, pestañas y formularios en cliente sin llamadas al LLM.

## Requisitos funcionales (en notación EARS)

- **RF-1 (Desacoplamiento estricto del núcleo)**: EL SISTEMA mantendrá `cmd/molu`, `cmd/hub`, `cmd/publisher-*` y `pkg/{mcp,hub,bridge,config,xolu,rpi,schema,taxonomy,telemetry}` sin importaciones ni referencias a `pkg/openui` o a los presets de presentación; `make build` seguirá generando exclusivamente los 4 binarios normativos.
- **RF-2 (Selector de escenarios precargados en español)**: CUANDO el usuario abra `cmd/openui-demo`, EL SISTEMA ofrecerá un selector rápido con al menos 4 escenarios precargados en español sobre `work_orders`, `issues` y primitivos genéricos (`walk`, `find`, `get`) listos para presentar en un clic: (1) resumen ejecutivo con KPIs, gráficos y tabla filtrable; (2) operación en vivo sobre órdenes e incidencias conectada a `molu`/`xolu`; (3) flujo FSM con rechazo de guarda `INVALID_TRANSITION`; y (4) aislamiento por rol/tenant con `NOT_OFFERED`.
- **RF-3 (Modo Presentación con alternancia instantánea)**: CUANDO el usuario active el "Modo Presentación", EL SISTEMA ocultará los paneles técnicos laterales y el editor de código para exhibir el canvas a ancho completo; SI el usuario desactiva dicho modo o abre el inspector técnico, ENTONCES EL SISTEMA restaurará la vista completa de workbench sin perder el estado actual (`state.bindings` ni resultados cargados).
- **RF-4 (Navegación por pestañas `Tabs` / `Tab`)**: CUANDO un programa OpenUI Lang defina un contenedor `Tabs([Tab("...", ...), ...])` (con soporte opcional de binding `$tab` vía `@Set`), EL SISTEMA renderizará pestañas navegables en un clic que conmuten el contenido visible manteniendo intacto el estado de las demás variables y datos.
- **RF-5 (Tablas filtrables al instante y selección de fila)**: CUANDO `Table` reciba `rows: [...]` (embebidos o provenientes de consultas) junto con propiedades opcionales de filtrado (`filterField`, `filterValue` ligado a `$var` o buscador en vivo en la propia tabla) o de selección (`selectTo: "$var"` / `@Set`), EL SISTEMA filtrará las filas en cliente en tiempo real al cambiar `$var` o el texto de búsqueda y permitirá hacer clic en una fila para propagar su identificador a `$var` y precargar formularios o acciones `@Run`.
- **RF-6 (Propagación de `$variables` en propiedades)**: CUANDO `pkg/openui/parser.go` evalúe argumentos nombrados cuyo valor sea una referencia `$var` (por ejemplo `filterValue: $estado` o `active: $tab`), EL SISTEMA preservará la referencia al identificador `$var` (por ejemplo en metadatos de estado del `ElementNode`) para que la UI re-evalue dinámicamente cualquier cambio efectuado por `@Set` o `@Reset`.
- **RF-7 (Preservación íntegra de taxonomía en modo conectado)**: CUANDO se ejecute una acción `@Run` contra `molu`, EL SISTEMA preservará sin colapsar los 6 códigos tipados (§2.4: `NOT_OFFERED`, `NOT_FOUND`, `EMPTY`, `INVALID_TRANSITION` verbatim, `CONTRACT_VIOLATION`, `SUBSTRATE_UNAVAILABLE`), mostrándolos de forma legible tanto en modo workbench como en un banner/toast claro dentro del modo presentación.
- **RF-8 (Neutralidad y concurrencia)**: EL SISTEMA garantizará cero menciones a la palabra restringida de producto en código, constantes, presets o textos por defecto de `pkg/openui` y `cmd/openui-demo`, y superará `go test -v -race ./...` y `go vet ./...` sin errores ni carreras de datos.

## Requisitos no funcionales

- **Cero dependencias externas de frontend**: Toda la UI continúa embebida vía `//go:embed` en `cmd/openui-demo/web/index.html` con HTML/CSS/JS nativo (sin Node/npm).
- **Validación sintáctica JS**: El bloque `<script>` extraído de `cmd/openui-demo/web/index.html` debe superar `node --check` antes de cerrar cualquier tarea sobre la UI.
- **Rendimiento en cliente**: Filtrado de tablas, cambio de pestañas y re-renderizado de `$variables` instantáneos (`< 50 ms` para cientos de filas).
- **Concurrencia**: Cero data races en `pkg/openui` y `cmd/openui-demo` bajo `go test -v -race ./...`.

## Casos límite

- Programa OpenUI Lang con `$var` no inicializada en `filterValue`: la tabla muestra todas las filas sin filtrar ni arrojar error.
- Escenario precargado que referencia herramientas `work_orders.*` o `issues.*` cuando `molu` no está conectado o tiene un rol restringido: la parte precargada (KPIs, gráficos, tablas estáticas, pestañas) renderiza normalmente y el `@Run` siempre intenta invocar `molu` reportando `SUBSTRATE_UNAVAILABLE` o `NOT_OFFERED` según corresponda.
- Tabla con `rows: []` o filtro sin coincidencias: muestra un estado vacío limpio (sin *padding* artificial).
- Cambio de escenario mientras hay consultas `autoRunQueries` en vuelo: el `runToken` invalida respuestas previas para evitar mezcla de datos entre escenarios.

## Fuera de alcance

- Modificar `cmd/molu`, `cmd/hub`, `cmd/publisher-*` o los paquetes core de `pkg/`.
- Persistencia en base de datos de escenarios creados por el usuario en el navegador (aunque sí puede contemplarse exportación/copia del programa OpenUI Lang si se solicita).
- Autenticación multiusuario o control de acceso propio dentro de `cmd/openui-demo`.

## Criterios de finalización

- [x] `pkg/openui` preserva referencias `$var` en props nombradas con cobertura de tests unitarios bajo `-race`.
- [x] `cmd/openui-demo/web/index.html` implementa selector de escenarios precargados, modo presentación, `Tabs`/`Tab`, tablas filtrables/seleccionables y banners claros de resultado/taxonomía, validado con `node --check`.
- [x] Tests de servidor/UI en `cmd/openui-demo/main_test.go` y `pkg/openui/*_test.go` en verde con `go test -v -race ./...` y `go vet ./...`.
- [x] Verificación de neutralidad (cero "Seam") y cero acoplamiento en el núcleo entregable (`make build`).
- [x] `MEMORY.md` actualizado al cierre de cada fase.

## Decisiones de clarificación resueltas (10-dic-2026)

- **Ejecución `@Run` siempre conectada**: No se incluye simulador/mock offline en la UI; `@Run` invoca siempre `molu`/`xolu` reales vía `/api/run` para preservar la autenticidad de la arquitectura y la taxonomía tipada (§2.4).
- **Idioma de presentación**: Las etiquetas del Modo Presentación y los textos de los escenarios precargados se redactan en **español** orientados al cliente, manteniendo código Go, identificadores, nombres de herramientas MCP, tests y comentarios de código en **inglés**.
- **Dominio de los escenarios**: Los datos precargados cubren `work_orders`, `issues` y los primitivos genéricos (`walk`, `find`, `get`), manteniendo neutralidad estricta (cero menciones a la palabra restringida de producto).
