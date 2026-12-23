#!/usr/bin/env bash
# Stops everything started by start_all.sh.
#   ./close_all.sh            stop all processes and the database container (data is kept)
#   ./close_all.sh --keep-db  leave the database container running
#   ./close_all.sh --purge    also delete the database, worker data and logs (fresh start next time)
source "$(dirname "${BASH_SOURCE[0]}")/common.sh"

KEEP_DB=false
PURGE=false
for arg in "$@"; do
  case "$arg" in
    --keep-db) KEEP_DB=true ;;
    --purge) PURGE=true ;;
    *) die "unknown option: $arg (use --keep-db or --purge)" ;;
  esac
done

log "Stopping services"
names=(client request-service)
for n in $(seq "$WORKER_COUNT" -1 1); do names+=("worker$n"); done
names+=(coordinator)
for name in "${names[@]}"; do
  if stop_process "$name"; then ok "stopped $name"; else warn "$name was not running"; fi
done

if [[ "$KEEP_DB" == false ]] && docker inspect "$DB_CONTAINER" >/dev/null 2>&1; then
  log "PostgreSQL"
  docker stop "$DB_CONTAINER" >/dev/null 2>&1 || true
  ok "stopped container $DB_CONTAINER"
fi

if [[ "$PURGE" == true ]]; then
  log "Purging data"
  docker rm -f "$DB_CONTAINER" >/dev/null 2>&1 && ok "removed container $DB_CONTAINER" || true
  docker volume rm "$DB_VOLUME" >/dev/null 2>&1 && ok "removed volume $DB_VOLUME" || true
  rm -rf "$DATA_DIR" "$LOG_DIR"
  ok "removed worker data and logs in $RUN_DIR"
fi

log "Done"
