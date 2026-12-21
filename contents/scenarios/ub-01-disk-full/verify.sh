#!/usr/bin/env bash
set -euo pipefail
ng() { echo "$*"; exit 1; }
findmnt -n -t tmpfs /var/log/dojo >/dev/null || ng "/var/log/dojo のマウントが外れています（ログ領域はそのまま使ってください）。"
systemctl is-active --quiet dojo-app.service || ng "dojo-app.service が起動していません。"
body=$(curl -s --max-time 5 http://127.0.0.1:8081/health || true)
[ "$body" = "ok" ] || ng "/health がまだ ok を返しません（返答: ${body:-なし}）。"
use=$(df --output=pcent /var/log/dojo | tail -n1 | tr -dc '0-9')
if [ "${use:-100}" -ge 50 ]; then
  if lsof +L1 2>/dev/null | grep -q '/var/log/dojo'; then
    ng "/var/log/dojo の使用率が ${use}% です。削除済みでもプロセスが開いたままのファイルがあります（lsof +L1）。"
  fi
  ng "/var/log/dojo の使用率が ${use}% です。何が容量を使っているか du で確認しましょう。"
fi
level=$(sed -n 's/^LOG_LEVEL=//p' /etc/dojo/app.env | tail -n1)
[ "$level" != "debug" ] || ng "LOG_LEVEL=debug のままです。再起動するとまた容量を食いつぶします。"
[ -n "$level" ] || ng "/etc/dojo/app.env の LOG_LEVEL が見つかりません。"
systemctl is-enabled --quiet dojo-app.service || ng "dojo-app.service が自動起動しない設定になっています。"
echo "OK: /health は ok、ログ領域の使用率は ${use}%、LOG_LEVEL=${level} で再発しない状態です。"
