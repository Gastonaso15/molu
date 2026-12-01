#!/usr/bin/env bash
# Levanta un xolu local con datos de demo de Seam para probar molu.
#
#   ./scripts/levantar-xolu.sh                 arranca xolu (puerto 9191) y carga la semilla 01 si la base está vacía
#   ./scripts/levantar-xolu.sh --seed 05       usa otra semilla (01 a 06)
#   ./scripts/levantar-xolu.sh --reset         borra los datos y vuelve a sembrar
#   ./scripts/levantar-xolu.sh --no-seed       arranca sin cargar semilla
#   ./scripts/levantar-xolu.sh --port 9292     otro puerto
#   ./scripts/levantar-xolu.sh stop            apaga el xolu que lanzó este script
#   ./scripts/levantar-xolu.sh status          dice si está corriendo
#
# Todo el estado (binario, datos, entorno de Python, log) vive en .dev-xolu/
# en la raíz del repo (ignorado por git) y se puede borrar sin riesgo.
#
# Hace falta el código de xolu (para compilarlo) y las semillas de Seam, que
# no viven en este repo. Si están en SEAM-CURE/ dentro del repo o en ../SEAM-CURE/
# junto al repo se encuentran solos; si no, indica dónde:
#   XOLU_SRC=/ruta/a/xolu          carpeta con cmd/xolu (se compila con Go)
#   XOLU_BIN=/ruta/a/xolu          o un binario ya compilado (no hace falta Go)
#   SEEDS_DIR=/ruta/a/seam/seeds   carpeta con seed-01-*.py ... seed-06-*.py
#
# xolu se arranca con /api/v2 y calendario activados (XOLU_API_V2_ENABLED y
# XOLU_CAL_ENABLED): sin ellos, walk, machine_history y cal_* dan 404.
# La semilla 01 se carga con --schemas (Seam 0.4.5 y xolu 0.31.0 en adelante):
# registra un esquema por entidad, así que /api/v1/schemas y describe devuelven
# esquemas reales y no inferidos. Las demás semillas no lo soportan y siguen sin
# esquemas (has_schema: false); molu usa sus 13 primitivos fijos. Los esquemas
# solo se pueden registrar antes de sembrar: una base ya sembrada sin ellos
# necesita --reset.

set -euo pipefail

REPO="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
STATE="${STATE:-$REPO/.dev-xolu}"

# Carpetas hermanas del repo donde suelen estar las versiones descargadas.
latest() { ls -d "$@" 2>/dev/null | sort -V | tail -1 || true; }
XOLU_SRC="${XOLU_SRC:-$(latest "$REPO"/../xolu*/ "$REPO"/../SEAM-CURE/xolu*/)}"
SEEDS_DIR="${SEEDS_DIR:-$(latest "$REPO"/../seam*/seeds/ "$REPO"/../SEAM-CURE/seam*/seeds/ "$REPO"/SEAM-CURE/seam*/seeds/)}"
XOLU_BIN="${XOLU_BIN:-}"

# SEAM-CURE/ también puede estar dentro del repo (ignorada por git), y xolu puede
# venir como el zip de GitHub (xolu-main (1)/xolu-main/): vale cualquier carpeta
# xolu* que tenga cmd/xolu.
if [ ! -d "$XOLU_SRC/cmd/xolu" ]; then
  XOLU_SRC="$(find "$REPO/SEAM-CURE" "$REPO/../SEAM-CURE" -maxdepth 3 -type d -path '*/xolu*/cmd/xolu' 2>/dev/null \
    | sed 's#/cmd/xolu$##' | sort -V | tail -1 || true)"
fi

# Windows (Git Bash): el binario lleva .exe, el venv guarda python en Scripts/
# y python3 suele ser el acceso directo de la Microsoft Store.
case "$(uname -s)" in
  MINGW*|MSYS*|CYGWIN*) EXE=.exe; VENV_BIN=Scripts; PY_SYS="py -3" ;;
  *)                    EXE=;     VENV_BIN=bin;     PY_SYS=python3 ;;
esac

PORT=9090
SEED=01
RESET=false
DO_SEED=true
CMD=start

while [ $# -gt 0 ]; do
  case "$1" in
    stop|status) CMD="$1" ;;
    --port)      PORT="${2:?falta el número de puerto}"; shift ;;
    --seed)      SEED="${2:?falta el número de semilla}"; shift ;;
    --reset)     RESET=true ;;
    --no-seed)   DO_SEED=false ;;
    -h|--help)   sed -n '2,15p' "${BASH_SOURCE[0]}"; exit 0 ;;
    *) echo "Opción desconocida: $1 (usa --help)" >&2; exit 2 ;;
  esac
  shift
done

BIN="${XOLU_BIN:-$STATE/xolu$EXE}"
DATA="$STATE/data-$PORT"
VENV="$STATE/venv"
VENV_PY="$VENV/$VENV_BIN/python$EXE"
PIDFILE="$STATE/xolu-$PORT.pid"
LOG="$STATE/xolu-$PORT.log"
URL="http://127.0.0.1:$PORT"

say() { printf '\033[1m==>\033[0m %s\n' "$*"; }
die() { printf '\033[31mError:\033[0m %s\n' "$*" >&2; exit 1; }

is_running() {
  [ -f "$PIDFILE" ] && kill -0 "$(cat "$PIDFILE")" 2>/dev/null
}

stop_xolu() {
  if is_running; then
    say "Apagando xolu (PID $(cat "$PIDFILE"))"
    kill "$(cat "$PIDFILE")" 2>/dev/null || true
    for _ in 1 2 3 4 5 6 7 8 9 10; do is_running || break; sleep 0.5; done
    is_running && kill -9 "$(cat "$PIDFILE")" 2>/dev/null || true
  else
    say "No hay un xolu lanzado por este script en el puerto $PORT"
  fi
  rm -f "$PIDFILE"
}

case "$CMD" in
  stop)   stop_xolu; exit 0 ;;
  status)
    if is_running; then say "Corriendo en $URL (PID $(cat "$PIDFILE"))"; else say "Apagado"; fi
    exit 0 ;;
esac

if [ -z "$XOLU_BIN" ] && [ ! -x "$BIN" ]; then
  [ -n "$XOLU_SRC" ] && [ -d "$XOLU_SRC/cmd/xolu" ] \
    || die "no encuentro el código de xolu; indica XOLU_SRC=/ruta/a/xolu o XOLU_BIN=/ruta/al/binario"
fi
SEED_FILE=""
if $DO_SEED; then
  [ -n "$SEEDS_DIR" ] || die "no encuentro las semillas de Seam; indica SEEDS_DIR=/ruta/a/seam/seeds o usa --no-seed"
  SEED_FILE="$(ls "$SEEDS_DIR"/seed-"$SEED"-*.py 2>/dev/null | head -1 || true)"
  [ -n "$SEED_FILE" ] || die "no encuentro la semilla $SEED en $SEEDS_DIR"
fi

if curl -s -m 2 -o /dev/null "$URL/ready" && ! is_running; then
  die "el puerto $PORT ya responde y no lo lanzó este script; elige otro con --port"
fi

mkdir -p "$STATE"

# Compila xolu la primera vez y vuelve a compilarlo cuando la carpeta del código
# es de otra versión que el binario guardado en .dev-xolu/ (si no, quedaría
# corriendo un xolu viejo aunque se haya copiado uno nuevo).
NEED_BUILD=false
if [ -z "$XOLU_BIN" ]; then
  if [ ! -x "$BIN" ]; then
    NEED_BUILD=true
  elif [ -n "$XOLU_SRC" ] && [ -f "$XOLU_SRC/VERSION" ]; then
    SRC_VER="$(tr -d '[:space:]' < "$XOLU_SRC/VERSION")"
    BIN_VER="$("$BIN" --version 2>/dev/null | grep -Eo '[0-9]+\.[0-9]+\.[0-9]+[^ ]*' | head -1 || true)"
    if [ "$SRC_VER" != "$BIN_VER" ]; then
      say "El binario es xolu ${BIN_VER:-desconocido} y el código es ${SRC_VER}: se recompila"
      NEED_BUILD=true
    fi
  fi
fi
if $NEED_BUILD; then
  say "Compilando xolu desde $XOLU_SRC (la primera vez tarda)"
  command -v go >/dev/null || die "hace falta Go para compilar xolu"
  # Si hay un xolu viejo corriendo, se apaga para arrancar el nuevo (los datos se conservan).
  if is_running; then stop_xolu; fi
  (cd "$XOLU_SRC" && go build -o "$BIN" ./cmd/xolu)
fi

PYTHON_CMD=""
if $DO_SEED; then
  # La comprobación usa -I igual que la ejecución de la semilla: con -I Python ignora los
  # paquetes de `pip install --user`; sin él la comprobación pasaba y la semilla fallaba.
  if $PY_SYS -I -c "import bcrypt, requests" >/dev/null 2>&1; then
    PYTHON_CMD="$PY_SYS"
  elif [ -x "$VENV_PY" ] && "$VENV_PY" -I -c "import bcrypt, requests" >/dev/null 2>&1; then
    PYTHON_CMD="$VENV_PY"
  else
    say "Creando entorno de Python con bcrypt y requests"
    # Un venv a medias (sin pip o sin los paquetes) se recrea desde cero.
    [ -n "$VENV" ] && rm -rf "$VENV"
    $PY_SYS -m venv --system-site-packages "$VENV" 2>/dev/null || $PY_SYS -m venv "$VENV" \
      || die "no se pudo crear el entorno de Python en $VENV (¿falta el módulo venv?)"
    PIPLOG="$STATE/pip-install.log"
    "$VENV_PY" -m pip install bcrypt requests >"$PIPLOG" 2>&1 \
      || { tail -15 "$PIPLOG" >&2; die "falló pip install bcrypt requests (log: $PIPLOG)"; }
    PYTHON_CMD="$VENV_PY"
    $PYTHON_CMD -I -c "import bcrypt, requests" >/dev/null 2>&1 \
      || die "hace falta bcrypt y requests en Python (pip install bcrypt requests)"
  fi
fi

if $RESET; then
  stop_xolu
  say "Borrando datos de $DATA"
  rm -rf "$DATA"
fi

if is_running; then
  say "xolu ya estaba corriendo en $URL (PID $(cat "$PIDFILE"))"
else
  mkdir -p "$DATA"
  say "Arrancando xolu en $URL"
  # Git Bash no trae setsid: si no está, se arranca sin él.
  SETSID=""; command -v setsid >/dev/null 2>&1 && SETSID=setsid
  XOLU_API_V2_ENABLED=true XOLU_CAL_ENABLED=true \
  XOLU_AUTH_TYPE=none XOLU_METRICS_ENABLED=false \
    nohup $SETSID "$BIN" --host 127.0.0.1 --port "$PORT" --base-dir "$DATA" --no-ascii \
    >"$LOG" 2>&1 &
  echo $! >"$PIDFILE"
  disown $! 2>/dev/null || true
fi

for _ in $(seq 1 40); do
  curl -s -m 2 -o /dev/null "$URL/ready" && break
  is_running || { tail -20 "$LOG" >&2; die "xolu se cerró al arrancar (log: $LOG)"; }
  sleep 0.5
done
curl -s -m 2 "$URL/ready" >/dev/null || die "xolu no respondió en $URL (log: $LOG)"

MARK="$DATA/.seeded-$SEED"
if $DO_SEED; then
  if [ -f "$MARK" ]; then
    say "La semilla $SEED ya estaba cargada (usa --reset para recargar)"
  else
    say "Cargando semilla $SEED ($(basename "$SEED_FILE"))"
    SEED_ARGS=""
    # --schemas solo existe en las semillas nuevas (la 01); se detecta en el archivo
    # para no romper con una carpeta de semillas anterior.
    if grep -q -- '--schemas' "$SEED_FILE" 2>/dev/null; then SEED_ARGS="--schemas"; fi
    # -X utf8: las semillas imprimen ✓/✗ y la consola de Windows no los soporta.
    NO_PROXY=127.0.0.1,localhost $PYTHON_CMD -X utf8 -I "$SEED_FILE" --url "$URL" $SEED_ARGS >"$STATE/seed-$PORT.log" 2>&1 \
      || { tail -15 "$STATE/seed-$PORT.log" >&2; die "falló la semilla (log: $STATE/seed-$PORT.log). Si quedó cargada a medias, repite con --reset"; }
    touch "$MARK"
    sed -n '/Entities created:/,$p' "$STATE/seed-$PORT.log"
  fi

  # Inicializa definiciones y máquinas FSM v2 y calendarios para pruebas de MCP
  if ! curl -sf "$URL/api/v2/fsm/machine/1/state" >/dev/null 2>&1; then
    curl -sf -X POST "$URL/api/v2/fsm/def" -H "Content-Type: application/json" -d '{
      "name": "Ciclo de Vida — Vehículo",
      "description": "Estados operativos de vehículos livianos de flota",
      "initial": "disponible",
      "determinism": "strict",
      "states": {
        "disponible": {"terminal": false},
        "en_uso": {"terminal": false},
        "en_servicio": {"terminal": false},
        "dado_de_baja": {"terminal": true}
      },
      "transitions": [
        {"from": "disponible", "input": "qr_scan", "to": "en_uso"},
        {"from": "disponible", "input": "custom_driver", "to": "en_servicio"},
        {"from": "en_uso", "input": "qr_scan", "to": "disponible"},
        {"from": "en_uso", "input": "custom_driver", "to": "en_servicio"},
        {"from": "en_servicio", "input": "custom_driver", "to": "disponible"},
        {"from": "en_servicio", "input": "api_call", "to": "dado_de_baja"}
      ]
    }' >/dev/null 2>&1 || true

    curl -sf -X POST "$URL/api/v2/fsm/machine" -H "Content-Type: application/json" -d '{"definition": 1}' >/dev/null 2>&1 || true

    curl -sf -X POST "$URL/api/v2/fsm/def" -H "Content-Type: application/json" -d '{
      "name": "Ciclo de Vida — Maquinaria Pesada",
      "description": "Estados operativos de maquinaria pesada y agrícola",
      "initial": "operativo",
      "determinism": "strict",
      "states": {
        "operativo": {"terminal": false},
        "mantenimiento_prog": {"terminal": false},
        "en_reparacion": {"terminal": false},
        "fuera_de_servicio": {"terminal": true}
      },
      "transitions": [
        {"from": "operativo", "input": "maint_due", "to": "mantenimiento_prog"},
        {"from": "operativo", "input": "custom_driver", "to": "en_reparacion"},
        {"from": "mantenimiento_prog", "input": "custom_driver", "to": "operativo"},
        {"from": "en_reparacion", "input": "custom_driver", "to": "operativo"},
        {"from": "en_reparacion", "input": "api_call", "to": "fuera_de_servicio"}
      ]
    }' >/dev/null 2>&1 || true

    curl -sf -X POST "$URL/api/v2/fsm/machine" -H "Content-Type: application/json" -d '{"definition": 2}' >/dev/null 2>&1 || true
  fi

  curl -sf -X POST "$URL/api/v2/cal/calendars" -H "Content-Type: application/json" -d '{"calendar_id":"VH-001"}' >/dev/null 2>&1 || true
  curl -sf -X POST "$URL/api/v2/cal/calendars" -H "Content-Type: application/json" -d '{"calendar_id":"room-a"}' >/dev/null 2>&1 || true
  curl -sf -X POST "$URL/api/v2/cal/propose" -H "Content-Type: application/json" -d '{
    "calendar_id": "VH-001",
    "booking_id": "bk-1001",
    "bearer": 1,
    "span": {"start": "2026-10-26T14:00:00Z", "end": "2026-10-26T15:00:00Z"}
  }' >/dev/null 2>&1 || true
fi

cat <<EOF

xolu listo en $URL   (PID $(cat "$PIDFILE"))
  log:      $LOG
  apagar:   $0 stop --port $PORT

Para probar molu contra este xolu:
  MOLU_FRONT_XOLU_URL=$URL MOLU_FRONT_XOLU_AUTH_MODE=bearer MOLU_FRONT_XOLU_TOKEN_FILE=<archivo con un token> ./bin/molu
  make inspector XOLU_URL=$URL
EOF
