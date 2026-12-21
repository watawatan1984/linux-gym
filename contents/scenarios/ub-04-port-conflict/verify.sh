#!/usr/bin/env bash
set -euo pipefail
# While the service is in its restart loop it flips between "activating"
# and a short-lived "active": judge the outcome (who serves port 8080), so
# the message does not depend on the moment verify runs.
owner=$(ss -Htlnp 'sport = :8080' | grep -o 'pid=[0-9]*' | head -n1 | cut -d= -f2 || true)
if ! systemctl is-active --quiet dojo-api.service || [ -z "$owner" ] || [ "$(systemctl show -p MainPID --value dojo-api.service)" != "$owner" ]; then
  echo "dojo-api.service が 8080 番で動いていません（起動しても停止を繰り返しています）。"; exit 1
fi
if systemctl is-enabled --quiet legacy-proxy.service 2>/dev/null; then
  echo "legacy-proxy.service が自動起動のままです（再起動で再発します）。"; exit 1
fi
echo "OK: dojo-api が 8080 で稼働し、競合サービスの自動起動も解除されています。"
