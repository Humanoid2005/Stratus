#!/usr/bin/env bash
# Shared settings and helpers for the local-setup scripts. Not meant to be run directly.
set -euo pipefail

SETUP_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT_DIR="$(dirname "$SETUP_DIR")"
RUN_DIR="$SETUP_DIR/.run"
LOG_DIR="$RUN_DIR/logs"
PID_DIR="$RUN_DIR/pids"
BIN_DIR="$RUN_DIR/bin"
DATA_DIR="$RUN_DIR/data"

# Shared settings come from the repository's .env (template: .env.example), the same file Docker
# Compose reads. Variables already set in the shell win. Everything is exported, so the services
# started below also get the timing settings (HEARTBEAT_TIMEOUT_MS, ...).
if [[ -f "$ROOT_DIR/.env" ]]; then
  while IFS='=' read -r key value; do
    [[ "$key" =~ ^[A-Z_][A-Z0-9_]*$ && -z "${!key+set}" ]] && export "$key=$value"
  done < "$ROOT_DIR/.env"
else
  printf '\033[1;33m  !\033[0m no .env found; using development defaults (cp .env.example .env)\n'
fi

INTERNAL_TOKEN="${INTERNAL_TOKEN:-local-dev-token}"
ADMIN_USERNAME="${ADMIN_USERNAME:-admin}"
ADMIN_PASSWORD="${ADMIN_PASSWORD:-admin-password}"
POSTGRES_USER="${POSTGRES_USER:-cloudstore}"
POSTGRES_PASSWORD="${POSTGRES_PASSWORD:-cloudstore}"
POSTGRES_DB="${POSTGRES_DB:-cloudstore}"
# Local-only settings (Docker Compose uses its own containers, volumes and ports).
DB_CONTAINER="${DB_CONTAINER:-cloudstore-db}"
DB_VOLUME="${DB_VOLUME:-cloudstore-db-data}"
DB_PORT="${DB_PORT:-5432}"
COORDINATOR_PORT="${COORDINATOR_PORT:-8081}"
REQUEST_PORT="${REQUEST_PORT:-8080}"
CLIENT_PORT="${CLIENT_PORT:-5173}"
WORKER_COUNT="${WORKER_COUNT:-4}"
WORKER_BASE_PORT="${WORKER_BASE_PORT:-9000}" # worker N listens on WORKER_BASE_PORT + N

mkdir -p "$LOG_DIR" "$PID_DIR" "$BIN_DIR" "$DATA_DIR"

# Set when start_all keeps a service that was already running (it may be running older code).
KEPT_RUNNING=""

log() { printf '\033[1;34m==>\033[0m %s\n' "$*"; }
ok() { printf '\033[1;32m  ✓\033[0m %s\n' "$*"; }
warn() { printf '\033[1;33m  !\033[0m %s\n' "$*"; }
die() { printf '\033[1;31m  ✗\033[0m %s\n' "$*" >&2; exit 1; }

require() {
  for cmd in "$@"; do
    command -v "$cmd" >/dev/null 2>&1 || die "'$cmd' is required but not installed"
  done
}

worker_port() { echo $((WORKER_BASE_PORT + $1)); }

pid_of() { cat "$PID_DIR/$1.pid" 2>/dev/null || true; }

is_running() {
  local pid
  pid="$(pid_of "$1")"
  [[ -n "$pid" ]] && kill -0 "$pid" 2>/dev/null
}

port_in_use() {
  if command -v ss >/dev/null 2>&1; then
    ss -ltn "sport = :$1" | grep -q LISTEN
  else
    lsof -iTCP:"$1" -sTCP:LISTEN >/dev/null 2>&1
  fi
}

# start_process NAME WORKDIR COMMAND... — runs in the background in its own process group,
# so close_all can stop it together with any child processes (e.g. npm → vite).
# The process writes its own PID after setsid (setsid may fork, so $! would be the wrong PID).
start_process() {
  local name="$1" workdir="$2"
  shift 2
  local pidfile="$PID_DIR/$name.pid" launcher=()
  rm -f "$pidfile"
  command -v setsid >/dev/null 2>&1 && launcher=(setsid)
  # Only the service itself is backgrounded (not "cd && ..."), so no wrapper shell stays behind.
  (
    cd "$workdir" || exit 1
    nohup "${launcher[@]}" bash -c 'echo $$ > "$0"; exec "$@"' "$pidfile" "$@" >"$LOG_DIR/$name.log" 2>&1 </dev/null &
  )
  for _ in $(seq 1 50); do
    [[ -s "$pidfile" ]] && return 0
    sleep 0.1
  done
  die "$name did not start; see $LOG_DIR/$name.log"
}

# True while the process or anything in its process group is alive.
group_alive() { kill -0 -- "-$1" 2>/dev/null || kill -0 "$1" 2>/dev/null; }

# stop_process NAME — SIGTERM the whole process group, then SIGKILL whatever is left after 10 seconds.
stop_process() {
  local name="$1" pid
  pid="$(pid_of "$name")"
  if [[ -z "$pid" ]] || ! group_alive "$pid"; then
    rm -f "$PID_DIR/$name.pid"
    return 1
  fi
  kill -TERM -- "-$pid" 2>/dev/null || { pkill -TERM -P "$pid" 2>/dev/null || true; kill -TERM "$pid" 2>/dev/null || true; }
  for _ in $(seq 1 20); do
    group_alive "$pid" || break
    sleep 0.5
  done
  kill -KILL -- "-$pid" 2>/dev/null || { pkill -KILL -P "$pid" 2>/dev/null || true; kill -KILL "$pid" 2>/dev/null || true; }
  rm -f "$PID_DIR/$name.pid"
}

# wait_for_http NAME URL TIMEOUT_SECONDS — any HTTP response counts as "up".
wait_for_http() {
  local name="$1" url="$2" timeout="$3"
  for _ in $(seq 1 "$timeout"); do
    if curl -s -o /dev/null --max-time 2 "$url"; then
      return 0
    fi
    is_running "$name" || die "$name exited during startup; see $LOG_DIR/$name.log"
    sleep 1
  done
  die "$name did not answer on $url within ${timeout}s; see $LOG_DIR/$name.log"
}

start_worker() {
  local n="$1" name="worker$1" port
  port="$(worker_port "$1")"
  if is_running "$name"; then
    ok "$name already running on :$port"
    KEPT_RUNNING+=" $name"
    return
  fi
  port_in_use "$port" && die "port $port (for $name) is already in use"
  mkdir -p "$DATA_DIR/$name"
  start_process "$name" "$ROOT_DIR/worker-node" env \
    WORKER_ID="$name" PORT="$port" WORKER_ADDRESS="http://localhost:$port" \
    WORKER_DATA_DIR="$DATA_DIR/$name" COORDINATOR_URL="http://localhost:$COORDINATOR_PORT" \
    INTERNAL_TOKEN="$INTERNAL_TOKEN" "$BIN_DIR/worker"
  wait_for_http "$name" "http://localhost:$port/health" 20
  ok "$name running on :$port (data: $DATA_DIR/$name)"
}
