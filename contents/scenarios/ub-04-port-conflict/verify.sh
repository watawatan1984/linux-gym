#!/usr/bin/env bash
set -euo pipefail
if ! systemctl is-active --quiet dojo-api.service; then echo "dojo-api.service が起動していません。"; exit 1; fi
owner=$(ss -Htlnp 'sport = :8080' | grep -o 'pid=[0-9]*' | head -n1 | cut -d= -f2 || true)
if [ -z "$owner" ] || [ "$(systemctl show -p MainPID --value dojo-api.service)" != "$owner" ]; then
  echo "8080 番を dojo-api が待ち受けていません。"; exit 1
fi
if systemctl is-enabled --quiet legacy-proxy.service 2>/dev/null; then
  echo "legacy-proxy.service が自動起動のままです（再起動で再発します）。"; exit 1
fi
echo "OK: dojo-api が 8080 で稼働し、競合サービスの自動起動も解除されています。"
