# Runbook Operativo — Molu & Hub

## Propósito

Guía operativa para diagnosticar y resolver incidencias en **`molu`** (frontal MCP), el **Hub Standalone** y su conectividad con **`xolu`** y publicadores de dominio, cubriendo los 4 dominios de logging, correlación, métricas Prometheus, health checks, los 6 códigos de taxonomía tipada (§2.4), `XOLU-MOLU-FRONT-TIMEOUT` y retención de catálogo del Hub.

---

## Arquitectura de Observabilidad

```text
┌────────────────────────────────────────────────────────────────────────┐
│                      MOLU FRONTAL MCP & HUB                            │
├────────────────────────────────────────────────────────────────────────┤
│                                                                        │
│  ┌──────────────┐    ┌──────────────┐    ┌──────────────┐              │
│  │   Logger     │    │   Metrics    │    │   Health     │              │
│  │  (4 dominios)│    │  (Prometheus)│    │  (/healthz)  │              │
│  └──────┬───────┘    └──────┬───────┘    └──────┬───────┘              │
│         │                   │                   │                      │
│         ▼                   ▼                   ▼                      │
│  ┌──────────────────────────────────────────────────────────────┐      │
│  │              Correlación (request_id, trace_id)              │      │
│  └──────────────────────────────────────────────────────────────┘      │
│                                                                        │
└────────────────────────────────────────────────────────────────────────┘
```

---

## 1. Diagnóstico por Dominio de Log

### 1.1 Sistema (`system.log`)

| Evento | Nivel | Acción |
| :--- | :--- | :--- |
| Arranque (`molu` / `hub`) | INFO | Verificar versión, transporte (`stdio` / `streamable-http`), `entity_schemas` cargados y flags efectivos |
| Apagado ordenado | INFO | Ver uptime y cierre de servidores HTTP/telemetría |
| Config inválida | ERROR | Revisar variables de entorno en [configuration.md](./configuration.md) (proceso sale con código `1`) |
| `SIGHUP` reload | INFO / ERROR | Verificar esquemas recargados y emisión de `notifications/tools/list_changed` |

**Query Loki/Elastic**: `{domain="system"}`

### 1.2 Aplicación (`application.log`)

| Evento | Nivel | Acción |
| :--- | :--- | :--- |
| Tool call start / end | INFO | Verificar `code` (`OK`, `NOT_FOUND`, etc.) y `latency_ms` |
| Validation error | WARN / ERROR | Revisar `code=XOLU-MOLU-FRONT-CONTRACT_VIOLATION` y `details.fields` |
| RPI Admit / Score | DEBUG / INFO | Verificar admisión (`AdmitWithLogging`) y puntuación (`ScoreWithLogging`) si `MOLU_FRONT_LOG_LEVEL=debug` |

**Query**: `{domain="application"} | json | latency_ms > 500` → detectar latencia alta

### 1.3 Seguridad (`security.log`)

| Evento | Nivel | Acción |
| :--- | :--- | :--- |
| Admit vacío (`DENY`) | WARN | Revisar `reason=not_offered`, `tenant`, `roles` y `tool` |
| Auth decision `ALLOW` | INFO | Auditoría normal de acceso (MCP HTTP Bearer o registro en Hub) |
| Auth decision `DENY` | WARN | Investigar `401` (token ausente/inválido) o `403` (`NOT_OFFERED` por namespace no autorizado en Hub) |
| Config sensible | WARN | Cambio o error en lectura de archivos de secretos (`*_FILE`) |

**Query**: `{domain="security"} | json | decision="DENY"` → alertar en tiempo real

**Importante**: `security.log` usa **flush síncrono** (`fsync`) para integridad de auditoría.

### 1.4 Red/Acceso (`network.log`)

| Evento | Nivel | Acción |
| :--- | :--- | :--- |
| MCP request | INFO | Correlacionar con `request_id` y `trace_id` |
| `xolu` ping | INFO / ERROR | Ver `latency_ms` (esperado `< 50ms`) |
| `xolu` / publicador call | INFO / ERROR | Ver `code` de taxonomía y `latency_ms` |
| `hub catalogue poll failed` | WARN | Hub inalcanzable durante sondeo periódico; `molu` retiene catálogo previo (ver §5) |
| `xolu` unreachable | ERROR | `code=XOLU-MOLU-FRONT-SUBSTRATE_UNAVAILABLE` → aplicar §4.6 |

**Query**: `{domain="network", level="error"}` → alertar inmediatamente

---

## 2. Correlación de Requests (`request_id`, `trace_id`)

### Formato de IDs

| ID | Formato | Generación | Propagación |
| :--- | :--- | :--- | :--- |
| `request_id` | ULID (26 chars, Crockford Base32) | ULID por request | Header `X-Request-ID` |
| `trace_id` | 32 hex chars (W3C) | Generado o extraído de `traceparent` | Headers `X-Trace-ID`, `traceparent` |
| `span_id` | 16 hex chars | Generado o extraído de `traceparent` | Header `traceparent` |

### Flujo de Correlación

```text
Cliente MCP ─► [Middleware] ─► request_id (ULID) + trace_id (W3C)
                                     │
                                     ▼
                         Logger.WithContext(ctx)
                                     │
                                     ▼
             Hub / Execution Bridge / xolu (X-Request-ID, traceparent)
                                     │
                                     ▼
                         Logs 4 dominios + métricas
```

### Búsqueda por Correlación

```bash
# Por request_id
grep "01M50Z7PBGKTWJG65S2PAGVYPN" /var/log/molu/*.log

# Por trace_id
grep "0af7651916cd43dd8448eb211c80319c" /var/log/molu/*.log
```

---

## 3. Referencia Rápida de Códigos de Taxonomía (§2.4)

Ninguno de los 6 códigos se colapsa a error genérico. En `tools/call`, `molu` los devuelve en resultado `isError: true` con el JSON tipado en `content[0].text`; en `tools/list` o fallos de protocolo viajan en `error.data` JSON-RPC (`-32602` para `CONTRACT_VIOLATION`, `-32000` para el resto).

| Código | Significado | Dominio típico | Detalles clave | Sección |
| :--- | :--- | :--- | :--- | :--- |
| `XOLU-MOLU-FRONT-NOT_OFFERED` | Función fuera de alcance para el contexto o no registrada | `security` | `tenant`, `tool` | [§4.1](#41-xolu-molu-front-not_offered) |
| `XOLU-MOLU-FRONT-NOT_FOUND` | Objeto, máquina FSM o calendario inexistente | `network` / `application` | `tenant`, `objectId` | [§4.2](#42-xolu-molu-front-not_found) |
| `XOLU-MOLU-FRONT-EMPTY` | Consulta válida sin resultados o catálogo vacío | `application` | `tenant`, `operation`, `query.*` | [§4.3](#43-xolu-molu-front-empty) |
| `XOLU-INVALID_TRANSITION` / `XOLU-MOLU-FRONT-INVALID_TRANSITION` | Transición FSM o regla de flujo rechazada | `network` | `message` verbatim, `details.xolu_code` o `details.rule` | [§4.4](#44-invalid_transition-xolu-invalid_transition) |
| `XOLU-MOLU-FRONT-CONTRACT_VIOLATION` | Incumplimiento de schema JSON o parámetros inválidos | `application` | `tenant`, `tool`, `fields[]`, `xolu_code`/`xolu_details` (si `XOLU-VL001`) | [§4.5](#45-xolu-molu-front-contract_violation) |
| `XOLU-MOLU-FRONT-SUBSTRATE_UNAVAILABLE` | `xolu`, Hub (sin caché) o publicador inaccesible | `network` | `lastSuccessfulContact`, `nextRetryAt`, `attemptNumber`, `maxAttempts` | [§4.6](#46-xolu-molu-front-substrate_unavailable) |
| `XOLU-MOLU-FRONT-TIMEOUT` | Timeout excedido en sonda de `xolu` / arranque | `network` | `attemptNumber`, `maxAttempts`, `seconds_ago` | [§4.7](#47-xolu-molu-front-timeout) |
| `XOLU-*` *(verbatim)* | Otros códigos propios devueltos por `xolu` (4xx) | `network` | Código y mensaje preservados sin modificación | — |

---

## 4. Procedimientos por Código de Taxonomía

### 4.1 `XOLU-MOLU-FRONT-NOT_OFFERED`

- **Causa habitual**:
  1. El proveedor RPI (`static-context-rules`) excluyó la herramienta para el par `tenant:rol` solicitante (Eje 1).
  2. La herramienta de dominio (`namespace.Nombre`) no está registrada en el Hub (publicador caído o desregistrado) o el primitivo no existe en la lista activa.
  3. En `cmd/hub`, un publicador intentó registrar un namespace sin autorización (`403 NOT_OFFERED` en `/api/v1/registry/register`).
- **Diagnóstico**:
  1. Revisar `security.log` buscando `decision="DENY"` y `request_id` para confirmar `tenant`, `roles` y `tool`.
  2. Verificar catálogo real en Hub: `curl -sf -X POST http://127.0.0.1:8091/api/v1/registry/list -d '{}'`.
  3. Si el publicador recibe `403`, revisar el mapa `MOLU_HUB_PUBLISHER_TOKENS_FILE`/`_JSON` en `cmd/hub`.
- **Resolución**: Ajustar reglas RPI (`MOLU_HUB_RPI_RULES_*`), levantar/reiniciar el publicador faltante, o autorizar el namespace en el token del publicador.

### 4.2 `XOLU-MOLU-FRONT-NOT_FOUND`

- **Causa habitual**:
  - `get`, `machine_state`, `machine_history`, `walk`, `cal_*` o una función de dominio (`GetOrder`, `GetIssue`, etc.) direcciona un `id`, `machine_id` o `calendar_id` inexistente (HTTP `404` de `xolu` o del publicador).
  - *Nota*: En `describe` con `name`, indica que ningún grupo (`entities`, `machines`, `generators`, `events`) tuvo coincidencias.
- **Diagnóstico**: Confirmar que el `id` existe en `xolu` (`GET /api/v1/{entity}/{id}` o `list` con filtro) y que no corresponde a una entidad cuyo nombre se escribió mal.
- **Resolución**: Corregir el identificador en el invocador o crear previamente el recurso/calendario/máquina. No reintentar automáticamente el mismo `id`.

### 4.3 `XOLU-MOLU-FRONT-EMPTY`

- **Causa habitual**:
  - `list`, `query`, `machine_history`, `cal_openings` o un listado de dominio devolvió cero elementos (nunca se rellena con *padding*).
  - En el Hub (`POST /api/v1/discovery/tools`), el catálogo está vacío o ningún candidato pasó `Admit`.
- **Comportamiento esperado en `molu`**: En `tools/list`, si el Hub responde `EMPTY`, `molu` igualmente devuelve los **13 primitivos genéricos** (más `molu_help` si está activa) cuando el `tenant` es válido.
- **Diagnóstico y resolución**: Verificar filtros aplicados (`filter`, rango `from`/`to` en `cal_openings`), confirmar si los publicadores están registrados en el Hub, o revisar las reglas RPI si la consulta debería haber devuelto herramientas.

### 4.4 `INVALID_TRANSITION` (`XOLU-INVALID_TRANSITION`)

- **Causa habitual (Eje 2)**:
  - `walk` rechazado por una guarda o estado inválido en la FSM de `xolu` (`XOLU-FSM003` / `XOLU-FSM004`), o regla de flujo rechazada por un publicador (`stale_state`, `final_state`, `awaiting_claim`, `header_not_confirmed`, `blocks_incomplete`, `grouped_child`, etc.).
- **Diagnóstico**:
  1. Inspeccionar `message` (preservado verbatim desde `xolu`) y `details.xolu_code` / `details.rule`.
  2. Consultar el estado actual con `machine_state` / `machine_history` o `GetOrder` / `GetIssue`.
- **Resolución**: Corregir la precondición de negocio (completar bloques, confirmar cabecera, firmar, o releer `_version` ante `stale_state`). **Nunca** hacer bypass de la FSM editando estados manualmente en producción.

### 4.5 `XOLU-MOLU-FRONT-CONTRACT_VIOLATION`

- **Causa habitual**:
  1. Argumentos del cliente MCP no cumplen el JSON Schema del primitivo o de la función de dominio (validación local en `molu` / Execution Bridge).
  2. `tools/list` con `tenant` vacío sin `MOLU_FRONT_DEFAULT_TENANT` configurado (`details.fields: ["tenant"]`).
  3. `xolu` rechazó `create` o `update` contra un esquema registrado (`XOLU-VL001`, HTTP `400`), mapeado por `molu` preservando `details.fields`, `details.xolu_code` y `details.xolu_details`.
  4. En el Hub, intento de registrar una herramienta que colisiona con un primitivo reservado (`details.fields: ["name"]`) o falta el secreto `token_ref` en `molu` (`MOLU_FRONT_TOKEN_<REF>[_FILE]`).
- **Diagnóstico**: Revisar `details.fields` y `details.xolu_details` en el error y en `application.log`.
- **Resolución**: Corregir el payload del invocador, configurar `MOLU_FRONT_DEFAULT_TENANT` si el cliente MCP no envía `tenant`, o definir la variable de secreto faltante en `molu`.

### 4.6 `XOLU-MOLU-FRONT-SUBSTRATE_UNAVAILABLE`

#### Síntomas
- Log `network` nivel ERROR: `code=XOLU-MOLU-FRONT-SUBSTRATE_UNAVAILABLE`.
- `/healthz` devuelve `503` con estado `degraded`.
- Métrica `molu_errors_total{component="molu-front",code="SUBSTRATE_UNAVAILABLE"}` incrementa.

#### Detalles en Log
```json
{
  "code": "XOLU-MOLU-FRONT-SUBSTRATE_UNAVAILABLE",
  "details": {
    "lastSuccessfulContact": "2026-11-30T14:30:00Z",
    "nextRetryAt": "2026-11-30T14:30:30Z",
    "attemptNumber": 3,
    "maxAttempts": 60
  }
}
```

#### Corte transitorio vs. intervención manual

| Escenario | Señal observable | Qué hace `molu` | Acción del operador |
| :--- | :--- | :--- | :--- |
| **Corte transitorio en caliente** | `xolu` deja de responder temporalmente (`attemptNumber` crece, `lastSuccessfulContact` reciente); las llamadas a herramientas devuelven `SUBSTRATE_UNAVAILABLE` | La sonda reintenta con backoff (`MOLU_FRONT_PING_FAIL_FLOOR` `1s` → `MOLU_FRONT_PING_FAIL_CEILING` `30s`) y auto-recupera `/healthz` al recibir un ping exitoso (cache TTL `30s`, `MOLU_FRONT_PONG_FRESHNESS` `45s`) | Monitorear recuperación; si dura más de ~2 min verificar conectividad y recursos de `xolu` |
| **Falla que requiere intervención manual** | `xolu` caído al arrancar `molu` superando `MOLU_FRONT_STARTUP_MAX_ATTEMPTS` (`60` por defecto), o proceso `xolu` bloqueado/OOM, o publicador de dominio caído (`5xx`/refused en Execution Bridge) | En arranque, `molu` registra `xolu is not available, exiting` y termina con código `1`. En publicador caído, el Bridge retorna `SUBSTRATE_UNAVAILABLE` sin tumbar los primitivos | 1. Levantar/reiniciar `xolu` (o el publicador afectado)<br>2. Verificar `GET /ready` en `xolu` y `GET /healthz` en publicador<br>3. Reiniciar `molu` si salió durante el arranque |

#### Pasos de Verificación y Resolución

| Paso | Acción | Verificación |
| :--- | :--- | :--- |
| 1 | Verificar conectividad a `MOLU_FRONT_XOLU_URL` | `curl -sf http://127.0.0.1:9191/ready` → `{"status":"ready"}` |
| 2 | Revisar logs y recursos de `xolu` | `docker logs xolu` / `journalctl -u xolu` |
| 3 | Si la falla afecta solo funciones de dominio, verificar publicador | `curl -sf http://127.0.0.1:8092/healthz` |
| 4 | Verificar auto-recuperación de `molu` | `curl -sf http://127.0.0.1:9090/healthz` → `200 OK` |

### 4.7 `XOLU-MOLU-FRONT-TIMEOUT`

#### Síntomas
- Log `network` nivel ERROR: `code=XOLU-MOLU-FRONT-TIMEOUT`.
- `/healthz` → `503` (`degraded`) si los pings exceden `MOLU_FRONT_PING_TIMEOUT` (`5s`).
- Calls de primitivos o dominio exceden `MOLU_FRONT_CALL_TIMEOUT` / `MOLU_FRONT_DOMAIN_CALL_TIMEOUT` (`30s`).

#### Detalles en Log
```json
{
  "code": "XOLU-MOLU-FRONT-TIMEOUT",
  "details": {
    "attemptNumber": 5,
    "maxAttempts": 60,
    "seconds_ago": 45
  }
}
```

#### Pasos de Resolución
1. Medir latencia directa hacia `xolu` (`/ready` y ruta lenta reportada) y hacia publicadores.
2. Revisar uso de CPU/disco/bloqueos SQLite en `xolu` o consultas OQL sin filtro acotado.
3. Ajustar timeouts en [configuration.md](./configuration.md) (`MOLU_FRONT_PING_TIMEOUT`, `MOLU_FRONT_CALL_TIMEOUT`, `MOLU_FRONT_DOMAIN_CALL_TIMEOUT`) solo si la latencia legítima del sustrato lo justifica.

---

## 5. Diagnóstico: El Catálogo del Hub Deja de Actualizarse

`molu` mantiene una caché local en `RemoteHubClient` ([pkg/hub/client.go](../pkg/hub/client.go)) sondeando `POST /api/v1/registry/list` cada `MOLU_FRONT_CATALOGUE_POLL_INTERVAL` (default `60s`). Ante un fallo de sondeo, `molu` **no vacía el catálogo**: emite una advertencia en `network.log` y retiene la última instantánea válida (*stale-while-error*).

### Síntomas
- Herramientas nuevas o recién desregistradas no se reflejan en `molu` pasado un ciclo de `MOLU_FRONT_CATALOGUE_POLL_INTERVAL`.
- En `network.log` de `molu` aparece nivel `WARN`: `hub catalogue poll failed; keeping last valid catalogue` (o `hub catalogue refresh failed`).
- En `tools/list` (si nunca hubo una respuesta válida previa): error `SUBSTRATE_UNAVAILABLE`.

### Qué Revisar en Orden
1. **Salud del Hub Standalone**:
   ```bash
   curl -sf http://127.0.0.1:8091/healthz
   curl -sf -X POST http://127.0.0.1:8091/api/v1/registry/list -H "Content-Type: application/json" -d '{}'
   ```
   Si el Hub no responde o devuelve `5xx`, revisar el proceso `bin/hub` y su red.
2. **Logs de red de `molu` y configuración de Hub**:
   - Confirmar que `MOLU_FRONT_HUB_URL` apunta al Hub correcto y que `MOLU_FRONT_CATALOGUE_POLL_INTERVAL` no sea excesivamente largo.
   - Confirmar en `molu` si `MOLU_FRONT_DOMAIN_CALL_TIMEOUT` es suficiente para responder `/api/v1/registry/list`.
3. **Estado de los publicadores**:
   - Si el Hub responde `200` pero falta una herramienta esperada, revisar `healthz` del publicador (`:8092` / `:8093`) y sus logs de arranque.
   - Si el publicador falló con `401` o `403 NOT_OFFERED`, revisar `MOLU_HUB_PUBLISHER_TOKENS_FILE`/`_JSON` en el Hub.
4. **Caché de descubrimiento (`lastList`)**:
   - Durante un corte del Hub, `ListTools` devuelve la última lista admitida por contexto `(tenant, roles, query)` y `Lookup` resuelve desde `catalog` retenido; en cuanto el Hub vuelva a responder `200`, el siguiente tick de `StartPolling` actualiza la caché automáticamente sin reiniciar `molu`.

---

## 6. Métricas Prometheus Clave

| Métrica | Tipo | Labels | Uso |
| :--- | :--- | :--- | :--- |
| `molu_requests_total` | Counter | `component`, `method`, `tool`, `code` | Throughput y tasa de error por herramienta (`molu-front` y `hub-registry`) |
| `molu_latency_seconds` | Histogram | `component`, `method` | Latencia p50/p95/p99 por operación |
| `molu_errors_total` | Counter | `component`, `code` | Conteo agregado de errores por código de taxonomía |

### Alertas Recomendadas (PrometheusRules)

```yaml
# Tasa de error > 5% en 5min
- alert: MoluHighErrorRate
  expr: |
    sum(rate(molu_errors_total[5m])) by (component)
    /
    sum(rate(molu_requests_total[5m])) by (component)
    > 0.05
  for: 5m
  labels:
    severity: warning
  annotations:
    summary: "Molu error rate > 5% on {{ $labels.component }}"

# Latencia p99 > 1s
- alert: MoluHighLatency
  expr: |
    histogram_quantile(0.99,
      sum(rate(molu_latency_seconds_bucket[5m])) by (component, method, le)
    ) > 1
  for: 5m
  labels:
    severity: warning

# xolu unavailable
- alert: MoluXoluUnavailable
  expr: |
    increase(molu_errors_total{code=~".*SUBSTRATE_UNAVAILABLE"}[5m]) > 0
  for: 1m
  labels:
    severity: critical
```

---

## 7. Health Check (`/healthz`)

### Estados

| Estado | HTTP | Significado |
| :--- | :--- | :--- |
| `ok` | `200` | `xolu` ping exitoso `< 30s` |
| `degraded` | `503` | `xolu` ping `> 30s` o nunca exitoso (incluye `XOLU-MOLU-FRONT-TIMEOUT`) |
| `down` | `503` | Proceso apagándose |

### Response JSON
```json
{
  "status": "ok",
  "timestamp": "2026-11-30T14:30:00.123456789Z",
  "checks": {
    "xolu": {
      "status": "available",
      "last_ping": "2026-11-30T14:29:55.123456789Z",
      "seconds_ago": 4.9
    }
  }
}
```

- **Cache 30s**: `/healthz` usa cache TTL de `30s` basado en el último ping exitoso para evitar tormentas de pings sobre `xolu` ante probes frecuentes.

---

## 8. Rotación de Logs

```bash
# Verificar rotación y compresión
ls -la /var/log/molu/
file /var/log/molu/system.log.*.gz
```

| Síntoma | Causa | Solución |
| :--- | :--- | :--- |
| Logs no rotan | `MOLU_FRONT_LOG_MAX_SIZE_MB` muy alto o `MOLU_FRONT_LOG_OUTPUT_PATH` vacío | Configurar directorio y tamaño límite en [configuration.md](./configuration.md) |
| Permisos denegados | Usuario sin permisos de escritura en directorio de logs | `chown -R molu:molu /var/log/molu` |
| Disco lleno | Retención muy alta o compresión desactivada | Ajustar `MOLU_FRONT_LOG_MAX_AGE_DAYS` y `MOLU_FRONT_LOG_COMPRESS=true` |

---

## 9. Checklist de Incidencia

```text
[ ] 1. Identificar request_id / trace_id de la petición afectada
[ ] 2. Buscar en logs: grep <request_id> /var/log/molu/*.log
[ ] 3. Identificar código de taxonomía (§3) en network/application/security
[ ] 4. Revisar detalles (details.fields, xolu_details, xolu_code, lastSuccessfulContact)
[ ] 5. Consultar métricas: rate(molu_errors_total[5m]) por código y componente
[ ] 6. Verificar health checks: molu (:9090/healthz), hub (:8091/healthz), xolu (/ready)
[ ] 7. Correlacionar con logs de xolu y del publicador en la misma marca temporal
[ ] 8. Aplicar el procedimiento correspondiente (§4 o §5)
[ ] 9. Documentar resolución y actualizar runbook si surge un patrón nuevo
```

---

## 10. Contactos y Escalamiento

| Nivel | Contacto | SLA |
| :--- | :--- | :--- |
| L1 (Operaciones) | On-call SRE | 15 min |
| L2 (Platform) | Platform team | 1 hora |
| L3 (Desarrollo) | Backend team | 4 horas |

**Documentación relacionada**:
- [Guía de Despliegue (4 procesos)](./deployment.md)
- [Despliegue de Telemetría (Spec 007)](./deployment/007-telemetry-deployment.md)
- [Configuración de Variables de Entorno](./configuration.md)
- [Extensibilidad RPI (Score)](./rpi-extensibility.md)
- [Diagrama de Secuencia de Telemetría](./diagrams/007-telemetry-sequence.mmd)
