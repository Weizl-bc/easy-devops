#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT_DIR="$(cd "$SCRIPT_DIR/.." && pwd)"

HOST="${EASY_DEVOPS_HOST:-0.0.0.0}"
PORT="${EASY_DEVOPS_PORT:-8080}"
DATA_DIR="${EASY_DEVOPS_DATA_DIR:-$ROOT_DIR/data}"
INTERNAL_URL="${EASY_DEVOPS_INTERNAL_URL:-}"
EXTERNAL_URL="${EASY_DEVOPS_EXTERNAL_URL:-}"
DB_DRIVER="${EASY_DEVOPS_DB_DRIVER:-}"
DB_DSN="${EASY_DEVOPS_DB_DSN:-}"
DB_HOST="${EASY_DEVOPS_DB_HOST:-}"
DB_PORT="${EASY_DEVOPS_DB_PORT:-}"
DB_USER="${EASY_DEVOPS_DB_USER:-}"
DB_PASSWORD="${EASY_DEVOPS_DB_PASSWORD:-}"
DB_NAME="${EASY_DEVOPS_DB_NAME:-}"

find_bin() {
  local os arch
  os="$(uname -s | tr '[:upper:]' '[:lower:]')"
  arch="$(uname -m)"
  case "$arch" in
    x86_64|amd64) arch="amd64" ;;
    aarch64|arm64) arch="arm64" ;;
  esac
  for c in \
    "$SCRIPT_DIR/easy-devops" \
    "$ROOT_DIR/easy-devops" \
    "$ROOT_DIR/bin/easy-devops" \
    "$ROOT_DIR/bin/easy-devops-${os}-${arch}"; do
    if [ -x "$c" ]; then
      echo "$c"
      return 0
    fi
  done
  if command -v easy-devops >/dev/null 2>&1; then
    command -v easy-devops
    return 0
  fi
  return 1
}

PID_FILE=""
LOG_FILE=""
update_paths() {
  mkdir -p "$DATA_DIR"
  DATA_DIR="$(cd "$DATA_DIR" && pwd)"
  PID_FILE="$DATA_DIR/server.pid"
  LOG_FILE="$DATA_DIR/server.log"
}

is_running() {
  [ -f "$PID_FILE" ] || return 1
  local pid
  pid="$(cat "$PID_FILE" 2>/dev/null || true)"
  [ -n "$pid" ] && kill -0 "$pid" 2>/dev/null
}

ACTION="foreground"
EXTRA_ARGS=()

while [ $# -gt 0 ]; do
  case "$1" in
    -d|--daemon) ACTION="daemon"; shift ;;
    stop|status|install-service|uninstall-service) ACTION="$1"; shift ;;
    --host) HOST="$2"; shift 2 ;;
    --port) PORT="$2"; shift 2 ;;
    --data-dir) DATA_DIR="$2"; shift 2 ;;
    --internal-url) INTERNAL_URL="$2"; shift 2 ;;
    --external-url) EXTERNAL_URL="$2"; shift 2 ;;
    --db-driver) DB_DRIVER="$2"; shift 2 ;;
    --db-dsn) DB_DSN="$2"; shift 2 ;;
    --db-host) DB_HOST="$2"; shift 2 ;;
    --db-port) DB_PORT="$2"; shift 2 ;;
    --db-user) DB_USER="$2"; shift 2 ;;
    --db-password) DB_PASSWORD="$2"; shift 2 ;;
    --db-name) DB_NAME="$2"; shift 2 ;;
    *) EXTRA_ARGS+=("$1"); shift ;;
  esac
done

update_paths

case "$ACTION" in
  status)
    if is_running; then
      echo "[RUNNING] Easy-DevOps Server 正在运行 (PID=$(cat "$PID_FILE"))"
      exit 0
    fi
    echo "[STOPPED] Easy-DevOps Server 未运行"
    exit 1
    ;;
  stop)
    if is_running; then
      pid="$(cat "$PID_FILE")"
      kill "$pid" 2>/dev/null || true
      for _ in $(seq 1 20); do
        if ! kill -0 "$pid" 2>/dev/null; then break; fi
        sleep 0.2
      done
      kill -9 "$pid" 2>/dev/null || true
      rm -f "$PID_FILE"
      echo "[OK] 已停止 Easy-DevOps Server (PID=$pid)"
    else
      rm -f "$PID_FILE"
      echo "[INFO] 未检测到运行中的 Easy-DevOps Server"
    fi
    exit 0
    ;;
esac

BIN="$(find_bin || true)"
if [ -z "$BIN" ]; then
  echo "[ERROR] 未找到 easy-devops 可执行文件，请先运行 make build 或将二进制放入 bin/ 目录。" >&2
  exit 1
fi

ARGS=(--host "$HOST" --port "$PORT" --data-dir "$DATA_DIR")
[ -n "$INTERNAL_URL" ] && ARGS+=(--internal-url "$INTERNAL_URL")
[ -n "$EXTERNAL_URL" ] && ARGS+=(--external-url "$EXTERNAL_URL")
[ -n "$DB_DRIVER" ] && ARGS+=(--db-driver "$DB_DRIVER")
[ -n "$DB_DSN" ] && ARGS+=(--db-dsn "$DB_DSN")
[ -n "$DB_HOST" ] && ARGS+=(--db-host "$DB_HOST")
[ -n "$DB_PORT" ] && ARGS+=(--db-port "$DB_PORT")
[ -n "$DB_USER" ] && ARGS+=(--db-user "$DB_USER")
[ -n "$DB_PASSWORD" ] && ARGS+=(--db-password "$DB_PASSWORD")
[ -n "$DB_NAME" ] && ARGS+=(--db-name "$DB_NAME")
[ ${#EXTRA_ARGS[@]} -gt 0 ] && ARGS+=("${EXTRA_ARGS[@]}")

case "$ACTION" in
  install-service)
    exec "$BIN" service install server "${ARGS[@]}"
    ;;
  uninstall-service)
    exec "$BIN" service uninstall server
    ;;
  daemon)
    if is_running; then
      echo "[INFO] Easy-DevOps Server 已在运行中 (PID=$(cat "$PID_FILE"))"
      exit 0
    fi
    nohup "$BIN" server "${ARGS[@]}" >>"$LOG_FILE" 2>&1 </dev/null &
    pid=$!
    echo "$pid" >"$PID_FILE"
    sleep 0.5
    if ! kill -0 "$pid" 2>/dev/null; then
      echo "[ERROR] 启动失败，请查看日志: $LOG_FILE" >&2
      rm -f "$PID_FILE"
      exit 1
    fi
    echo "[OK] Easy-DevOps Server 已在后台启动 (PID=$pid)"
    echo "  监听地址: http://${HOST}:${PORT}"
    echo "  日志文件: $LOG_FILE"
    ;;
  *)
    echo "========================================================"
    echo "  Easy-DevOps 中控服务启动"
    echo "  程序: $BIN"
    echo "  监听: http://${HOST}:${PORT}"
    echo "  数据: $DATA_DIR"
    echo "========================================================"
    exec "$BIN" server "${ARGS[@]}"
    ;;
esac
