# Configuración Exhaustiva de Variables de Entorno

Este documento lista el **100% de las variables de entorno efectivas** leídas por los binarios del repositorio (`molu`, `hub`, `publisher-orders` y `publisher-issues`), sincronizado 1:1 con [pkg/config/config.go](../pkg/config/config.go), [pkg/telemetry/config.go](../pkg/telemetry/config.go), [pkg/bridge/resolver.go](../pkg/bridge/resolver.go), [cmd/hub/main.go](../cmd/hub/main.go), [cmd/publisher-orders/main.go](../cmd/publisher-orders/main.go) y [cmd/publisher-issues/main.go](../cmd/publisher-issues/main.go).

---

## 1. Frontal MCP `molu` (`cmd/molu`)

### 1.1 Conexión a `xolu` (`pkg/config/config.go`)

| Variable | Tipo | Default | Valores válidos / Regla | Justificación operativa |
| :--- | :--- | :--- | :--- | :--- |
| `MOLU_FRONT_XOLU_URL` | string | *(obligatoria)* | URL HTTP base (ej. `http://127.0.0.1:9191`) | Direcciona el sustrato `xolu`. Sin default para evitar apuntar por error a una instancia equivocada en producción. |
| `MOLU_FRONT_XOLU_AUTH_MODE` | string | *(obligatoria)* | `bearer`, `apikey`, `jwt` | Define el esquema de autenticación saliente hacia `xolu`; cambiar solo si el despliegue de `xolu` usa API key o JWT en lugar de Bearer. |
| `MOLU_FRONT_XOLU_TOKEN_FILE` | string | *(obligatoria)* | Ruta a archivo legible | Ruta al secreto para autenticar contra `xolu`. Se lee desde archivo para no exponer secretos en listas de procesos o manifests. |

### 1.2 Conexión al Hub y Descubrimiento RPI (`pkg/config/config.go`)

| Variable | Tipo | Default | Valores válidos / Regla | Justificación operativa |
| :--- | :--- | :--- | :--- | :--- |
| `MOLU_FRONT_HUB_URL` | string | `""` | URL HTTP base (tiene precedencia sobre `MOLU_HUB_URL`) | Conecta `molu` a un Hub Standalone remoto. Déjela vacía solo en modo standalone sin funciones de dominio externas. |
| `MOLU_HUB_URL` | string | `""` | URL HTTP base (respaldo si falta `MOLU_FRONT_HUB_URL`) | Alias retrocompatible para la URL del Hub; prefiera `MOLU_FRONT_HUB_URL` cuando coexista con variables propias del proceso `cmd/hub`. |
| `MOLU_FRONT_HUB_AUTH_MODE` | string | `""` | `none`, `bearer`, `apikey`, `jwt` (precedencia sobre `MOLU_HUB_AUTH_MODE`; validada solo si `HubURL != ""`) | Configura autenticación hacia el Hub remoto. Use `none` en red privada/local o `bearer` detrás de proxy autenticado. |
| `MOLU_HUB_AUTH_MODE` | string | `""` | `none`, `bearer`, `apikey`, `jwt` (respaldo) | Alias retrocompatible de `MOLU_FRONT_HUB_AUTH_MODE`. |
| `MOLU_FRONT_HUB_TOKEN_FILE` | string | `""` | Ruta a archivo (obligatoria si `HubURL != ""` y auth ≠ `none`; precedencia sobre `MOLU_HUB_TOKEN_FILE`) | Secreto de autenticación hacia el Hub remoto; rotar actualizando el archivo sin cambiar el entorno. |
| `MOLU_HUB_TOKEN_FILE` | string | `""` | Ruta a archivo (respaldo) | Alias retrocompatible de `MOLU_FRONT_HUB_TOKEN_FILE`. |
| `MOLU_HUB_RPI_PROVIDER` | string | `""` | `admit-all`, `static-context-rules` (vacío = discovery local desactivado) | Cuando `molu` corre sin `MOLU_FRONT_HUB_URL` (registro local en memoria), activa el filtrado RPI; en modo remoto lo resuelve `cmd/hub`. |
| `MOLU_HUB_RPI_RULES_FILE` | string | `""` | Ruta a JSON de reglas (excluyente con `_JSON`; requerida si `static-context-rules`) | Carga reglas `"tenant:rol": ["tool", ...]` desde disco en modo local; usar en despliegues declarativos. |
| `MOLU_HUB_RPI_RULES_JSON` | string | `""` | JSON inline (excluyente con `_FILE`) | Alternativa práctica a `MOLU_HUB_RPI_RULES_FILE` para pruebas rápidas o CI sin montar volúmenes. |

### 1.3 Transporte MCP (`pkg/config/config.go` y `cmd/molu/transport.go`)

| Variable | Tipo | Default | Valores válidos / Regla | Justificación operativa |
| :--- | :--- | :--- | :--- | :--- |
| `MOLU_FRONT_TRANSPORT` | string | `stdio` | `stdio`, `streamable-http` | Use `stdio` para clientes locales/sidecar y `streamable-http` cuando `molu` deba atender clientes remotos por HTTP/SSE. |
| `MOLU_FRONT_HTTP_ADDR` | string | `:8090` | `host:port` o `:port` | Dirección de escucha cuando `MOLU_FRONT_TRANSPORT=streamable-http`; cambiar si `:8090` entra en conflicto con otro servicio. |
| `MOLU_FRONT_HTTP_AUTH` | string | `none` | `none`, `bearer`, `mtls` *(nota: `mtls` falla al iniciar `ServeHTTP` porque no está implementado)* | Exige `bearer` en cualquier exposición fuera de loopback para proteger `POST /mcp` y `GET /mcp`. |
| `MOLU_FRONT_HTTP_BEARER_TOKEN_FILE` | string | `""` | Ruta a archivo (obligatoria si `MOLU_FRONT_HTTP_AUTH=bearer`) | Archivo con el token Bearer esperado en la cabecera `Authorization`; si no puede leerse, `molu` falla al arrancar. |

### 1.4 Refresco de Catálogo y Schema Reader (`pkg/config/config.go`)

| Variable | Tipo | Default | Valores válidos / Regla | Justificación operativa |
| :--- | :--- | :--- | :--- | :--- |
| `MOLU_FRONT_SCHEMA_POLL_INTERVAL` | duration | `60s` | `> 0` | Intervalo de sondeo reservado para polling de esquemas en configuración; ajustar junto a `SCHEMA_REFRESH_INTERVAL` si se tunea cadencia. |
| `MOLU_FRONT_CATALOGUE_POLL_INTERVAL` | duration | `60s` | `> 0` | Frecuencia con la que `RemoteHubClient` consulta `/api/v1/registry/list`; reducir (ej. `10s`) si se registran o desregistran publicadores con alta frecuencia. |
| `MOLU_FRONT_SCHEMA_REFRESH_INTERVAL` | duration | `60s` | `> 0` | Intervalo del ticker en segundo plano de `SchemaLoader` para refrescar `/api/v1/schemas`; subir en producción estable para reducir lecturas a `xolu`. |
| `MOLU_FRONT_SCHEMA_RETRY_FLOOR` | duration | `1s` | `> 0` y `<= MOLU_FRONT_SCHEMA_RETRY_CEILING` | Espera inicial de backoff si falla la carga de esquemas al arranque; reducir en tests, mantener `>= 1s` en producción. |
| `MOLU_FRONT_SCHEMA_RETRY_CEILING` | duration | `30s` | `> 0` | Tope de espera entre reintentos de `SchemaLoader`; aumentar si `xolu` tarda varios minutos en restaurarse tras mantenimiento. |
| `MOLU_FRONT_SCHEMA_MAX_ATTEMPTS` | int | `0` | `>= 0` (`0 = ilimitado`) | Límite de reintentos al cargar esquemas en arranque; fijar un entero positivo si un orquestador debe reiniciar el pod tras fallos prolongados. |
| `MOLU_FRONT_SCHEMA_TIMEOUT` | duration | `10s` | `> 0` | Timeout HTTP por petición a `/api/v1/schemas` y `/api/v1/schema/{entity}`; subir si hay decenas de entidades y alta latencia de red. |

### 1.5 Sonda de Salud de `xolu` (`pkg/config/config.go`)

| Variable | Tipo | Default | Valores válidos / Regla | Justificación operativa |
| :--- | :--- | :--- | :--- | :--- |
| `MOLU_FRONT_PING_INTERVAL` | duration | `30s` | `> 0` | Frecuencia de pings de salud a `GET /ready` en operación; bajar (ej. `10s`) si se necesita detectar caídas de `xolu` más rápido. |
| `MOLU_FRONT_PING_TIMEOUT` | duration | `5s` | `> 0` | Timeout de cada ping y de las llamadas de primitivos en `HTTPXoluClient`; subir si `describe` o consultas OQL pesadas superan `5s`. |
| `MOLU_FRONT_PONG_FRESHNESS` | duration | `45s` | `> 0` | Ventana tras el último pong exitoso durante la cual `xolu` se considera sano; debe ser mayor que `PING_INTERVAL` para tolerar un fallo puntual. |
| `MOLU_FRONT_PING_FAIL_FLOOR` | duration | `1s` | `> 0` y `<= MOLU_FRONT_PING_FAIL_CEILING` | Backoff inicial cuando la sonda falla al arranque o en caliente; evita ráfagas de reconexión sobre `xolu`. |
| `MOLU_FRONT_PING_FAIL_CEILING` | duration | `30s` | `> 0` | Tope de espera entre reintentos de ping fallidos; ajustar según SLA de recuperación del sustrato. |
| `MOLU_FRONT_STARTUP_MAX_ATTEMPTS` | int | `60` | `>= 0` (`0 = ilimitado`) | Reintentos de `probe.WaitReady` al arranque antes de abortar; bajar en desarrollo (ej. `3`) para fallar rápido si `xolu` está apagado. |

### 1.6 Comportamiento, Secretos del Bridge y Ayuda (`pkg/config/config.go`, `pkg/bridge/resolver.go`)

| Variable | Tipo | Default | Valores válidos / Regla | Justificación operativa |
| :--- | :--- | :--- | :--- | :--- |
| `MOLU_FRONT_REDACT_PAYLOADS` | bool | `true` | `true`, `false` | Controla la redacción de payloads sensibles; mantener `true` en producción y desactivar solo para depuración controlada. |
| `MOLU_FRONT_CALL_TIMEOUT` | duration | `30s` | `> 0` | Timeout general para llamadas de herramientas MCP en `ServerConfig`; aumentar si primitivos o flujos complejos requieren mayor margen. |
| `MOLU_FRONT_DOMAIN_CALL_TIMEOUT` | duration | `30s` | `> 0` | Timeout HTTP de `HTTPDomainCaller` hacia publicadores de dominio y de `RemoteHubClient`; ajustar acorde al `WriteTimeout` de los publicadores. |
| `MOLU_FRONT_DEFAULT_TENANT` | string | `""` | Identificador de tenant | Tenant por defecto usado en `tools/list` cuando el cliente MCP omite `params.tenant`; imprescindible fijarlo para clientes estándar (Claude, Gemini, Inspector) que no envían `tenant`. |
| `MOLU_FRONT_HELP_ENABLED` | bool | `true` | `true`, `false` | Publica la herramienta `molu_help` en `tools/list`; poner en `false` si se desea ocultar la ayuda integrada al agente. |
| `MOLU_FRONT_HELP_DIR` | lista de rutas | `""` | Rutas separadas por `:` (Unix) o `;` (Windows) | Carga textos `<tema>.md` de dominio desde los publicadores (p. ej. `pkg/publisher/orders/help:pkg/publisher/issues/help`) sin recompilar `molu`. |
| `MOLU_FRONT_TOKEN_<REF>_FILE` | string | `""` | Ruta a archivo con el token | Resuelto por `EnvSecretResolver` para cada `token_ref` publicado en el Hub (reemplazando caracteres no alfanuméricos por `_` y en mayúsculas). Tiene prioridad sobre `MOLU_FRONT_TOKEN_<REF>`. Ej.: `orders:api-token` → `MOLU_FRONT_TOKEN_ORDERS_API_TOKEN_FILE`. |
| `MOLU_FRONT_TOKEN_<REF>` | string | `""` | Valor literal del token | Alternativa inline a `MOLU_FRONT_TOKEN_<REF>_FILE` para desarrollo local cuando no se montan archivos de secretos. |

### 1.7 Logging y Telemetría (`pkg/config/config.go` y `pkg/telemetry/config.go`)

| Variable | Tipo | Default | Valores válidos / Regla | Justificación operativa |
| :--- | :--- | :--- | :--- | :--- |
| `MOLU_FRONT_LOG_LEVEL` | string | `info` | `debug`, `info`, `warn`, `error` | Nivel mínimo de log; usar `debug` en diagnóstico temporal e `info` en operación normal. |
| `MOLU_FRONT_LOG_FORMAT` | string | `console` (`pkg/config`) / `json` (`pkg/telemetry`) | `console`, `json` | `pkg/config` inicia `obs.InitLogger` con default `console`, mientras `telemetry.LoadConfigFromEnv` (usado por `molu` y `hub`) usa default `json`; fíjela explícitamente en producción a `json` y en consola local a `console`. |
| `MOLU_FRONT_METRICS_ADDR` | string | `:9090` | Dirección HTTP | Leída y validada por `pkg/config`; en `cmd/molu/main.go` el servidor HTTP de telemetría se enlaza mediante `MOLU_FRONT_TELEMETRY_PORT`. |
| `MOLU_FRONT_LOG_OUTPUT_PATH` | string | `""` | Directorio escribible | Si está vacío, logs de sistema/aplicación/red van a `stderr` (consola); si se configura un directorio, escribe archivos rotados por dominio (`system.log`, `application.log`, `network.log`, `security.log`). |
| `MOLU_FRONT_LOG_FILENAME` | string | `""` | Nombre base de archivo | Sobrescribe el nombre base derivado del componente (`molu-front` o `hub-registry`) cuando varios procesos comparten directorio de logs. |
| `MOLU_FRONT_LOG_MAX_SIZE_MB` | int | `100` | `> 0` | Tamaño máximo en MB antes de rotar cada archivo de log; reducir en discos pequeños. |
| `MOLU_FRONT_LOG_MAX_AGE_DAYS` | int | `7` | `>= 0` | Días de retención para logs operativos (`0` = sin purga por antigüedad); ajustar a la política de retención del entorno. |
| `MOLU_FRONT_LOG_COMPRESS` | bool | `true` | `true`, `false` (`true`, `1`, `yes`, `on`) | Comprime con gzip los archivos rotados; desactivar solo si la CPU está saturada o el agente recolector exige texto plano. |
| `MOLU_FRONT_SECURITY_LOG_MAX_AGE_DAYS` | int | `90` | `>= 0` | Retención extendida para `security.log` (flush síncrono); incrementar según requisitos de auditoría. |
| `MOLU_FRONT_TELEMETRY_ENABLED` | bool | `true` | `true`, `false` | Activa el servidor HTTP de `/metrics` y `/healthz` en `molu`; desactivar en ejecuciones efímeras sin puerto dedicado. |
| `MOLU_FRONT_TELEMETRY_PORT` | int | `9090` | `1` – `65535` | Puerto HTTP de telemetría de `molu`; cambiar (ej. `9095`) si otro proceso local como `xolu` ocupa `:9090`. |
| `MOLU_FRONT_TELEMETRY_METRICS_PATH` | string | `/metrics` | Path que inicia con `/` | Ruta de scraping Prometheus; modificar solo si un proxy impone un prefijo distinto. |
| `MOLU_FRONT_TELEMETRY_HEALTH_PATH` | string | `/healthz` | Path que inicia con `/` | Ruta de liveness/readiness HTTP de `molu`; ajustar solo por convención de plataforma. |

---

## 2. Hub Standalone (`cmd/hub/main.go`)

| Variable | Tipo | Default | Valores válidos / Regla | Justificación operativa |
| :--- | :--- | :--- | :--- | :--- |
| `MOLU_HUB_HTTP_ADDR` | string | `:8091` | `host:port` o `:port` | Dirección de escucha del Hub Standalone (`/healthz`, `/metrics`, `/api/v1/registry/*`, `/api/v1/discovery/tools`). |
| `MOLU_HUB_RPI_PROVIDER` | string | `admit-all` | `admit-all`, `static-context-rules` | Proveedor RPI del Hub; usar `admit-all` en desarrollo y `static-context-rules` en producción para filtrar por tenant/rol. |
| `MOLU_HUB_RPI_RULES_FILE` | string | `""` | Ruta a JSON de reglas (excluyente con `_JSON`; requerida si `static-context-rules`) | Reglas `"tenant:rol": ["namespace.Herramienta", ...]` persistidas en archivo. |
| `MOLU_HUB_RPI_RULES_JSON` | string | `""` | JSON inline (excluyente con `_FILE`) | Reglas RPI embebidas por entorno cuando no conviene montar un archivo. |
| `MOLU_HUB_PUBLISHER_TOKENS_FILE` | string | `""` | Ruta a JSON `{"token":["namespace"]}` | Activa autorización de publicadores por namespace (§2.6) con `"*"` como comodín; tiene precedencia sobre `_JSON`. Si ambos faltan, el Hub opera en modo abierto. |
| `MOLU_HUB_PUBLISHER_TOKENS_JSON` | string | `""` | JSON inline `{"token":["namespace"]}` | Alternativa inline a `MOLU_HUB_PUBLISHER_TOKENS_FILE` para habilitar auth por namespace en entornos sin archivos montados. |

> `cmd/hub` también inicializa `telemetry.LoadConfigFromEnv()` (con componente `hub-registry`), por lo que respeta `MOLU_FRONT_LOG_*` para formato, nivel, rotación y directorio de logs.

---

## 3. Publicadores de Dominio

### 3.1 Publicador de Work Orders (`cmd/publisher-orders/main.go`)

| Variable | Tipo | Default | Valores válidos / Regla | Justificación operativa |
| :--- | :--- | :--- | :--- | :--- |
| `MOLU_PUBLISHER_HTTP_ADDR` | string | `:8092` | `host:port` o `:port` | Dirección de escucha del servidor HTTP del publicador (`/healthz` y `/api/v1/orders/*`). |
| `MOLU_PUBLISHER_HUB_URL` | string | *(obligatoria)* | URL HTTP base del Hub | Destino al que se registran al arrancar (con backoff) y desregistran al apagar las herramientas `work_orders.*`. |
| `MOLU_PUBLISHER_XOLU_URL` | string | *(obligatoria)* | URL HTTP base de `xolu` | Instancia de sustrato contra la que el publicador lee y muta órdenes, plantillas, stock y máquinas FSM. |
| `MOLU_PUBLISHER_API_TOKEN_FILE` | string | `""` | Ruta a archivo (obligatoria si falta `MOLU_PUBLISHER_API_TOKEN`; tiene prioridad) | Secreto Bearer que protege las rutas de negocio; debe coincidir con `MOLU_FRONT_TOKEN_ORDERS_API_TOKEN[_FILE]` en `molu`. |
| `MOLU_PUBLISHER_API_TOKEN` | string | *(obligatoria si falta `_FILE`)* | Token Bearer | Alternativa por variable de entorno a `MOLU_PUBLISHER_API_TOKEN_FILE`. |
| `MOLU_PUBLISHER_XOLU_TOKEN_FILE` | string | `""` | Ruta a archivo (opcional; tiene prioridad sobre `MOLU_PUBLISHER_XOLU_TOKEN`) | Token Bearer para autenticar peticiones del publicador hacia `xolu` cuando `xolu` tenga auth activada. |
| `MOLU_PUBLISHER_XOLU_TOKEN` | string | `""` | Token Bearer (opcional) | Alternativa inline a `MOLU_PUBLISHER_XOLU_TOKEN_FILE`. |
| `MOLU_PUBLISHER_PUBLIC_URL` | string | *(auto desde listener)* | URL HTTP alcanzable por `molu` | URL anunciada al Hub en `metadata.endpoint`; obligatorio configurarla detrás de Docker/NAT/reverse proxy cuando la dirección local de escucha no es enrutable por el Execution Bridge. |

### 3.2 Publicador de Issue Tracker (`cmd/publisher-issues/main.go`)

Cada variable específica `MOLU_PUBLISHER_ISSUES_*` hace fallback automático a su equivalente `MOLU_PUBLISHER_*` si no está definida:

| Variable | Respaldo | Default | Obligatoria | Justificación operativa |
| :--- | :--- | :--- | :--- | :--- |
| `MOLU_PUBLISHER_ISSUES_HTTP_ADDR` | `MOLU_PUBLISHER_HTTP_ADDR` | `:8093` | No | Puerto de escucha propio para evitar colisión con `publisher-orders` (`:8092`). |
| `MOLU_PUBLISHER_ISSUES_HUB_URL` | `MOLU_PUBLISHER_HUB_URL` | — | Sí | URL del Hub donde se publican las herramientas `issues.*`. |
| `MOLU_PUBLISHER_ISSUES_XOLU_URL` | `MOLU_PUBLISHER_XOLU_URL` | — | Sí | URL del sustrato `xolu` para incidencias, activos y máquina FSM. |
| `MOLU_PUBLISHER_ISSUES_API_TOKEN[_FILE]` | `MOLU_PUBLISHER_API_TOKEN[_FILE]` | — | Sí | Token Bearer validado en `/api/v1/issues/*`; debe coincidir con `MOLU_FRONT_TOKEN_ISSUES_API_TOKEN[_FILE]` en `molu`. |
| `MOLU_PUBLISHER_ISSUES_XOLU_TOKEN[_FILE]` | `MOLU_PUBLISHER_XOLU_TOKEN[_FILE]` | `""` | No | Token Bearer saliente hacia `xolu` si el sustrato exige autenticación. |
| `MOLU_PUBLISHER_ISSUES_PUBLIC_URL` | `MOLU_PUBLISHER_PUBLIC_URL` | *(auto)* | No | URL pública anunciada al Hub cuando el publicador corre tras un proxy o en otra red. |

---

## 4. Validación al Arranque

- **`molu` (`config.LoadFromEnv`)**: Acumula todos los errores de validación y, si hay alguno, los imprime por `stderr` saliendo con código `1`:
  - `MOLU_FRONT_XOLU_URL`, `MOLU_FRONT_XOLU_TOKEN_FILE` obligatorias; `MOLU_FRONT_XOLU_AUTH_MODE` en `{bearer, apikey, jwt}`.
  - Si `MOLU_FRONT_HUB_URL` (o `MOLU_HUB_URL`) está definida: `MOLU_HUB_AUTH_MODE` puede ser `none`, o bien `{bearer, apikey, jwt}` exigiendo `MOLU_HUB_TOKEN_FILE`.
  - Si `MOLU_HUB_RPI_PROVIDER=static-context-rules`, exige exactamente una de `MOLU_HUB_RPI_RULES_FILE` o `MOLU_HUB_RPI_RULES_JSON` (son excluyentes).
  - `MOLU_FRONT_TRANSPORT` en `{stdio, streamable-http}`; `MOLU_FRONT_HTTP_AUTH` en `{none, bearer, mtls}` (exigiendo `MOLU_FRONT_HTTP_BEARER_TOKEN_FILE` cuando es `bearer`).
  - Todas las duraciones deben ser `> 0`, `RETRY_FLOOR <= RETRY_CEILING`, `PING_FAIL_FLOOR <= PING_FAIL_CEILING`, y `MAX_ATTEMPTS >= 0`.
- **`hub`**: Valida la construcción de `PublisherAuthorizer` y `NewRPIProvider`; falla con código `1` si el JSON es inválido, faltan archivos o reglas requeridas.
- **`publisher-orders` / `publisher-issues`**: Exigen URL de Hub, URL de `xolu` y token API (directo o `_FILE`), terminando con código `1` si faltan.

---

## 5. Referencia Rápida

```bash
# Inspeccionar variables activas en el entorno actual
env | grep -E '^MOLU_(FRONT|HUB|PUBLISHER)_' | sort
```
