#!/usr/bin/env bash
# Adds the spare but leaves the failed disk in the array.
set -euo pipefail
mdadm --manage /dev/md0 --add /dev/xvdc
mdadm --wait /dev/md0 || true
