#!/usr/bin/env bash
set -euo pipefail
sed -i 's/^LOG_LEVEL=debug$/LOG_LEVEL=info/' /etc/dojo/app.env
systemctl stop dojo-app.service
rm -f /var/log/dojo/debug.log
systemctl start dojo-app.service
for _ in $(seq 20); do curl -s -o /dev/null --max-time 2 http://127.0.0.1:8081/health && break; sleep 1; done
