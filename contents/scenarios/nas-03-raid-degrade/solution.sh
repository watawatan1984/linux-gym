#!/usr/bin/env bash
set -euo pipefail
mdadm --manage /dev/md0 --remove /dev/xvdb
mdadm --manage /dev/md0 --add /dev/xvdc
mdadm --wait /dev/md0 || true
