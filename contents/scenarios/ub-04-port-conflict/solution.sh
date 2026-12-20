#!/usr/bin/env bash
set -euo pipefail
systemctl disable --now legacy-proxy.service
systemctl reset-failed dojo-api.service || true
systemctl restart dojo-api.service
sleep 1
