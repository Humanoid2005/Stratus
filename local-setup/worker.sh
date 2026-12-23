#!/usr/bin/env bash
# Stops or starts one worker, for the failure demo (the local equivalent of docker stop/start worker2).
#   ./worker.sh stop 2
#   ./worker.sh start 2
source "$(dirname "${BASH_SOURCE[0]}")/common.sh"

action="${1:-}"
n="${2:-}"
[[ "$action" =~ ^(start|stop)$ && "$n" =~ ^[0-9]+$ ]] || die "usage: $0 start|stop <worker number>"

case "$action" in
  stop)
    if stop_process "worker$n"; then
      ok "worker$n stopped; the Coordinator marks it DEAD after ~10s and repair re-copies its chunks"
    else
      warn "worker$n was not running"
    fi
    ;;
  start)
    [[ -x "$BIN_DIR/worker" ]] || die "worker binary missing; run start_all.sh first"
    start_worker "$n"
    ok "worker$n re-registers; its chunks are reconciled and extra copies trimmed"
    ;;
esac
