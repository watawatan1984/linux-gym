#!/usr/bin/env bash
# Print files into the job log as base64 chunks, so they can be read back
# from the log API where artifacts are not reachable:
#   LGFILE <path> <i>/<n> <base64>
set -euo pipefail
chunk=16000
for f in "$@"; do
  [ -f "$f" ] || continue
  data="$(base64 -w 0 "$f")"
  n=$(( (${#data} + chunk - 1) / chunk ))
  for ((i = 0; i < n; i++)); do
    printf 'LGFILE %s %d/%d %s\n' "$f" "$((i + 1))" "$n" "${data:i*chunk:chunk}"
  done
done
