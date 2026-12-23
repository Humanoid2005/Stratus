#!/usr/bin/env bash
# Shows which local services are running.
source "$(dirname "${BASH_SOURCE[0]}")/common.sh"

row() { printf '  %-16s %-9s %s\n' "$1" "$2" "$3"; }

printf '  %-16s %-9s %s\n' SERVICE STATUS ADDRESS
if [[ "$(docker inspect -f '{{.State.Running}}' "$DB_CONTAINER" 2>/dev/null)" == "true" ]]; then
  row postgres running "localhost:$DB_PORT"
else
  row postgres stopped "-"
fi

show() {
  if is_running "$1"; then row "$1" running "$2"; else row "$1" stopped "-"; fi
}
show coordinator "http://localhost:$COORDINATOR_PORT"
for n in $(seq 1 "$WORKER_COUNT"); do show "worker$n" "http://localhost:$(worker_port "$n")"; done
show request-service "http://localhost:$REQUEST_PORT/api/v1"
show client "http://localhost:$CLIENT_PORT"
echo
echo "  Logs: $LOG_DIR"
