#!/usr/bin/env bash
# ub-05: internal DNS (dnsmasq on 127.0.0.53) and an intranet site (nginx on
# 127.0.10.10). Two faults: resolv.conf points at a retired DNS server, and
# a "hardening" change removed ufw's loopback allowance, so the default
# deny-incoming policy now drops local HTTP. Everything is persistent
# (files + enabled units), so a reboot or reset reproduces it.
set -euo pipefail
cat > /etc/systemd/system/dojo-dns.service <<'UNIT'
[Unit]
Description=Internal DNS for dojo.lan (dnsmasq)
After=network.target
[Service]
ExecStart=/usr/sbin/dnsmasq --keep-in-foreground --no-resolv --no-hosts --bind-interfaces \
  --listen-address=127.0.0.53 --port=53 --user=nobody --group=nogroup --pid-file= \
  --address=/intranet.dojo.lan/127.0.10.10 --address=/portal.dojo.lan/127.0.10.11
Restart=on-failure
[Install]
WantedBy=multi-user.target
UNIT
rm -f /etc/nginx/sites-enabled/default
cat > /etc/nginx/sites-available/intranet <<'CONF'
server {
    listen 127.0.10.10:80;
    server_name intranet.dojo.lan;
    location / { default_type text/plain; return 200 "dojo intranet: welcome\n"; }
}
CONF
ln -sf /etc/nginx/sites-available/intranet /etc/nginx/sites-enabled/intranet
nginx -t
printf '%s\n' '# DNS server (updated 2024-04)' 'nameserver 127.0.0.99' 'search dojo.lan' > /etc/resolv.conf
# ufw: default deny incoming, DNS and SSH allowed; the loopback ACCEPT lines
# were deleted from before.rules by last week's "hardening".
sed -i -e '/-A ufw-before-input -i lo -j ACCEPT/d' -e '/-A ufw-before-output -o lo -j ACCEPT/d' /etc/ufw/before.rules
sed -i -e '/-A ufw6-before-input -i lo -j ACCEPT/d' -e '/-A ufw6-before-output -o lo -j ACCEPT/d' /etc/ufw/before6.rules
ufw --force reset >/dev/null 2>&1 || true
sed -i -e '/-A ufw-before-input -i lo -j ACCEPT/d' -e '/-A ufw-before-output -o lo -j ACCEPT/d' /etc/ufw/before.rules
sed -i -e '/-A ufw6-before-input -i lo -j ACCEPT/d' -e '/-A ufw6-before-output -o lo -j ACCEPT/d' /etc/ufw/before6.rules
ufw default deny incoming
ufw default allow outgoing
ufw allow 22/tcp
ufw allow 53
ufw --force enable
systemctl daemon-reload
systemctl enable --now dojo-dns.service nginx.service ufw.service
