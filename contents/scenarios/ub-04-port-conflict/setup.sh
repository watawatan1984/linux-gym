#!/usr/bin/env bash
set -euo pipefail
install -d /opt/dojo
cat > /opt/dojo/api.py <<'PY'
import http.server, socketserver
class H(http.server.BaseHTTPRequestHandler):
    def do_GET(self):
        self.send_response(200); self.end_headers(); self.wfile.write(b"dojo-api ok\n")
socketserver.TCPServer(("0.0.0.0", 8080), H).serve_forever()
PY
cat > /etc/systemd/system/legacy-proxy.service <<'UNIT'
[Unit]
Description=Legacy proxy (should have been removed)
[Service]
ExecStart=/usr/bin/python3 -m http.server 8080 --bind 0.0.0.0 --directory /var/empty
# (lab) report "started" only once the port is bound, so the outage is the
# same on every boot instead of depending on who wins the race.
ExecStartPost=/bin/sh -c 'for i in $(seq 100); do ss -Hltn "sport = :8080" | grep -q . && exit 0; sleep 0.1; done; exit 1'
Restart=always
[Install]
WantedBy=multi-user.target
UNIT
cat > /etc/systemd/system/dojo-api.service <<'UNIT'
[Unit]
Description=Dojo API
After=network.target legacy-proxy.service
StartLimitIntervalSec=60
StartLimitBurst=3
[Service]
ExecStart=/usr/bin/python3 /opt/dojo/api.py
Restart=on-failure
RestartSec=2
[Install]
WantedBy=multi-user.target
UNIT
install -d /var/empty
systemctl daemon-reload
systemctl enable --now legacy-proxy.service
sleep 1
systemctl enable dojo-api.service
systemctl start dojo-api.service || true
