#!/usr/bin/env bash
set -euo pipefail
mdadm --manage /dev/md0 --remove /dev/xvdb
mdadm --manage /dev/md0 --add /dev/xvdc
# Wait for the rebuild to finish (a learner watches /proc/mdstat).
mdadm --wait /dev/md0 || true
for _ in $(seq 120); do
  mdadm --detail /dev/md0 | grep -Eq 'State : (clean|active)[[:space:]]*$' && break
  sleep 1
done
