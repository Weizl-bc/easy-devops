#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT_DIR="$(cd "$SCRIPT_DIR/.." && pwd)"
STATE_DIR="$SCRIPT_DIR/.agent-state"
PID_FILE="$STATE_DIR/agent.pid"
LOG_FILE="$STATE_DIR/agent.log"

SERVER="${EASY_DEVOPS_SERVER:-}"
TOKEN="${EASY_DEVOPS_TOKEN:-}"
NODE_NAME="${EASY_DEVOPS_NODE_NAME:-}"
WORK_DIR="${EASY_DEVOPS_WORK_DIR:-}"
ACTION="foreground"

find_bin() {
  local os arch
  os="$(uname -s | tr '[:upper:]' '[:lower:]')"
  arch="$(uname -m)"
  case "$arch" in
    x86_64|amd64) arch="amd64" ;;
    aarch64|arm64) arch="arm64" ;;
  esac
  for c in \
    "$SCRIPT_DIR/easy-devops-agent" \
    "$ROOT_DIR/easy-devops-agent" \
    "$ROOT_DIR/bin/easy-devops-agent" \
    "$ROOT_DIR/bin/easy-devops-agent-${os}-${arch}"; do
    if [ -x "$c" ]; then
      echo "agent:$c"
      return 0
    fi
  done
  for c in \
    "$SCRIPT_DIR/easy-devops" \
    "$ROOT_DIR/easy-devops" \
    "$ROOT_DIR/bin/easy-devops" \
    "$ROOT_DIR/bin/easy-devops-${os}-${arch}"; do
    if [ -x "$c" ]; then
      echo "main:$c"
      return 0
    fi
  done
  return 1
}

is_running() {
  [ -f "$PID_FILE" ] || return 1
  local pid
  pid="$(cat "$PID_FILE" 2>/dev/null || true)"
  [ -n "$pid" ] && kill -0 "$pid" 2>/dev/null
}

while [ $# -gt 0 ]; do
  case "$1" in
    -d|--daemon) ACTION="daemon"; shift ;;
    stop|status|install-service|uninstall-service) ACTION="$1"; shift ;;
    --server) SERVER="$2"; shift 2 ;;
    --token) TOKEN="$2"; shift 2 ;;
    --name) NODE_NAME="$2"; shift 2 ;;
    --work-dir) WORK_DIR="$2"; shift 2 ;;
    *) shift ;;
  esac
done

case "$ACTION" in
  status)
    if is_running; then
      echo "[RUNNING] Easy-DevOps Agent 正在运行 (PID=$(cat "$PID_FILE"))"
      exit 0
    fi
    echo "[STOPPED] Easy-DevOps Agent 未运行"
    exit 1
    ;;
  stop)
    if is_running; then
      pid="$(cat "$PID_FILE")"
      kill "$pid" 2>/dev/null || true
      rm -f "$PID_FILE"
      echo "[OK] 已停止 Easy-DevOps Agent (PID=$pid)"
    else
      rm -f "$PID_FILE"
      echo "[INFO] 未检测到运行中的 Easy-DevOps Agent"
    fi
    exit 0
    ;;
esac

FOUND="$(find_bin || true)"
if [ -z "$FOUND" ]; then
  echo "[ERROR] 未找到 easy-devops-agent 或 easy-devops 可执行文件。" >&2
  exit 1
fi
MODE="${FOUND%%:*}"
BIN="${FOUND#*:}"

if [ "$ACTION" = "uninstall-service" ]; then
  if [ "$MODE" = "main" ]; then
    exec "$BIN" service uninstall agent
  else
    exec "$BIN" service uninstall
  fi
fi

if [ -z "$SERVER" ] || [ -z "$TOKEN" ]; then
  echo "用法: ./scripts/start-agent.sh --server http://10.0.0.10:8080 --token agt_xxxxxx [-d|install-service]" >&2
  exit 1
fi

ARGS=(--server "$SERVER" --token "$TOKEN")
[ -n "$NODE_NAME" ] && ARGS+=(--name "$NODE_NAME")
[ -n "$WORK_DIR" ] && ARGS+=(--work-dir "$WORK_DIR")

case "$ACTION" in
  install-service)
    if [ "$MODE" = "main" ]; then
      exec "$BIN" service install agent "${ARGS[@]}"
    else
      exec "$BIN" service install "${ARGS[@]}"
    fi
    ;;
  daemon)
    mkdir -p "$STATE_DIR"
    if is_running; then
      echo "[INFO] Easy-DevOps Agent 已在运行中 (PID=$(cat "$PID_FILE"))"
      exit 0
    fi
    if [ "$MODE" = "main" ]; then
      nohup "$BIN" agent "${ARGS[@]}" >>"$LOG_FILE" 2>&1 </dev/null &
    else
      nohup "$BIN" "${ARGS[@]}" >>"$LOG_FILE" 2>&1 </dev/null &
    fi
    pid=$!
    echo "$pid" >"$PID_FILE"
    echo "[OK] Easy-DevOps Agent 已在后台启动 (PID=$pid, 日志: $LOG_FILE)"
    ;;
  *)
    if [ "$MODE" = "main" ]; then
      exec "$BIN" agent "${ARGS[@]}"
    else
      exec "$BIN" "${ARGS[@]}"
    fi
    ;;
esac
