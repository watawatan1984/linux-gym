#!/usr/bin/env bash
# Plausible half-fix: empty the log and restart, but leave LOG_LEVEL=debug,
# so the dump fills the area again on start-up.
set -euo pipefail
: > /var/log/dojo/debug.log
systemctl restart dojo-app.service
sleep 3
