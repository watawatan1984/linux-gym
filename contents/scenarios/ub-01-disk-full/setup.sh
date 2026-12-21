#!/usr/bin/env bash
# ub-01: a tmpfs log area (32 MiB) filled by a debug dump that the app keeps
# open. Everything is driven by enabled units, so a reboot (or a reset,
# which restores the snapshot and boots) recreates the same outage.
set -euo pipefail
install -d -m 0755 /etc/dojo /opt/dojo /var/log/dojo
printf '%s\n' '# dojo-app settings' 'LISTEN=127.0.0.1:8081' 'LOG_DIR=/var/log/dojo' 'LOG_LEVEL=debug' > /etc/dojo/app.env
cat > /opt/dojo/app.py <<'PY'
import http.server, os, sys, time
LOG_DIR = os.environ.get("LOG_DIR", "/var/log/dojo")
LEVEL = os.environ.get("LOG_LEVEL", "info")
host, port = os.environ.get("LISTEN", "127.0.0.1:8081").split(":")
debug_fh = None
if LEVEL == "debug":
    # A (misguided) debug mode that dumps the whole cache at start-up and
    # keeps the file open for more output.
    debug_fh = open(os.path.join(LOG_DIR, "debug.log"), "a")
    chunk = ("DEBUG cache-dump " + "x" * 1000 + "\n") * 1024
    try:
        while True:
            debug_fh.write(chunk)
            debug_fh.flush()
    except OSError as e:
        print("debug dump stopped:", e, file=sys.stderr, flush=True)
class H(http.server.BaseHTTPRequestHandler):
    def log_message(self, *a):
        pass
    def do_GET(self):
        try:
            with open(os.path.join(LOG_DIR, "access.log"), "a") as f:
                f.write("%s GET %s\n" % (time.strftime("%FT%T"), self.path) + "-" * 200 + "\n")
        except OSError as e:
            print("log write failed:", e, file=sys.stderr, flush=True)
            self.send_response(500); self.end_headers()
            self.wfile.write(b"error: cannot write access log\n"); return
        self.send_response(200); self.end_headers(); self.wfile.write(b"ok\n")
http.server.ThreadingHTTPServer((host, int(port)), H).serve_forever()
PY
cat > /etc/systemd/system/var-log-dojo.mount <<'UNIT'
[Unit]
Description=Log area for dojo-app (small dedicated volume)
[Mount]
What=tmpfs
Where=/var/log/dojo
Type=tmpfs
Options=size=32m,mode=0755
[Install]
WantedBy=local-fs.target
UNIT
cat > /etc/systemd/system/dojo-app.service <<'UNIT'
[Unit]
Description=Dojo internal web app
Requires=var-log-dojo.mount
After=var-log-dojo.mount
[Service]
EnvironmentFile=/etc/dojo/app.env
ExecStart=/usr/bin/python3 /opt/dojo/app.py
# Boot (and a reset, which reboots the instance) counts as finished only once
# the app listens, so verify never sees a half-started app. Waits only.
ExecStartPost=/bin/sh -c 'for i in $(seq 100); do ss -Hltn "sport = :8081" | grep -q . && exit 0; sleep 0.1; done; exit 0'
Restart=on-failure
[Install]
WantedBy=multi-user.target
UNIT
systemctl daemon-reload
systemctl enable --now var-log-dojo.mount
systemctl enable --now dojo-app.service
for _ in $(seq 30); do
  curl -s -o /dev/null --max-time 2 http://127.0.0.1:8081/health && break
  sleep 1
done
