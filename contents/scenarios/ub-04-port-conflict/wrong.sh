#!/usr/bin/env bash
# Plausible half-fix: stop the competing service for now, but leave it
# enabled, so the outage comes back at the next boot.
set -euo pipefail
systemctl stop legacy-proxy.service
systemctl reset-failed dojo-api.service || true
systemctl restart dojo-api.service
sleep 1
