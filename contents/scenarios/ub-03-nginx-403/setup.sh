#!/usr/bin/env bash
# ub-03: content deployed with a restrictive umask (root-only), so nginx
# (www-data) gets 403. Files live on the root filesystem, so the snapshot
# keeps the broken state.
set -euo pipefail
rm -f /etc/nginx/sites-enabled/default
cat > /etc/nginx/sites-available/portal <<'CONF'
server {
    listen 127.0.0.1:80 default_server;
    server_name portal.dojo.lan;
    root /srv/www/portal;
    index index.html;
    location / { try_files $uri $uri/ =404; }
}
CONF
ln -sf /etc/nginx/sites-available/portal /etc/nginx/sites-enabled/portal
install -d -m 0755 /srv/www
(
  umask 077
  mkdir -p /srv/www/portal/assets
  cat > /srv/www/portal/index.html <<'HTML'
<!doctype html><html><head><meta charset="utf-8"><title>Dojo Portal</title>
<link rel="stylesheet" href="/assets/style.css"></head>
<body><h1>Dojo Portal</h1><p>社内ポータルへようこそ。</p></body></html>
HTML
  printf 'body { font-family: sans-serif; }\n' > /srv/www/portal/assets/style.css
)
chmod 0700 /srv/www/portal /srv/www/portal/assets
chmod 0600 /srv/www/portal/index.html /srv/www/portal/assets/style.css
nginx -t
systemctl enable --now nginx.service
