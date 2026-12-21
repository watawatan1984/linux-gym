#!/usr/bin/env bash
set -euo pipefail
ng() { echo "$*"; exit 1; }
systemctl is-active --quiet nginx.service || ng "nginx が起動していません。"
nginx -t >/dev/null 2>&1 || ng "nginx の設定が壊れています（sudo nginx -t）。"
code=$(curl -s -o /tmp/.portal.$$ -w '%{http_code}' --max-time 5 http://127.0.0.1/ || true)
found=0; grep -q 'Dojo Portal' /tmp/.portal.$$ 2>/dev/null || found=1
rm -f /tmp/.portal.$$
if [ "$code" != 200 ] || [ "$found" != 0 ]; then ng "トップページがまだ表示されません（HTTP ${code:-なし}）。"; fi
css=$(curl -s -o /dev/null -w '%{http_code}' --max-time 5 http://127.0.0.1/assets/style.css || true)
[ "$css" = 200 ] || ng "/assets/style.css がまだ取得できません（HTTP ${css:-なし}）。"
ww=$(find /srv/www/portal -perm -0002 | head -n3)
[ -z "$ww" ] || ng "誰でも書き込める状態のものがあります（例: $(echo "$ww" | head -n1)）。改ざんされないよう、書き込みは所有者だけにしてください。"
echo "OK: ポータルが表示され、権限も最小限（誰でも書き込める状態ではない）です。"
