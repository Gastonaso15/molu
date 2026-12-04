#!/usr/bin/env bash

# Arranque autónomo (standalone) de los servicios Molu/Hub con binarios ya compilados,
# conectándose obligatoriamente a una instancia de xolu que ya esté corriendo de fondo.
#
# No requiere Go ni el árbol fuente: puede pasarse junto con los binarios a una
# carpeta nueva y ejecutarse desde allí.
#
# Uso rápido:
#   1) Empaquetar los binarios compilados hacia una carpeta nueva:
#        ./scripts/standalone.sh pack /ruta/a/carpeta-nueva
#
#   2) En la carpeta nueva (con xolu ya corriendo de fondo):
#        cd /ruta/a/carpeta-nueva
#
#        # Modo para Antigravity (levanta hub + publishers; Antigravity arranca bin/molu):
#        ./standalone.sh start --no-molu --xolu-url http://127.0.0.1:9090
#        ./standalone.sh mcp-config   # imprime el JSON exacto para Antigravity (mcp_config.json)
#
#        # Modo completo en red (levanta también molu por streamable-http y openui-demo si está):
#        ./standalone.sh start --xolu-url http://127.0.0.1:9090
#
#        ./standalone.sh status       # verifica xolu externo, procesos activos y catálogo del Hub
#        ./standalone.sh logs -f      # sigue los logs de los servicios
#        ./standalone.sh stop         # apaga en orden inverso (desregistrando publicadores)

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
if [ -x "$SCRIPT_DIR/bin/molu" ] || [ -x "$SCRIPT_DIR/molu" ] || [ -x "$SCRIPT_DIR/bin/hub" ] || [ -x "$SCRIPT_DIR/hub" ]; then
  ROOT="${STANDALONE_ROOT:-$SCRIPT_DIR}"
elif [ -x "$SCRIPT_DIR/../bin/molu" ] || [ -x "$SCRIPT_DIR/../bin/hub" ]; then
  ROOT="${STANDALONE_ROOT:-$(cd "$SCRIPT_DIR/.." && pwd)}"
else
  ROOT="${STANDALONE_ROOT:-$SCRIPT_DIR}"
fi

# Cargar .env opcional si existe en la carpeta raíz
if [ -f "$ROOT/.env" ]; then
  set -a
  # shellcheck disable=SC1090
  . "$ROOT/.env"
  set +a
fi

# Directorio de estado: dentro del repo git usa .dev-xolu/standalone (ignorado por git);
# en una carpeta standalone usa ./runtime.
if [ -z "${STATE_DIR:-}" ]; then
  if [ -d "$ROOT/.git" ]; then
    STATE_DIR="$ROOT/.dev-xolu/standalone"
  else
    STATE_DIR="$ROOT/runtime"
  fi
fi

SECRETS_DIR="${SECRETS_DIR:-$STATE_DIR/secrets}"
LOG_DIR="${LOG_DIR:-$STATE_DIR/logs}"
PID_DIR="${PID_DIR:-$STATE_DIR/pids}"
MODE_FILE="$STATE_DIR/mode"
MCP_CONFIG_FILE="$STATE_DIR/mcp_config.json"

# Red y puertos por defecto (telemetría de molu en :9095 para no chocar con xolu en :9090)
HOST="${HOST:-127.0.0.1}"
XOLU_URL="${XOLU_URL:-http://127.0.0.1:9090}"
HUB_PORT="${HUB_PORT:-8091}"
ORDERS_PORT="${ORDERS_PORT:-8092}"
ISSUES_PORT="${ISSUES_PORT:-8093}"
MOLU_PORT="${MOLU_PORT:-8090}"
MOLU_TELEMETRY_PORT="${MOLU_TELEMETRY_PORT:-9095}"
OPENUI_PORT="${OPENUI_PORT:-8095}"

DEFAULT_TENANT="${DEFAULT_TENANT:-dev}"
MCP_HTTP_AUTH="${MCP_HTTP_AUTH:-bearer}" # bearer | none
MOLU_HUB_RPI_PROVIDER="${MOLU_HUB_RPI_PROVIDER:-admit-all}"
CATALOGUE_POLL_INTERVAL="${CATALOGUE_POLL_INTERVAL:-5s}"
LOG_LEVEL="${LOG_LEVEL:-info}"
LOG_FORMAT="${LOG_FORMAT:-json}"

ENABLE_MOLU="${ENABLE_MOLU:-true}"       # true | false (--no-molu pone false)
ENABLE_ORDERS="${ENABLE_ORDERS:-true}"
ENABLE_ISSUES="${ENABLE_ISSUES:-auto}"   # auto | true | false
ENABLE_OPENUI="${ENABLE_OPENUI:-auto}"   # auto | true | false
FOLLOW_LOGS=false

say()  { printf '\033[1;34m==>\033[0m %s\n' "$*"; }
ok()   { printf '\033[1;32m  [OK]\033[0m %s\n' "$*"; }
warn() { printf '\033[1;33m[WARN]\033[0m %s\n' "$*" >&2; }
die()  { printf '\033[1;31m[ERROR]\033[0m %s\n' "$*" >&2; exit 1; }

usage() {
  cat <<'EOF'
Uso: ./standalone.sh <comando> [opciones]

Requisito previo: debe haber una instancia de xolu corriendo de fondo
(por defecto en http://127.0.0.1:9090; configurable con --xolu-url o XOLU_URL).

Comandos:
  start                 Verifica xolu activo y levanta los servicios en segundo plano (por defecto)
  stop                  Detiene los servicios gestionados en orden inverso (no toca xolu)
  restart               Ejecuta stop seguido de start
  status                Verifica xolu externo, procesos levantados y herramientas en el Hub/MCP
  mcp-config            Imprime el bloque JSON listo para pegar en mcp_config.json de Antigravity
  stdio                 Ejecuta bin/molu en primer plano por stdio conectado al stack activo
  logs [servicio] [-f]  Muestra logs (hub|publisher-orders|publisher-issues|molu|openui-demo)
  pack <destino>        Copia binarios compilados (sin xolu), help/, .env.example y este script a <destino>

Opciones:
  --xolu-url URL        URL del xolu que corre de fondo (default: http://127.0.0.1:9090)
  --no-molu             Levanta solo Hub + publicadores (para que Antigravity arranque bin/molu por su cuenta)
  --no-issues           No levanta publisher-issues aunque el binario exista
  --no-openui           No levanta openui-demo aunque el binario exista
  -f, --follow          (con logs) Sigue los logs en vivo (tail -f)
  -h, --help            Muestra esta ayuda
EOF
}

CMD="start"
POSITIONAL=()
MOLU_FLAG_SET=false
while [ $# -gt 0 ]; do
  case "$1" in
    start|stop|restart|status|mcp-config|stdio|logs|pack)
      CMD="$1"
      shift
      break
      ;;
    --xolu-url)   XOLU_URL="${2:?falta URL tras --xolu-url}"; shift ;;
    --no-molu)    ENABLE_MOLU="false"; MOLU_FLAG_SET=true ;;
    --no-issues)  ENABLE_ISSUES="false" ;;
    --no-openui)  ENABLE_OPENUI="false" ;;
    -h|--help)    usage; exit 0 ;;
    *)            die "Opción o comando desconocido: $1 (usa --help)" ;;
  esac
  shift
done

while [ $# -gt 0 ]; do
  case "$1" in
    --xolu-url)   XOLU_URL="${2:?falta URL tras --xolu-url}"; shift ;;
    --no-molu)    ENABLE_MOLU="false"; MOLU_FLAG_SET=true ;;
    --no-issues)  ENABLE_ISSUES="false" ;;
    --no-openui)  ENABLE_OPENUI="false" ;;
    -f|--follow)  FOLLOW_LOGS=true ;;
    -h|--help)    usage; exit 0 ;;
    *)            POSITIONAL+=("$1") ;;
  esac
  shift
done

XOLU_URL="${XOLU_URL%/}"

find_bin() {
  local name="$1"
  local candidate
  for candidate in \
    "${BIN_DIR:-}/$name" \
    "$ROOT/bin/$name" \
    "$ROOT/$name"
  do
    if [ -n "$candidate" ] && [ -f "$candidate" ] && [ -x "$candidate" ]; then
      printf '%s\n' "$candidate"
      return 0
    fi
  done
  return 1
}

resolve_help_dirs() {
  if [ -n "${MOLU_FRONT_HELP_DIR:-}" ]; then
    printf '%s\n' "$MOLU_FRONT_HELP_DIR"
    return 0
  fi
  local dirs=()
  [ -d "$ROOT/help" ] && dirs+=("$ROOT/help")
  [ -d "$ROOT/pkg/publisher/orders/help" ] && dirs+=("$ROOT/pkg/publisher/orders/help")
  [ -d "$ROOT/pkg/publisher/issues/help" ] && dirs+=("$ROOT/pkg/publisher/issues/help")
  local IFS=":"
  printf '%s\n' "${dirs[*]:-}"
}

gen_secret() {
  if command -v openssl >/dev/null 2>&1; then
    openssl rand -hex 24
  elif [ -r /dev/urandom ]; then
    od -An -N24 -tx1 /dev/urandom | tr -d ' \n'
    printf '\n'
  else
    printf 'tok-%s-%s\n' "$$" "$(date +%s)"
  fi
}

ensure_secrets() {
  mkdir -p "$SECRETS_DIR"
  chmod 700 "$SECRETS_DIR" 2>/dev/null || true
  local name f
  for name in xolu.token orders.token issues.token mcp-http.token; do
    f="$SECRETS_DIR/$name"
    if [ ! -s "$f" ]; then
      gen_secret >"$f"
      chmod 600 "$f" 2>/dev/null || true
    fi
  done
}

require_background_xolu() {
  if ! curl -sf -m 3 -o /dev/null "$XOLU_URL/ready" 2>/dev/null; then
    die "No hay un xolu corriendo de fondo en $XOLU_URL/ready. Levántalo primero o indica su URL con --xolu-url <URL> (o XOLU_URL en .env)."
  fi
}

pid_file() { printf '%s/%s.pid\n' "$PID_DIR" "$1"; }
log_file() { printf '%s/%s.log\n' "$LOG_DIR" "$1"; }

is_running() {
  local pf pid
  pf="$(pid_file "$1")"
  [ -f "$pf" ] || return 1
  pid="$(tr -d '[:space:]' <"$pf" 2>/dev/null || true)"
  [ -n "$pid" ] && kill -0 "$pid" 2>/dev/null
}

get_pid() {
  local pf
  pf="$(pid_file "$1")"
  [ -f "$pf" ] && tr -d '[:space:]' <"$pf" 2>/dev/null || true
}

spawn_bg() {
  local name="$1"
  shift
  mkdir -p "$PID_DIR" "$LOG_DIR"
  local pf lf pid
  pf="$(pid_file "$name")"
  lf="$(log_file "$name")"

  if is_running "$name"; then
    ok "$name ya estaba corriendo (PID $(get_pid "$name"))"
    return 0
  fi

  if command -v setsid >/dev/null 2>&1; then
    nohup setsid "$@" >>"$lf" 2>&1 </dev/null &
  else
    nohup "$@" >>"$lf" 2>&1 </dev/null &
  fi
  pid=$!
  printf '%s\n' "$pid" >"$pf"
  disown "$pid" 2>/dev/null || true
}

wait_http() {
  local name="$1"
  local url="$2"
  local max_tries="${3:-40}"
  local i
  for i in $(seq 1 "$max_tries"); do
    if curl -sf -m 2 -o /dev/null "$url" 2>/dev/null; then
      return 0
    fi
    if ! is_running "$name"; then
      warn "Últimas líneas de $(log_file "$name"):"
      [ -f "$(log_file "$name")" ] && tail -n 20 "$(log_file "$name")" >&2 || true
      die "$name terminó inesperadamente al arrancar (ver $(log_file "$name"))"
    fi
    sleep 0.25
  done
  warn "Últimas líneas de $(log_file "$name"):"
  [ -f "$(log_file "$name")" ] && tail -n 20 "$(log_file "$name")" >&2 || true
  die "$name no respondió en $url tras esperar (ver $(log_file "$name"))"
}

stop_one() {
  local name="$1"
  local pf pid i
  pf="$(pid_file "$name")"
  if ! is_running "$name"; then
    rm -f "$pf"
    return 0
  fi
  pid="$(get_pid "$name")"
  say "Deteniendo $name (PID $pid)..."
  kill -TERM "$pid" 2>/dev/null || true
  for i in $(seq 1 24); do
    kill -0 "$pid" 2>/dev/null || break
    sleep 0.25
  done
  if kill -0 "$pid" 2>/dev/null; then
    warn "$name seguía vivo tras 6s; enviando SIGKILL"
    kill -9 "$pid" 2>/dev/null || true
  fi
  rm -f "$pf"
  ok "$name detenido"
}

count_tools() {
  grep -Eo '"input_?[sS]chema"[[:space:]]*:' 2>/dev/null | wc -l | tr -d '[:space:]' || printf '0'
}

write_mcp_config() {
  ensure_secrets
  local molu_bin help_dirs
  molu_bin="$(find_bin molu 2>/dev/null || printf '%s/bin/molu' "$ROOT")"
  help_dirs="$(resolve_help_dirs)"
  mkdir -p "$STATE_DIR"
  cat >"$MCP_CONFIG_FILE" <<EOF
{
  "mcpServers": {
    "molu": {
      "command": "$molu_bin",
      "args": [],
      "env": {
        "MOLU_FRONT_XOLU_URL": "$XOLU_URL",
        "MOLU_FRONT_XOLU_AUTH_MODE": "bearer",
        "MOLU_FRONT_XOLU_TOKEN_FILE": "$SECRETS_DIR/xolu.token",
        "MOLU_FRONT_HUB_URL": "http://$HOST:$HUB_PORT",
        "MOLU_FRONT_HUB_AUTH_MODE": "none",
        "MOLU_FRONT_DEFAULT_TENANT": "$DEFAULT_TENANT",
        "MOLU_FRONT_TRANSPORT": "stdio",
        "MOLU_FRONT_TOKEN_ORDERS_API_TOKEN_FILE": "$SECRETS_DIR/orders.token",
        "MOLU_FRONT_TOKEN_ISSUES_API_TOKEN_FILE": "$SECRETS_DIR/issues.token",
        "MOLU_FRONT_CATALOGUE_POLL_INTERVAL": "$CATALOGUE_POLL_INTERVAL",
        "MOLU_FRONT_TELEMETRY_ENABLED": "false",
        "MOLU_FRONT_HELP_ENABLED": "true",
        "MOLU_FRONT_HELP_DIR": "$help_dirs"
      }
    }
  }
}
EOF
}

cmd_mcp_config() {
  write_mcp_config
  cat "$MCP_CONFIG_FILE"
}

cmd_start() {
  # 1. Verificar xolu externo corriendo de fondo (obligatorio siempre)
  say "1. Verificando xolu corriendo de fondo en $XOLU_URL"
  require_background_xolu
  ok "xolu detectado y operativo -> $XOLU_URL/ready"

  local hub_bin molu_bin="" orders_bin="" issues_bin="" openui_bin=""
  hub_bin="$(find_bin hub)" || die "No se encontró el binario hub en $ROOT/bin ni en $ROOT"

  if [ "$ENABLE_ORDERS" != "false" ]; then
    orders_bin="$(find_bin publisher-orders)" || die "No se encontró publisher-orders (o define ENABLE_ORDERS=false)"
  fi

  if [ "$ENABLE_ISSUES" = "true" ]; then
    issues_bin="$(find_bin publisher-issues)" || die "ENABLE_ISSUES=true pero no se encontró publisher-issues"
  elif [ "$ENABLE_ISSUES" = "auto" ]; then
    issues_bin="$(find_bin publisher-issues || true)"
  fi

  if [ "$ENABLE_MOLU" != "false" ]; then
    molu_bin="$(find_bin molu)" || die "No se encontró el binario molu (o usa --no-molu para que lo arranque Antigravity)"
    if [ "$ENABLE_OPENUI" = "true" ]; then
      openui_bin="$(find_bin openui-demo)" || die "ENABLE_OPENUI=true pero no se encontró openui-demo"
    elif [ "$ENABLE_OPENUI" = "auto" ]; then
      openui_bin="$(find_bin openui-demo || true)"
    fi
  else
    # Si molu estaba corriendo de una ejecución previa sin --no-molu, detenerlo
    stop_one openui-demo
    stop_one molu
  fi

  ensure_secrets
  mkdir -p "$LOG_DIR" "$PID_DIR" "$STATE_DIR"
  if [ "$ENABLE_MOLU" = "false" ]; then
    printf 'no-molu\n' >"$MODE_FILE"
  else
    printf 'with-molu\n' >"$MODE_FILE"
  fi

  local hub_url help_dirs
  hub_url="http://$HOST:$HUB_PORT"
  help_dirs="$(resolve_help_dirs)"

  # 2. Hub Standalone
  say "2. Iniciando Hub en $hub_url"
  spawn_bg hub env \
    MOLU_HUB_HTTP_ADDR="$HOST:$HUB_PORT" \
    MOLU_HUB_RPI_PROVIDER="$MOLU_HUB_RPI_PROVIDER" \
    MOLU_HUB_RPI_RULES_FILE="${MOLU_HUB_RPI_RULES_FILE:-}" \
    MOLU_HUB_RPI_RULES_JSON="${MOLU_HUB_RPI_RULES_JSON:-}" \
    MOLU_HUB_PUBLISHER_TOKENS_FILE="${MOLU_HUB_PUBLISHER_TOKENS_FILE:-}" \
    MOLU_HUB_PUBLISHER_TOKENS_JSON="${MOLU_HUB_PUBLISHER_TOKENS_JSON:-}" \
    MOLU_FRONT_TELEMETRY_ENABLED=false \
    MOLU_FRONT_LOG_LEVEL="$LOG_LEVEL" \
    MOLU_FRONT_LOG_FORMAT="$LOG_FORMAT" \
    "$hub_bin"
  wait_http hub "$hub_url/healthz" 40
  ok "hub listo (PID $(get_pid hub)) -> $hub_url"

  local expected_publishers=0

  # 3. publisher-orders
  if [ -n "$orders_bin" ]; then
    local orders_url="http://$HOST:$ORDERS_PORT"
    say "3. Iniciando publisher-orders en $orders_url"
    spawn_bg publisher-orders env \
      MOLU_PUBLISHER_HTTP_ADDR="$HOST:$ORDERS_PORT" \
      MOLU_PUBLISHER_PUBLIC_URL="$orders_url" \
      MOLU_PUBLISHER_HUB_URL="$hub_url" \
      MOLU_PUBLISHER_XOLU_URL="$XOLU_URL" \
      MOLU_PUBLISHER_API_TOKEN_FILE="$SECRETS_DIR/orders.token" \
      "$orders_bin"
    wait_http publisher-orders "$orders_url/healthz" 40
    ok "publisher-orders listo (PID $(get_pid publisher-orders)) -> $orders_url"
    expected_publishers=$((expected_publishers + 1))
  fi

  # 4. publisher-issues (si existe)
  if [ -n "$issues_bin" ]; then
    local issues_url="http://$HOST:$ISSUES_PORT"
    say "4. Iniciando publisher-issues en $issues_url"
    spawn_bg publisher-issues env \
      MOLU_PUBLISHER_ISSUES_HTTP_ADDR="$HOST:$ISSUES_PORT" \
      MOLU_PUBLISHER_ISSUES_PUBLIC_URL="$issues_url" \
      MOLU_PUBLISHER_ISSUES_HUB_URL="$hub_url" \
      MOLU_PUBLISHER_ISSUES_XOLU_URL="$XOLU_URL" \
      MOLU_PUBLISHER_ISSUES_API_TOKEN_FILE="$SECRETS_DIR/issues.token" \
      "$issues_bin"
    wait_http publisher-issues "$issues_url/healthz" 40
    ok "publisher-issues listo (PID $(get_pid publisher-issues)) -> $issues_url"
    expected_publishers=$((expected_publishers + 1))
  fi

  # Esperar a que los publicadores registren sus funciones en el Hub
  local hub_tools=0
  if [ "$expected_publishers" -gt 0 ]; then
    local expected_min=1
    [ -n "$orders_bin" ] && [ -n "$issues_bin" ] && expected_min=34
    local _
    for _ in $(seq 1 30); do
      hub_tools="$(curl -sf -m 2 -X POST "$hub_url/api/v1/registry/list" -H "Content-Type: application/json" -d '{}' | count_tools)"
      if [ "${hub_tools:-0}" -ge "$expected_min" ]; then
        break
      fi
      sleep 0.2
    done
  fi

  write_mcp_config

  if [ "$ENABLE_MOLU" = "false" ]; then
    printf '\n'
    say "Stack backend operativo en modo --no-molu ($hub_tools funciones de dominio en Hub)"
    printf '  - xolu (fondo):     %s/ready\n' "$XOLU_URL"
    printf '  - hub:              %s/healthz\n' "$hub_url"
    [ -n "$orders_bin" ] && printf '  - publisher-orders: http://%s:%s/healthz\n' "$HOST" "$ORDERS_PORT"
    [ -n "$issues_bin" ] && printf '  - publisher-issues: http://%s:%s/healthz\n' "$HOST" "$ISSUES_PORT"
    printf '  - molu:             NO iniciado (lo arranca Antigravity por stdio)\n'
    printf '  - logs:             %s\n' "$LOG_DIR"
    printf '  - config MCP JSON:  %s (o ejecuta: ./standalone.sh mcp-config)\n' "$MCP_CONFIG_FILE"
    return 0
  fi

  # 5. molu (Frontal MCP en modo streamable-http)
  local molu_url="http://$HOST:$MOLU_PORT"
  local molu_health_url="http://$HOST:$MOLU_TELEMETRY_PORT/healthz"
  say "5. Iniciando molu (MCP streamable-http en $molu_url/mcp, telemetría en :$MOLU_TELEMETRY_PORT)"
  spawn_bg molu env \
    MOLU_FRONT_XOLU_URL="$XOLU_URL" \
    MOLU_FRONT_XOLU_AUTH_MODE="bearer" \
    MOLU_FRONT_XOLU_TOKEN_FILE="$SECRETS_DIR/xolu.token" \
    MOLU_FRONT_HUB_URL="$hub_url" \
    MOLU_FRONT_HUB_AUTH_MODE="none" \
    MOLU_FRONT_DEFAULT_TENANT="$DEFAULT_TENANT" \
    MOLU_FRONT_TRANSPORT="streamable-http" \
    MOLU_FRONT_HTTP_ADDR="$HOST:$MOLU_PORT" \
    MOLU_FRONT_HTTP_AUTH="$MCP_HTTP_AUTH" \
    MOLU_FRONT_HTTP_BEARER_TOKEN_FILE="$SECRETS_DIR/mcp-http.token" \
    MOLU_FRONT_TOKEN_ORDERS_API_TOKEN_FILE="$SECRETS_DIR/orders.token" \
    MOLU_FRONT_TOKEN_ISSUES_API_TOKEN_FILE="$SECRETS_DIR/issues.token" \
    MOLU_FRONT_CATALOGUE_POLL_INTERVAL="$CATALOGUE_POLL_INTERVAL" \
    MOLU_FRONT_TELEMETRY_ENABLED="true" \
    MOLU_FRONT_TELEMETRY_PORT="$MOLU_TELEMETRY_PORT" \
    MOLU_FRONT_HELP_ENABLED="true" \
    MOLU_FRONT_HELP_DIR="$help_dirs" \
    MOLU_FRONT_LOG_LEVEL="$LOG_LEVEL" \
    MOLU_FRONT_LOG_FORMAT="$LOG_FORMAT" \
    "$molu_bin"
  wait_http molu "$molu_health_url" 50
  ok "molu listo (PID $(get_pid molu)) -> $molu_url/mcp"

  # 6. openui-demo (opcional si existe el binario)
  if [ -n "$openui_bin" ]; then
    local openui_url="http://$HOST:$OPENUI_PORT"
    local gemini_key="${GEMINI_API_KEY:-}"
    if [ -z "$gemini_key" ] && [ -s "$SECRETS_DIR/gemini.key" ]; then
      gemini_key="$(tr -d '[:space:]' <"$SECRETS_DIR/gemini.key")"
    fi
    local mcp_token=""
    if [ "$MCP_HTTP_AUTH" = "bearer" ] && [ -f "$SECRETS_DIR/mcp-http.token" ]; then
      mcp_token="$(tr -d '[:space:]' <"$SECRETS_DIR/mcp-http.token")"
    fi
    say "6. Iniciando openui-demo en $openui_url"
    spawn_bg openui-demo env \
      OPENUI_DEMO_ADDR="$HOST:$OPENUI_PORT" \
      OPENUI_MOLU_TRANSPORT="http" \
      OPENUI_MOLU_URL="$molu_url/mcp" \
      OPENUI_MOLU_TOKEN="$mcp_token" \
      OPENUI_DEFAULT_TENANT="$DEFAULT_TENANT" \
      GEMINI_API_KEY="$gemini_key" \
      "$openui_bin"
    wait_http openui-demo "$openui_url/healthz" 40
    ok "openui-demo listo (PID $(get_pid openui-demo)) -> $openui_url"
  fi

  local auth_args=()
  if [ "$MCP_HTTP_AUTH" = "bearer" ]; then
    auth_args=(-H "Authorization: Bearer $(tr -d '[:space:]' <"$SECRETS_DIR/mcp-http.token")")
  fi
  local mcp_resp="" _
  for _ in $(seq 1 20); do
    mcp_resp="$(curl -sf -m 3 -X POST "$molu_url/mcp" \
      "${auth_args[@]}" \
      -H "Content-Type: application/json" \
      -d "{\"jsonrpc\":\"2.0\",\"id\":1,\"method\":\"tools/list\",\"params\":{\"tenant\":\"$DEFAULT_TENANT\"}}" 2>/dev/null || true)"
    [ -n "$mcp_resp" ] && break
    sleep 0.25
  done
  [ -n "$mcp_resp" ] || die "molu no respondió a tools/list en $molu_url/mcp"
  local total_tools
  total_tools="$(printf '%s' "$mcp_resp" | count_tools)"

  printf '\n'
  say "Stack standalone operativo ($total_tools herramientas expuestas en MCP para tenant '$DEFAULT_TENANT')"
  printf '  - xolu (fondo):     %s/ready\n' "$XOLU_URL"
  printf '  - hub:              %s/healthz\n' "$hub_url"
  [ -n "$orders_bin" ] && printf '  - publisher-orders: http://%s:%s/healthz\n' "$HOST" "$ORDERS_PORT"
  [ -n "$issues_bin" ] && printf '  - publisher-issues: http://%s:%s/healthz\n' "$HOST" "$ISSUES_PORT"
  printf '  - molu (MCP HTTP):  %s/mcp\n' "$molu_url"
  printf '  - molu (healthz):   http://%s:%s/healthz\n' "$HOST" "$MOLU_TELEMETRY_PORT"
  [ -n "$openui_bin" ] && printf '  - openui-demo (UI): http://%s:%s\n' "$HOST" "$OPENUI_PORT"
  printf '  - logs:             %s\n' "$LOG_DIR"
  printf '  - config MCP JSON:  %s\n' "$MCP_CONFIG_FILE"
}

cmd_stop() {
  # Orden inverso para que los publicadores se desregistren antes de apagar el Hub.
  # xolu corre de fondo por cuenta del usuario y nunca se detiene desde aquí.
  stop_one openui-demo
  stop_one molu
  stop_one publisher-issues
  stop_one publisher-orders
  stop_one hub
}

check_service_row() {
  local name="$1"
  local url="$2"
  local required="$3"
  local pid="-"
  local proc_state="STOPPED"
  local http_state="DOWN"

  if [ "$name" = "xolu (fondo)" ]; then
    proc_state="EXTERNAL"
  elif is_running "$name"; then
    pid="$(get_pid "$name")"
    proc_state="RUNNING"
  fi

  if curl -sf -m 2 -o /dev/null "$url" 2>/dev/null; then
    http_state="OK"
  fi

  printf '  %-18s %-10s PID=%-8s HTTP=%-5s (%s)\n' "$name" "$proc_state" "$pid" "$http_state" "$url"

  if [ "$required" = "true" ]; then
    if [ "$name" != "xolu (fondo)" ] && [ "$proc_state" != "RUNNING" ]; then
      return 1
    fi
    if [ "$http_state" != "OK" ]; then
      return 1
    fi
  fi
  return 0
}

cmd_status() {
  local hub_url molu_url rc=0 expect_molu="$ENABLE_MOLU"
  hub_url="http://$HOST:$HUB_PORT"
  molu_url="http://$HOST:$MOLU_PORT"

  if ! $MOLU_FLAG_SET && [ -f "$MODE_FILE" ]; then
    if [ "$(tr -d '[:space:]' <"$MODE_FILE" 2>/dev/null || true)" = "no-molu" ]; then
      expect_molu="false"
    fi
  fi

  say "Estado del stack standalone (STATE_DIR=$STATE_DIR)"
  check_service_row "xolu (fondo)" "$XOLU_URL/ready" "true" || rc=1
  check_service_row "hub" "$hub_url/healthz" "true" || rc=1

  if [ "$ENABLE_ORDERS" != "false" ]; then
    check_service_row "publisher-orders" "http://$HOST:$ORDERS_PORT/healthz" "true" || rc=1
  fi
  if is_running "publisher-issues" || [ "$ENABLE_ISSUES" = "true" ]; then
    check_service_row "publisher-issues" "http://$HOST:$ISSUES_PORT/healthz" "true" || rc=1
  elif find_bin publisher-issues >/dev/null 2>&1; then
    check_service_row "publisher-issues" "http://$HOST:$ISSUES_PORT/healthz" "false" || true
  fi

  if [ "$expect_molu" = "false" ] && ! is_running "molu"; then
    printf '  %-18s %-10s PID=%-8s HTTP=%-5s (%s)\n' "molu" "EXTERNAL" "-" "SKIP" "lo arranca Antigravity por stdio"
  else
    check_service_row "molu" "http://$HOST:$MOLU_TELEMETRY_PORT/healthz" "true" || rc=1
  fi

  if is_running "openui-demo" || [ "$ENABLE_OPENUI" = "true" ]; then
    check_service_row "openui-demo" "http://$HOST:$OPENUI_PORT/healthz" "true" || rc=1
  fi

  if curl -sf -m 2 -o /dev/null "$hub_url/healthz" 2>/dev/null; then
    local hub_tools
    hub_tools="$(curl -sf -m 2 -X POST "$hub_url/api/v1/registry/list" -H "Content-Type: application/json" -d '{}' | count_tools)"
    if is_running "molu"; then
      local auth_args=() mcp_tools
      if [ "$MCP_HTTP_AUTH" = "bearer" ] && [ -f "$SECRETS_DIR/mcp-http.token" ]; then
        auth_args=(-H "Authorization: Bearer $(tr -d '[:space:]' <"$SECRETS_DIR/mcp-http.token")")
      fi
      mcp_tools="$(curl -sf -m 2 -X POST "$molu_url/mcp" \
        "${auth_args[@]}" \
        -H "Content-Type: application/json" \
        -d "{\"jsonrpc\":\"2.0\",\"id\":1,\"method\":\"tools/list\",\"params\":{\"tenant\":\"$DEFAULT_TENANT\"}}" | count_tools)"
      printf '  Catálogo Hub: %s funciones de dominio | Superficie MCP (%s): %s herramientas totales\n' \
        "${hub_tools:-0}" "$DEFAULT_TENANT" "${mcp_tools:-0}"
    else
      printf '  Catálogo Hub: %s funciones de dominio listas para molu (Antigravity)\n' "${hub_tools:-0}"
    fi
  fi
  return "$rc"
}

cmd_stdio() {
  require_background_xolu
  local molu_bin
  molu_bin="$(find_bin molu)" || die "No se encontró el binario 'molu'"
  ensure_secrets
  exec env \
    MOLU_FRONT_XOLU_URL="$XOLU_URL" \
    MOLU_FRONT_XOLU_AUTH_MODE="bearer" \
    MOLU_FRONT_XOLU_TOKEN_FILE="$SECRETS_DIR/xolu.token" \
    MOLU_FRONT_HUB_URL="http://$HOST:$HUB_PORT" \
    MOLU_FRONT_HUB_AUTH_MODE="none" \
    MOLU_FRONT_DEFAULT_TENANT="$DEFAULT_TENANT" \
    MOLU_FRONT_TRANSPORT="stdio" \
    MOLU_FRONT_TOKEN_ORDERS_API_TOKEN_FILE="$SECRETS_DIR/orders.token" \
    MOLU_FRONT_TOKEN_ISSUES_API_TOKEN_FILE="$SECRETS_DIR/issues.token" \
    MOLU_FRONT_CATALOGUE_POLL_INTERVAL="$CATALOGUE_POLL_INTERVAL" \
    MOLU_FRONT_TELEMETRY_ENABLED="false" \
    MOLU_FRONT_HELP_ENABLED="true" \
    MOLU_FRONT_HELP_DIR="$(resolve_help_dirs)" \
    MOLU_FRONT_LOG_LEVEL="$LOG_LEVEL" \
    MOLU_FRONT_LOG_FORMAT="$LOG_FORMAT" \
    "$molu_bin"
}

cmd_logs() {
  local svc="${POSITIONAL[0]:-}"
  if [ -n "$svc" ]; then
    local lf
    lf="$(log_file "$svc")"
    [ -f "$lf" ] || die "No existe el log $lf"
    if $FOLLOW_LOGS; then
      exec tail -n 50 -f "$lf"
    else
      tail -n 50 "$lf"
    fi
  else
    shopt -s nullglob
    local files=("$LOG_DIR"/*.log)
    shopt -u nullglob
    [ "${#files[@]}" -gt 0 ] || die "Aún no hay archivos de log en $LOG_DIR"
    if $FOLLOW_LOGS; then
      exec tail -n 25 -f "${files[@]}"
    else
      tail -n 25 "${files[@]}"
    fi
  fi
}

cmd_pack() {
  local dest="${POSITIONAL[0]:-}"
  [ -n "$dest" ] || die "Indica la carpeta de destino: ./scripts/standalone.sh pack /ruta/carpeta-nueva"

  local hub_bin molu_bin=""
  hub_bin="$(find_bin hub)" || die "Falta compilar 'hub' (ejecuta 'make build' primero)"
  molu_bin="$(find_bin molu || true)"

  mkdir -p "$dest/bin" "$dest/help"

  cp -f "${BASH_SOURCE[0]}" "$dest/standalone.sh"
  chmod +x "$dest/standalone.sh"

  cp -f "$hub_bin" "$dest/bin/hub"
  chmod +x "$dest/bin/hub"
  local copied=("hub")

  if [ -n "$molu_bin" ]; then
    cp -f "$molu_bin" "$dest/bin/molu"
    chmod +x "$dest/bin/molu"
    copied+=("molu")
  fi

  local opt_bin name
  for name in publisher-orders publisher-issues openui-demo; do
    if opt_bin="$(find_bin "$name" 2>/dev/null)"; then
      cp -f "$opt_bin" "$dest/bin/$name"
      chmod +x "$dest/bin/$name"
      copied+=("$name")
    fi
  done

  shopt -s nullglob
  local md
  for md in \
    "$ROOT"/help/*.md \
    "$ROOT"/pkg/publisher/orders/help/*.md \
    "$ROOT"/pkg/publisher/issues/help/*.md
  do
    cp -f "$md" "$dest/help/"
  done
  shopt -u nullglob

  cat >"$dest/.env.example" <<'EOF'
# Configuración opcional para ./standalone.sh (renombrar a .env para activar)
# xolu debe estar corriendo de fondo en esta URL:
XOLU_URL=http://127.0.0.1:9090

HOST=127.0.0.1
HUB_PORT=8091
ORDERS_PORT=8092
ISSUES_PORT=8093
MOLU_PORT=8090
MOLU_TELEMETRY_PORT=9095
OPENUI_PORT=8095

# Pon ENABLE_MOLU=false si Antigravity arrancará bin/molu directamente por su cuenta
ENABLE_MOLU=true
DEFAULT_TENANT=dev
MCP_HTTP_AUTH=bearer
MOLU_HUB_RPI_PROVIDER=admit-all
LOG_LEVEL=info
LOG_FORMAT=json

# ENABLE_ISSUES=auto
# ENABLE_OPENUI=auto
# GEMINI_API_KEY=
EOF

  say "Paquete standalone creado en: $dest (xolu no incluido: se conecta al xolu de fondo)"
  printf '  - Binarios incluidos: %s\n' "${copied[*]}"
  printf '  - Para uso con Antigravity (sin levantar molu aquí):\n'
  printf '      cd "%s" && ./standalone.sh start --no-molu --xolu-url http://127.0.0.1:9090\n' "$dest"
  printf '      ./standalone.sh mcp-config\n'
  printf '  - Para levantar todo incluido molu HTTP:\n'
  printf '      cd "%s" && ./standalone.sh start --xolu-url http://127.0.0.1:9090\n' "$dest"
}

case "$CMD" in
  start)      cmd_start ;;
  stop)       cmd_stop ;;
  restart)    cmd_stop; cmd_start ;;
  status)     cmd_status ;;
  mcp-config) cmd_mcp_config ;;
  stdio)      cmd_stdio ;;
  logs)       cmd_logs ;;
  pack)       cmd_pack ;;
esac