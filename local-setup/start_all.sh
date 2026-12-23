#!/usr/bin/env bash
# Builds and starts the whole system locally:
# PostgreSQL (Docker) → coordinator → 4 workers → request service → UI.
# Safe to run again: anything already running is left alone.
source "$(dirname "${BASH_SOURCE[0]}")/common.sh"

require docker go java mvn npm curl

start_database() {
  log "PostgreSQL"
  if [[ "$(docker inspect -f '{{.State.Running}}' "$DB_CONTAINER" 2>/dev/null)" == "true" ]]; then
    ok "container $DB_CONTAINER already running"
  elif docker inspect "$DB_CONTAINER" >/dev/null 2>&1; then
    docker start "$DB_CONTAINER" >/dev/null
    ok "started existing container $DB_CONTAINER"
  else
    port_in_use "$DB_PORT" && die "port $DB_PORT is in use; set DB_PORT to another port"
    docker run -d --name "$DB_CONTAINER" -p "$DB_PORT:5432" -v "$DB_VOLUME:/var/lib/postgresql/data" \
      -e POSTGRES_USER="$POSTGRES_USER" -e POSTGRES_PASSWORD="$POSTGRES_PASSWORD" -e POSTGRES_DB="$POSTGRES_DB" \
      postgres:17-alpine >/dev/null
    ok "created container $DB_CONTAINER on :$DB_PORT (volume $DB_VOLUME)"
  fi
  for _ in $(seq 1 30); do
    if docker exec "$DB_CONTAINER" pg_isready -U "$POSTGRES_USER" >/dev/null 2>&1; then
      # The password is fixed when the volume is first created; keep it in step with .env.
      docker exec "$DB_CONTAINER" psql -q -U "$POSTGRES_USER" -d "$POSTGRES_DB" \
        -c "ALTER USER \"$POSTGRES_USER\" PASSWORD '$POSTGRES_PASSWORD'" >/dev/null
      ok "database ready"
      return
    fi
    sleep 1
  done
  die "PostgreSQL did not become ready"
}

build_all() {
  log "Building"
  (cd "$ROOT_DIR/coordinator" && go build -o "$BIN_DIR/coordinator" ./cmd/coordinator) || die "coordinator build failed"
  ok "coordinator"
  (cd "$ROOT_DIR/worker-node" && go build -o "$BIN_DIR/worker" ./cmd/worker) || die "worker build failed"
  ok "worker"

  local jar
  jar="$(ls "$ROOT_DIR"/request-service/target/cloudstore-*.jar 2>/dev/null | head -1 || true)"
  if [[ -z "$jar" || -n "$(find "$ROOT_DIR/request-service/src" "$ROOT_DIR/request-service/pom.xml" -newer "$jar" -print -quit)" ]]; then
    (cd "$ROOT_DIR/request-service" && mvn -q -B package -DskipTests >"$LOG_DIR/request-service-build.log" 2>&1) \
      || die "request service build failed; see $LOG_DIR/request-service-build.log"
    [[ -n "$(find "$ROOT_DIR"/request-service/target -name 'cloudstore-*.jar' -newer "$ROOT_DIR/request-service/pom.xml")" ]] \
      || die "request service jar was not rebuilt; see $LOG_DIR/request-service-build.log"
    ok "request service (rebuilt)"
  else
    ok "request service (up to date)"
  fi

  if [[ ! -d "$ROOT_DIR/client/node_modules" || "$ROOT_DIR/client/package-lock.json" -nt "$ROOT_DIR/client/node_modules/.package-lock.json" ]]; then
    (cd "$ROOT_DIR/client" && npm install --silent >"$LOG_DIR/client-install.log" 2>&1) \
      || die "npm install failed; see $LOG_DIR/client-install.log"
    ok "client dependencies installed"
  else
    ok "client dependencies (up to date)"
  fi
}

start_coordinator() {
  log "Coordinator"
  if is_running coordinator; then ok "already running on :$COORDINATOR_PORT"; KEPT_RUNNING+=" coordinator"; return; fi
  port_in_use "$COORDINATOR_PORT" && die "port $COORDINATOR_PORT is already in use"
  start_process coordinator "$ROOT_DIR/coordinator" env \
    PORT="$COORDINATOR_PORT" INTERNAL_TOKEN="$INTERNAL_TOKEN" \
    DB_URL="postgres://$POSTGRES_USER:$POSTGRES_PASSWORD@localhost:$DB_PORT/$POSTGRES_DB" \
    ADMIN_USERNAME="$ADMIN_USERNAME" ADMIN_PASSWORD="$ADMIN_PASSWORD" \
    "$BIN_DIR/coordinator"
  wait_for_http coordinator "http://localhost:$COORDINATOR_PORT/health" 60
  ok "running on :$COORDINATOR_PORT"
}

start_request_service() {
  log "Request service"
  if is_running request-service; then ok "already running on :$REQUEST_PORT"; KEPT_RUNNING+=" request-service"; return; fi
  port_in_use "$REQUEST_PORT" && die "port $REQUEST_PORT is already in use"
  local jar
  jar="$(ls "$ROOT_DIR"/request-service/target/cloudstore-*.jar | head -1)"
  start_process request-service "$ROOT_DIR/request-service" env \
    SERVER_PORT="$REQUEST_PORT" COORDINATOR_URL="http://localhost:$COORDINATOR_PORT" \
    INTERNAL_TOKEN="$INTERNAL_TOKEN" java -jar "$jar"
  wait_for_http request-service "http://localhost:$REQUEST_PORT/health" 90
  ok "running on :$REQUEST_PORT"
}

start_client() {
  log "UI"
  if is_running client; then ok "already running on :$CLIENT_PORT"; KEPT_RUNNING+=" client"; return; fi
  port_in_use "$CLIENT_PORT" && die "port $CLIENT_PORT is already in use"
  start_process client "$ROOT_DIR/client" env VITE_API_TARGET="http://localhost:$REQUEST_PORT" \
    npm run dev -- --port "$CLIENT_PORT" --strictPort
  wait_for_http client "http://localhost:$CLIENT_PORT" 60
  ok "running on :$CLIENT_PORT"
}

start_database
build_all
start_coordinator
log "Workers"
for n in $(seq 1 "$WORKER_COUNT"); do start_worker "$n"; done
start_request_service
start_client

cat <<EOF

$(printf '\033[1;32m')Everything is running.$(printf '\033[0m')

  UI               http://localhost:$CLIENT_PORT
  API              http://localhost:$REQUEST_PORT/api/v1
  Admin login      $ADMIN_USERNAME / $ADMIN_PASSWORD

  Logs             $LOG_DIR
  Status           ./local-setup/status.sh
  Failure demo     ./local-setup/worker.sh stop 2   then   ./local-setup/worker.sh start 2
  Stop everything  ./local-setup/close_all.sh
EOF

if [[ -n "$KEPT_RUNNING" ]]; then
  echo
  warn "Left running from before:$KEPT_RUNNING"
  warn "They keep their old code. After code changes run: ./local-setup/close_all.sh --keep-db && ./local-setup/start_all.sh"
fi
