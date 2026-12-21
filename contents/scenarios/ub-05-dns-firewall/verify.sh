#!/usr/bin/env bash
set -euo pipefail
ng() { echo "$*"; exit 1; }
st=$(ufw status verbose 2>/dev/null || true)
grep -q '^Status: active' <<<"$st" || ng "ufw が無効になっています。ファイアウォールは有効のまま直してください。"
grep -q 'deny (incoming)' <<<"$st" || ng "受信の既定ポリシーが deny ではなくなっています。必要なポートだけを許可してください。"
if grep -Eq '(^|[[:space:]])intranet\.dojo\.lan([[:space:]]|$)' /etc/hosts; then
  ng "/etc/hosts に intranet.dojo.lan が書かれています。DNS で引けるように直してください。"
fi
systemctl is-active --quiet dojo-dns.service || ng "社内 DNS（dojo-dns.service）が止まっています。"
ans=$(getent hosts intranet.dojo.lan | awk '{print $1}' | head -n1 || true)
[ "$ans" = "127.0.10.10" ] || ng "intranet.dojo.lan の名前解決ができていません（getent hosts の結果: ${ans:-なし}）。"
body=$(curl -s --max-time 5 http://intranet.dojo.lan/ || true)
[ "$body" = "dojo intranet: welcome" ] || ng "名前は引けましたが、http://intranet.dojo.lan/ にまだつながりません。"
echo "OK: DNS で名前を引き、ファイアウォールを有効にしたまま社内サイトにつながりました。"
