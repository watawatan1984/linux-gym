#!/usr/bin/env bash
set -euo pipefail
ng() { echo "$*"; exit 1; }
S=/var/spool/dojo-sessions
findmnt -n "$S" >/dev/null || ng "$S のマウントが外れています（セッション領域はそのまま使ってください）。"
systemctl is-active --quiet dojo-web.service || ng "dojo-web.service が起動していません。"
body=$(curl -s --max-time 5 http://127.0.0.1:8082/login || true)
[ "$body" = "session created" ] || ng "/login がまだ成功しません（返答: ${body:-なし}）。"
iuse=$(df --output=ipcent "$S" | tail -n1 | tr -dc '0-9')
[ "${iuse:-100}" -lt 50 ] || ng "$S の inode 使用率が ${iuse}% のままです（df -i）。"
systemctl is-enabled --quiet dojo-sess-clean.timer || ng "dojo-sess-clean.timer が有効になっていません（enable）。"
systemctl is-active --quiet dojo-sess-clean.timer || ng "dojo-sess-clean.timer が動いていません（start）。"
# Prove the cleanup job really deletes stale sessions (and keeps fresh ones).
old="$S/sess_gatecheck_old_$$" new="$S/sess_gatecheck_new_$$"
touch -d '3 days ago' "$old"; touch "$new"
rc=0; systemctl start dojo-sess-clean.service 2>/dev/null || rc=$?
gone=1; [ -e "$old" ] && gone=0
kept=0; [ -e "$new" ] && kept=1
rm -f "$old" "$new"
[ "$rc" = 0 ] || ng "dojo-sess-clean.service の実行に失敗します（journalctl -u dojo-sess-clean）。"
[ "$gone" = 1 ] || ng "掃除ジョブを実行しても、1日より古いセッションファイルが消えません。"
[ "$kept" = 1 ] || ng "掃除ジョブが新しいセッションまで消しています（ログイン中の人が追い出されます）。"
echo "OK: ログインが成功し、inode 使用率は ${iuse}%、掃除ジョブも正しく動いています。"
