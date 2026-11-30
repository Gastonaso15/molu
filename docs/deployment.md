# Guía de Despliegue — Stack de 4 Procesos (Molu & Hub)

Este documento describe el despliegue operativo del stack completo compuesto por los cuatro procesos independientes del sistema (**`xolu`**, **`hub`**, **`publisher-orders`** y **`molu`**), su orden de arranque tolerado con backoff, los puertos y transportes expuestos (`stdio` y `streamable-http`) y el procedimiento de verificación post-arranque.

Para el detalle exhaustivo de variables de entorno consulte [configuration.md](./configuration.md); para diagnóstico de incidencias consulte [runbook.md](./runbook.md); y para detalle de rotación de logs de telemetría consulte [007-telemetry-deployment.md](./deployment/007-telemetry-deployment.md).

---

## 1. Arquitectura y Superficie de Red de los 4 Procesos

| Proceso | Binario / Comando | Rol | Puerto / Transporte por defecto | Endpoints / Superficie expuesta |
| :--- | :--- | :--- | :--- | :--- |
| **1. `xolu`** | `xolu` (sustrato externo) | Persistencia, esquemas JSON, FSM v2, OQL y calendarios | HTTP REST (ej. `:9090` o `:9191`) | `/ready`, `/api/v1/*`, `/api/v2/fsm/*`, `/api/v2/cal/*`, `/api/v1/schemas` |
| **2. `hub`** | `bin/hub` | Catálogo desacoplado y filtrado RPI (Eje 1) | HTTP `:8091` (`MOLU_HUB_HTTP_ADDR`) | `GET /healthz`, `GET /metrics`, `POST /api/v1/registry/{register,unregister,list}`, `POST /api/v1/discovery/tools` |
| **3. `publisher-orders`** | `bin/publisher-orders` | Publicador de dominio (`work_orders.*`) | HTTP `:8092` (`MOLU_PUBLISHER_HTTP_ADDR`) | `GET /healthz`, `POST /api/v1/orders/*` (protegidos con Bearer token) |
| **4. `molu`** | `bin/molu` | Frontal MCP (13 primitivos + bridge de dominio) | MCP `stdio` (default) o HTTP `:8090` (`MOLU_FRONT_HTTP_ADDR`); Telemetría `:9090` (`MOLU_FRONT_TELEMETRY_PORT`) | MCP: `stdio` o `POST /mcp` + `GET /mcp` (SSE); Telemetría: `GET /metrics`, `GET /healthz` |

> **Nota sobre otros publicadores y colisión de puertos**:
> - El repositorio incluye también el publicador hermano `bin/publisher-issues` (`issues.*`, puerto por defecto `:8093`), cuyo ciclo de registro y salud es idéntico al de `bin/publisher-orders`.
> - Si `xolu` local escucha en `:9090` (default del script Linux), ajuste `MOLU_FRONT_TELEMETRY_PORT=9095` en `molu` (tal como hace `make run-molu` y `make inspector`), o ejecute `xolu` en `:9191`.

---

## 2. Compilación de Binarios

Desde la raíz del repositorio:

```bash
make build
```

Genera en `bin/`:
- `bin/molu`
- `bin/hub`
- `bin/publisher-orders`
- `bin/publisher-issues`

---

## 3. Orden Recomendado y Orden Tolerado de Arranque

### Orden recomendado
```text
1. xolu  ──►  2. hub  ──►  3. publisher-orders (y otros publicadores)  ──►  4. molu
```

### Tolerancia a arranque fuera de orden y cortes transitorios
Cada componente implementa mecanismos de reintento o retención para tolerar arranques asíncronos:

1. **`molu` respecto a `xolu` (sonda y Schema Loader)**:
   - Al arrancar, `molu` inicia primero su servidor de telemetría (`/healthz`, `/metrics`) si `MOLU_FRONT_TELEMETRY_ENABLED=true`.
   - Luego ejecuta `probe.WaitReady(ctx)` contra `GET /ready` de `xolu` con retroceso exponencial desde `MOLU_FRONT_PING_FAIL_FLOOR` (`1s`) hasta `MOLU_FRONT_PING_FAIL_CEILING` (`30s`), hasta `MOLU_FRONT_STARTUP_MAX_ATTEMPTS` intentos (`60` por defecto; `0` = ilimitado). Si se agotan, `molu` registra el error y termina con código de salida `1`.
   - Superado el primer ping, `schemaLoader.Load(ctx)` descarga los esquemas (`/api/v1/schemas` y `/api/v1/schema/{entity}`) con reintentos propios (`MOLU_FRONT_SCHEMA_RETRY_FLOOR` `1s` → `MOLU_FRONT_SCHEMA_RETRY_CEILING` `30s`, `MOLU_FRONT_SCHEMA_MAX_ATTEMPTS=0`).
   - En operación, si `xolu` cae, la sonda marca la salud como no disponible y las llamadas MCP devuelven el código tipado `XOLU-MOLU-FRONT-SUBSTRATE_UNAVAILABLE` con metadatos de reintento (`lastSuccessfulContact`, `nextRetryAt`, `attemptNumber`, `maxAttempts`).

2. **`publisher-orders` respecto a `hub` y `xolu`**:
   - Levanta su servidor HTTP en `MOLU_PUBLISHER_HTTP_ADDR` (`:8092`) y lanza el registro en el Hub en segundo plano mediante `registrar.Register(ctx)`.
   - Si el Hub aún no responde o devuelve `5xx`, reintenta por herramienta con backoff exponencial (`DefaultBackoff`: `200ms` inicial, duplicando hasta `5s`, máximo `15` intentos por herramienta ≈ 1 minuto). Los errores `4xx` no recuperables (p. ej. token inválido) abortan el registro inmediatamente.
   - Si `xolu` aún no está disponible al recibir una llamada de dominio, el publicador responde `503` con código tipado `SUBSTRATE_UNAVAILABLE`.

3. **`molu` respecto a `hub` (sondeo periódico y retención *stale-while-error*)**:
   - Si `MOLU_FRONT_HUB_URL` está definida, `molu` instancia `RemoteHubClient` e inicia un ticker de sondeo cada `MOLU_FRONT_CATALOGUE_POLL_INTERVAL` (`60s`) contra `POST /api/v1/registry/list`.
   - Si el Hub está caído al arrancar `molu`, `molu` **no aborta**: sigue sirviendo sus 13 primitivos genéricos en `tools/list` (y `molu_help` si está habilitada) y reintenta en cada ciclo del ticker.
   - Si el Hub cae en caliente tras haber entregado al menos un catálogo válido, `molu` registra una advertencia en el log de red y **retiene el último catálogo válido** en caché (*stale-while-error*) para no degradar la superficie de herramientas del agente.

---

## 4. Transportes MCP Soportados en `molu`

| Transporte (`MOLU_FRONT_TRANSPORT`) | Uso típico | Comportamiento y autenticación |
| :--- | :--- | :--- |
| **`stdio`** *(default)* | Clientes locales (Claude Desktop, Claude Code, Gemini CLI, MCP Inspector, sidecars) | Lee mensajes JSON-RPC 2.0 delimitados por salto de línea en `stdin` y responde en `stdout`. Los logs de consola/sistema se envían estrictamente a `stderr` (o a `MOLU_FRONT_LOG_OUTPUT_PATH`) para no contaminar el canal JSON-RPC. |
| **`streamable-http`** | Despliegues en red, contenedores detrás de reverse proxy o balanceadores | Escucha en `MOLU_FRONT_HTTP_ADDR` (default `:8090`). Expone `POST /mcp` (respuesta `application/json`, o evento SSE `text/event-stream` si la cabecera incluye `Accept: text/event-stream`; notificaciones sin `id` devuelven `202 Accepted`) y `GET /mcp` (stream SSE persistente para recibir `notifications/tools/list_changed` con heartbeat). Autenticación mediante `MOLU_FRONT_HTTP_AUTH=none` o `bearer` (token leído desde `MOLU_FRONT_HTTP_BEARER_TOKEN_FILE`, comparado en tiempo constante). |

> **Nota sobre `mtls`**: Aunque `pkg/config` acepta `"mtls"` en la validación de `MOLU_FRONT_HTTP_AUTH`, `NewHTTPHandler` rechaza su arranque porque la terminación mTLS no está implementada en el servidor HTTP de `molu`; utilice `bearer` detrás de un proxy TLS.

---

## 5. Despliegue Paso a Paso de los 4 Procesos

### Paso 1: Levantar `xolu`
En desarrollo local con los scripts del repositorio (requiere acceso al código/binario de `xolu` y semillas):

```bash
# Linux (puerto 9090; en macOS el script usa 9191 por defecto)
./scripts/levantar-xolu.sh --port 9191
```

En producción o entorno propio, asegúrese de habilitar FSM v2 y calendarios:

```bash
XOLU_API_V2_ENABLED=true \
XOLU_CAL_ENABLED=true \
xolu --host 127.0.0.1 --port 9191 --base-dir /var/lib/xolu
```

### Paso 2: Preparar secretos compartidos
Cree archivos con permisos restringidos (`chmod 600`) para los tokens entre servicios:

```bash
mkdir -p /tmp/molu-secrets
printf 'dev-xolu-token\n' > /tmp/molu-secrets/xolu.token
printf 'orders-shared-secret\n' > /tmp/molu-secrets/orders.token
printf 'mcp-http-secret\n' > /tmp/molu-secrets/mcp-http.token
```

*(Si habilita autorización de publicadores por namespace en el Hub, cree también el mapa token → namespaces en `MOLU_HUB_PUBLISHER_TOKENS_FILE`, por ejemplo `{"pub-orders-tok":["work_orders"]}`.)*

### Paso 3: Levantar `hub` (`bin/hub`)

```bash
MOLU_HUB_HTTP_ADDR=":8091" \
MOLU_HUB_RPI_PROVIDER="admit-all" \
MOLU_FRONT_LOG_FORMAT="json" \
MOLU_FRONT_LOG_LEVEL="info" \
./bin/hub
```

Para filtrar herramientas por tenant/rol mediante reglas estáticas en producción, utilice `MOLU_HUB_RPI_PROVIDER="static-context-rules"` junto con `MOLU_HUB_RPI_RULES_FILE` (o `MOLU_HUB_RPI_RULES_JSON`).

### Paso 4: Levantar `publisher-orders` (`bin/publisher-orders`)

```bash
MOLU_PUBLISHER_HTTP_ADDR=":8092" \
MOLU_PUBLISHER_PUBLIC_URL="http://127.0.0.1:8092" \
MOLU_PUBLISHER_HUB_URL="http://127.0.0.1:8091" \
MOLU_PUBLISHER_XOLU_URL="http://127.0.0.1:9191" \
MOLU_PUBLISHER_API_TOKEN_FILE="/tmp/molu-secrets/orders.token" \
./bin/publisher-orders
```

*(Opcional) Si también requiere ayuda contextual de dominio en `molu_help`, apunte `MOLU_FRONT_HELP_DIR` en `molu` hacia `pkg/publisher/orders/help` (y `pkg/publisher/issues/help` separados por `:`).*

### Paso 5: Levantar `molu` (`bin/molu`)

#### Opción A — Transporte `streamable-http` (servicio en red)
```bash
MOLU_FRONT_XOLU_URL="http://127.0.0.1:9191" \
MOLU_FRONT_XOLU_AUTH_MODE="bearer" \
MOLU_FRONT_XOLU_TOKEN_FILE="/tmp/molu-secrets/xolu.token" \
MOLU_FRONT_HUB_URL="http://127.0.0.1:8091" \
MOLU_FRONT_HUB_AUTH_MODE="none" \
MOLU_FRONT_DEFAULT_TENANT="dev" \
MOLU_FRONT_TRANSPORT="streamable-http" \
MOLU_FRONT_HTTP_ADDR=":8090" \
MOLU_FRONT_HTTP_AUTH="bearer" \
MOLU_FRONT_HTTP_BEARER_TOKEN_FILE="/tmp/molu-secrets/mcp-http.token" \
MOLU_FRONT_TOKEN_ORDERS_API_TOKEN_FILE="/tmp/molu-secrets/orders.token" \
MOLU_FRONT_TELEMETRY_PORT="9090" \
MOLU_FRONT_HELP_ENABLED="true" \
MOLU_FRONT_HELP_DIR="./pkg/publisher/orders/help" \
./bin/molu
```

#### Opción B — Transporte `stdio` (cliente MCP local o `make inspector`)
Cambie `MOLU_FRONT_TRANSPORT="stdio"` (o omítalo, es el valor por defecto) y lance `bin/molu` directamente desde su cliente MCP o mediante `make inspector XOLU_URL=http://127.0.0.1:9191`.

---

## 6. Verificación Post-Arranque y Conectividad Entre los 4 Servicios

Ejecute las siguientes comprobaciones en orden tras iniciar los 4 procesos:

```bash
# 1. Verificar xolu (sustrato)
curl -sf http://127.0.0.1:9191/ready
# Esperado: {"status":"ready"}

# 2. Verificar Hub Standalone (salud, métricas y herramientas registradas por publisher-orders)
curl -sf http://127.0.0.1:8091/healthz
# Esperado: {"status":"ok"}
curl -sf http://127.0.0.1:8091/metrics | grep -E 'molu_(requests|latency)'
curl -sf -X POST http://127.0.0.1:8091/api/v1/registry/list -H "Content-Type: application/json" -d '{}'
# Esperado: JSON con {"tools":[...]} incluyendo las funciones work_orders.*

# 3. Verificar publicador Work Orders
curl -sf http://127.0.0.1:8092/healthz
# Esperado: 200 OK

# 4. Verificar telemetría de molu
curl -sf http://127.0.0.1:9090/healthz
# Esperado: 200 OK con estado "ready" y xolu "available"
curl -sf http://127.0.0.1:9090/metrics | grep -E 'molu_'
```

### Verificación punta a punta por MCP (`streamable-http`)

```bash
TOKEN=$(cat /tmp/molu-secrets/mcp-http.token)

# Listar superficie unificada (13 primitivos + molu_help + work_orders.*)
curl -sf -X POST http://127.0.0.1:8090/mcp \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{"tenant":"dev"}}'

# Invocar primitivo genérico (describe)
curl -sf -X POST http://127.0.0.1:8090/mcp \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"describe","arguments":{"scope":"entities"}}}'

# Invocar función de dominio vía Execution Bridge (work_orders.ListTemplates)
curl -sf -X POST http://127.0.0.1:8090/mcp \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"work_orders.ListTemplates","arguments":{}}}'
```

---

## 7. Operación en Caliente: Recarga de Esquemas y Apagado Ordenado

- **Recarga de esquemas (`SIGHUP`)**: Enviar `kill -HUP <pid_molu>` dispara `schemaLoader.Refresh(ctx)`, recarga los esquemas desde `xolu` y emite `notifications/tools/list_changed` a los clientes conectados (tanto en `stdio` como en el stream `GET /mcp` de `streamable-http`).
- **Apagado ordenado (`SIGINT` / `SIGTERM`)**:
  - `publisher-orders` (y `publisher-issues`) desregistran todas sus herramientas del Hub y cierran su servidor HTTP con un plazo de `5s`.
  - `hub` drena peticiones HTTP activas con un plazo de `5s`.
  - `molu` cierra streams SSE abiertos, detiene el transporte HTTP (plazo `5s`), detiene el sondeo del Hub y cierra el servidor de telemetría (plazo `5s`).
