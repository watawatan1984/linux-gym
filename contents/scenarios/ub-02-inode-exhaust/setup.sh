#!/usr/bin/env bash
# ub-02: a session spool with a small inode budget, flooded with stale
# session files by "yesterday's traffic", and a broken, disabled cleanup job.
# All of it is rebuilt by enabled units at boot (reset = restore + boot).
set -euo pipefail
install -d -m 0755 /opt/dojo /var/spool/dojo-sessions
cat > /opt/dojo/web.py <<'PY'
import http.server, os, secrets, sys
SPOOL = "/var/spool/dojo-sessions"
class H(http.server.BaseHTTPRequestHandler):
    def log_message(self, *a):
        pass
    def do_GET(self):
        try:
            with open(os.path.join(SPOOL, "sess_" + secrets.token_hex(8)), "w") as f:
                f.write("user=demo\n")
        except OSError as e:
            print("cannot create session file:", e, file=sys.stderr, flush=True)
            self.send_response(500); self.end_headers(); self.wfile.write(b"error: cannot create session\n"); return
        self.send_response(200); self.end_headers(); self.wfile.write(b"session created\n")
http.server.ThreadingHTTPServer(("127.0.0.1", 8082), H).serve_forever()
PY
cat > /opt/dojo/replay-traffic.sh <<'SH'
#!/bin/sh
# Simulates the sessions left by yesterday's traffic (2 days old).
set -eu
cd /var/spool/dojo-sessions
i=0
while touch -d '2 days ago' "sess_old_$i" 2>/dev/null; do i=$((i+1)); done
SH
chmod 0755 /opt/dojo/replay-traffic.sh
cat > /etc/systemd/system/var-spool-dojo\\x2dsessions.mount <<'UNIT'
[Unit]
Description=Session spool for dojo-web
[Mount]
What=tmpfs
Where=/var/spool/dojo-sessions
Type=tmpfs
Options=size=64m,nr_inodes=2048,mode=0755
[Install]
WantedBy=local-fs.target
UNIT
cat > /etc/systemd/system/dojo-traffic.service <<'UNIT'
[Unit]
Description=Lab helper: sessions left by earlier traffic
Requires=var-spool-dojo\x2dsessions.mount
After=var-spool-dojo\x2dsessions.mount
Before=dojo-web.service
[Service]
Type=oneshot
ExecStart=/opt/dojo/replay-traffic.sh
[Install]
WantedBy=multi-user.target
UNIT
cat > /etc/systemd/system/dojo-web.service <<'UNIT'
[Unit]
Description=Dojo login API
Requires=var-spool-dojo\x2dsessions.mount
After=var-spool-dojo\x2dsessions.mount dojo-traffic.service
[Service]
ExecStart=/usr/bin/python3 /opt/dojo/web.py
ExecStartPost=/bin/sh -c 'for i in $(seq 100); do ss -Hltn "sport = :8082" | grep -q . && exit 0; sleep 0.1; done; exit 1'
Restart=on-failure
[Install]
WantedBy=multi-user.target
UNIT
cat > /etc/systemd/system/dojo-sess-clean.service <<'UNIT'
[Unit]
Description=Delete dojo-web sessions older than one day
[Service]
Type=oneshot
ExecStart=/usr/bin/find /var/spool/dojo-session -name sess_* -mmin +1440 -delete
UNIT
cat > /etc/systemd/system/dojo-sess-clean.timer <<'UNIT'
[Unit]
Description=Hourly cleanup of dojo-web sessions
[Timer]
OnCalendar=hourly
Persistent=true
[Install]
WantedBy=timers.target
UNIT
systemctl daemon-reload
systemctl enable --now 'var-spool-dojo\x2dsessions.mount'
systemctl enable dojo-traffic.service dojo-web.service
systemctl start dojo-traffic.service
systemctl start dojo-web.service
for _ in $(seq 30); do
  curl -s -o /dev/null --max-time 2 http://127.0.0.1:8082/ && break
  sleep 1
done
