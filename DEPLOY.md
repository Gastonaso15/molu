# Guía de Ejecución y Despliegue (`DEPLOY.md`)

Este documento concentra todo lo necesario para compilar, levantar y probar **molu**, el **Hub** y los publicadores de dominio en desarrollo local, con el MCP Inspector, con Antigravity o de forma **standalone** (copiando únicamente los binarios ya compilados a otra carpeta).

Para la descripción general del sistema y el catálogo completo de las 50 herramientas MCP, consulte [README.md](./README.md). Para el detalle normativo de arquitectura operativa de los 4 procesos, variables exhaustivas y diagnóstico de incidentes, consulte también:
- [Arquitectura de Despliegue (4 procesos)](./docs/deployment.md)
- [Configuración Exhaustiva de Variables](./docs/configuration.md)
- [Runbook Operativo](./docs/runbook.md)

---

## 1. Requisitos Previos y Compilación

- **Para compilar desde el código fuente**: Go 1.27+
- **Para ejecución standalone**: únicamente los binarios compilados y una instancia de **xolu** accesible en red.
- **Para MCP Inspector (opcional)**: Node.js y `npm` / `npx`.

### Compilación de binarios
```bash
# Compila los 4 binarios principales en bin/:
#   bin/molu, bin/hub, bin/publisher-orders y bin/publisher-issues
make build

# (Opcional) Compila el sidecar web OpenUI en bin/openui-demo
make build-openui-demo
```

---

## 2. Levantar `xolu` Local con Datos de Demo

El `makefile` selecciona automáticamente el script según el sistema operativo (se puede forzar con `XOLU_SCRIPT=scripts/<script>`):

```bash
make xolu-up     # Levanta xolu con FSM v2 y calendarios activos, y carga la semilla 01
make xolu-down   # Detiene la instancia local de xolu
```

- **Linux y otros**: [`scripts/levantar-xolu.sh`](./scripts/levantar-xolu.sh) (puerto por defecto `9090`)
- **macOS**: [`scripts/levantar-xolu-macos.sh`](./scripts/levantar-xolu-macos.sh) (puerto por defecto `9191`, para no chocar con telemetría en `:9090`)
- **Windows (Git Bash)**: [`scripts/levantar-xolu-windows.sh`](./scripts/levantar-xolu-windows.sh) (puerto por defecto `9090`)

> **Opciones de los scripts**: `--seed 01..06`, `--reset`, `--no-seed`, `--port <puerto>`, `status`, `stop`. Variables admitidas: `XOLU_SRC`, `XOLU_BIN` y `SEEDS_DIR` (ver cabecera de cada script).

---

## 3. Empaquetado y Despliegue Standalone (`scripts/standalone.sh`)

[`scripts/standalone.sh`](./scripts/standalone.sh) permite pasar los binarios ya compilados a **cualquier carpeta nueva** y levantar los servicios sin requerir Go ni el árbol del repositorio. Se conecta **obligatoriamente** a un `xolu` que ya esté corriendo de fondo (`XOLU_URL`, por defecto `http://127.0.0.1:9090`).

### Paso 1: Empaquetar a una carpeta externa
```bash
./scripts/standalone.sh pack ~/molu-standalone
cd ~/molu-standalone
```
Esto crea en `~/molu-standalone/`:
- `standalone.sh` (script autónomo)
- `bin/` (`hub`, `molu`, `publisher-orders`, `publisher-issues`, y `openui-demo` si fue compilado; **no incluye `xolu`**)
- `help/` (temas Markdown de dominio para `molu_help`)
- `.env.example` (renombrar a `.env` si se desea fijar `XOLU_URL`, puertos o `ENABLE_MOLU=false`)

### Paso 2A: Modo para Antigravity (`--no-molu`)
Levanta únicamente el backend (`hub` `:8091`, `publisher-orders` `:8092`, `publisher-issues` `:8093`) contra tu `xolu` de fondo y genera la configuración lista para que **Antigravity** arranque `bin/molu` por `stdio` por su cuenta:

```bash
./standalone.sh start --no-molu --xolu-url http://127.0.0.1:9090

# Imprime el bloque JSON exacto (también guardado en runtime/mcp_config.json)
# listo para pegar en ~/.gemini/config/mcp_config.json de Antigravity:
./standalone.sh mcp-config
```

### Paso 2B: Modo completo en red (con `molu` HTTP)
Levanta `hub`, los publicadores y `molu` en transporte `streamable-http` (`:8090/mcp`, telemetría en `:9095/healthz` para no colisionar con `xolu` en `:9090`), además de `openui-demo` (`:8095`) si el binario está presente:

```bash
./standalone.sh start --xolu-url http://127.0.0.1:9090
```

### Comandos operativos del stack standalone
```bash
./standalone.sh status              # Verifica xolu de fondo, procesos activos y conteo de herramientas
./standalone.sh logs -f             # Sigue todos los logs (o './standalone.sh logs hub -f')
./standalone.sh stdio               # Ejecuta bin/molu en primer plano por stdio conectado al stack activo
./standalone.sh restart             # Reinicia los servicios gestionados en orden
./standalone.sh stop                # Apaga en orden inverso con SIGTERM (desregistro limpio; no detiene xolu)
```

---

## 4. Variables Mínimas y Ejecución Directa por SO

Si ejecutas `./bin/molu` directamente sin `standalone.sh` ni `make run-molu`, `molu` exige como mínimo:

```bash
export MOLU_FRONT_XOLU_URL="http://127.0.0.1:9090"
export MOLU_FRONT_XOLU_AUTH_MODE="bearer"
export MOLU_FRONT_XOLU_TOKEN_FILE="/ruta/a/tu/token"
export MOLU_FRONT_LOG_LEVEL="info" # debug | info | warn | error
```

*(Para pruebas locales rápidas puedes crear un token temporal con `echo "token-secret" > .token.dev` o usar `make run-molu`, que lo genera automáticamente).*

- **Linux / macOS**:
  ```bash
  make build && make run-molu
  # En macOS con levantar-xolu-macos.sh (:9191):
  make run-molu XOLU_URL="http://127.0.0.1:9191"
  ```
- **Windows (PowerShell / CMD)**:
  ```powershell
  make build
  $env:MOLU_FRONT_XOLU_URL = "http://127.0.0.1:9090"
  $env:MOLU_FRONT_XOLU_AUTH_MODE = "bearer"
  $env:MOLU_FRONT_XOLU_TOKEN_FILE = "$PWD\.token.dev"
  .\bin\molu.exe
  ```

### Transportes y conexión al Hub
- **Transportes MCP (`MOLU_FRONT_TRANSPORT`)**:
  - `stdio` *(por defecto)*: comunicación JSON-RPC 2.0 sobre `stdin`/`stdout` (logs redirigidos a `stderr`).
  - `streamable-http`: servidor HTTP/SSE en `MOLU_FRONT_HTTP_ADDR` (default `:8090`, auth `none` | `bearer` con `MOLU_FRONT_HTTP_BEARER_TOKEN_FILE`).
- **Hub y Execution Bridge**: al definir `MOLU_FRONT_HUB_URL` (y `MOLU_FRONT_HUB_AUTH_MODE=none` o token), `molu` sondea periódicamente el Hub (`MOLU_FRONT_CATALOGUE_POLL_INTERVAL`) con retención *stale-while-error* y despacha las llamadas de dominio vía HTTP passthrough (`MOLU_FRONT_DOMAIN_CALL_TIMEOUT`), inyectando los secretos locales `MOLU_FRONT_TOKEN_<REF>[_FILE]`.

---

## 5. Ejecución y Pruebas con MCP Inspector

Para explorar esquemas y probar llamadas MCP de forma interactiva con el [MCP Inspector](https://github.com/modelcontextprotocol/inspector):

### Método 1: Usando el Makefile (Recomendado)
Compila los binarios, crea `.token.dev` si no existe e inicia el Inspector conectado a `bin/molu` y al Hub (`http://localhost:8091`):

```bash
make inspector

# Si tu xolu escucha en otro puerto (p. ej. 9191 en macOS):
make inspector XOLU_URL="http://127.0.0.1:9191"
```

### Método 2: Con `npx` directo apuntando al binario
```bash
make build
npx @modelcontextprotocol/inspector \
  -e MOLU_FRONT_XOLU_URL="http://127.0.0.1:9090" \
  -e MOLU_FRONT_XOLU_AUTH_MODE="bearer" \
  -e MOLU_FRONT_XOLU_TOKEN_FILE="$(pwd)/.token.dev" \
  ./bin/molu
```

### Método 3: Con `go run` (sin compilar previamente a `bin/`)
```bash
npx @modelcontextprotocol/inspector \
  -e MOLU_FRONT_XOLU_URL="http://127.0.0.1:9090" \
  -e MOLU_FRONT_XOLU_AUTH_MODE="bearer" \
  -e MOLU_FRONT_XOLU_TOKEN_FILE="$(pwd)/.token.dev" \
  go run ./cmd/molu
```

### Método 4: Desde la UI Web del Inspector
```bash
npx @modelcontextprotocol/inspector
```
Abre la URL indicada en el navegador (habitualmente `http://localhost:5173`) y completa:
- **Transport Type**: `stdio`
- **Command**: `./bin/molu` (o `/ruta/a/molu-standalone/standalone.sh` con argumento `stdio`)
- **Environment Variables** *(si invocas `./bin/molu` directo)*:
  - `MOLU_FRONT_XOLU_URL`: `http://127.0.0.1:9090`
  - `MOLU_FRONT_XOLU_AUTH_MODE`: `bearer`
  - `MOLU_FRONT_XOLU_TOKEN_FILE`: `/ruta/absoluta/a/.token.dev`
