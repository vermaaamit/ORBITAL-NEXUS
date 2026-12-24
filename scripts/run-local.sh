#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
mkdir -p "$ROOT/.pids" "$ROOT/logs" "$ROOT/data"

export DATA_DIR="$ROOT/data"
export STORE_MODE="${STORE_MODE:-embedded}"
export DATA_ORIGIN="${DATA_ORIGIN:-SIMULATED}"

start_svc() {
  local name="$1"
  local bin="$ROOT/.bin/${name}-server"
  if [[ -f "$ROOT/.pids/${name}.pid" ]] && kill -0 "$(cat "$ROOT/.pids/${name}.pid")" 2>/dev/null; then
    echo "[$name] already running (pid $(cat "$ROOT/.pids/${name}.pid"))"
    return
  fi
  nohup "$bin" >"$ROOT/logs/${name}.log" 2>&1 &
  echo $! >"$ROOT/.pids/${name}.pid"
  echo "[$name] started (pid $!)"
}

start_svc platform-core
start_svc network-domain
start_svc intelligence
start_svc operations
start_svc gateway

if [[ "${START_AI_ENGINE:-1}" == "1" ]] && command -v python3 >/dev/null 2>&1; then
  if [[ ! -f "$ROOT/.pids/ai-engine.pid" ]] || ! kill -0 "$(cat "$ROOT/.pids/ai-engine.pid")" 2>/dev/null; then
    nohup python3 "$ROOT/ai-engine/app.py" >"$ROOT/logs/ai-engine.log" 2>&1 &
    echo $! >"$ROOT/.pids/ai-engine.pid"
    echo "[ai-engine] started (pid $!)"
  fi
fi

sleep 1
echo "All services launched. Operator Console: http://localhost:8080/"
