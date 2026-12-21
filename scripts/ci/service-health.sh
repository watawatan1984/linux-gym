#!/usr/bin/env bash
# Leak check for the installed service, from its own /metrics endpoint:
#   service-health.sh baseline   record goroutines / open fds now
#   service-health.sh check      after a soak: no active sessions, no
#                                containers left, goroutines and fds back
#                                near the baseline
set -euo pipefail
URL=${LINUXGYM_METRICS_URL:-http://127.0.0.1:9464/metrics}
STATE=${RUNNER_TEMP:-/tmp}/linuxgym-health
metric() { curl -fsS "$URL" | awk -v m="$1" '$1 == m { print int($2) }'; }
case "${1:-}" in
  baseline)
    g=$(metric go_goroutines); f=$(metric process_open_fds)
    echo "$g $f" > "$STATE"
    echo "baseline: goroutines=$g open_fds=$f"
    ;;
  check)
    read -r g0 f0 < "$STATE"
    # Ended sessions are torn down asynchronously; give it a moment.
    for _ in $(seq 30); do
      left="$(docker ps -aq --filter label=io.linuxgym.app=linuxgym)"
      [ -z "$left" ] && break
      sleep 2
    done
    [ -z "$left" ] || { docker ps -a --filter label=io.linuxgym.app=linuxgym; echo "sandbox containers left behind" >&2; exit 1; }
    g=$(metric go_goroutines); f=$(metric process_open_fds)
    echo "after soak: goroutines=$g (baseline $g0) open_fds=$f (baseline $f0)"
    [ "$g" -le $((g0 + 15)) ] || { echo "goroutines grew from $g0 to $g" >&2; exit 1; }
    [ "$f" -le $((f0 + 15)) ] || { echo "open file descriptors grew from $f0 to $f" >&2; exit 1; }
    echo "no leaks"
    ;;
  *) echo "usage: $0 baseline|check" >&2; exit 2 ;;
esac
