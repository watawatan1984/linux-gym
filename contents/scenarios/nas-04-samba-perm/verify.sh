#!/usr/bin/env bash
set -euo pipefail
ng() { echo "$*"; exit 1; }
systemctl is-active --quiet smbd.service || ng "smbd が起動していません。"
testparm -s >/dev/null 2>&1 || ng "smb.conf に誤りがあります（testparm -s）。"
ww=$(find /srv/team -maxdepth 0 -perm -0002)
[ -z "$ww" ] || ng "/srv/team が誰でも書き込める状態です。必要なグループだけに権限を与えてください。"
grep -Eiq '^[[:space:]]*guest[[:space:]]+ok[[:space:]]*=[[:space:]]*yes' /etc/samba/smb.conf && ng "guest ok = yes が設定されています。ゲストを許可せずに直してください。"
f="gatecheck-alice.txt" src=$(mktemp)
echo "gate $$" > "$src"
out=$(smbclient //127.0.0.1/team -U 'alice%Alice-2026!' -c "put $src $f" 2>&1 || true)
rm -f "$src"
[ -f "/srv/team/$f" ] || ng "alice が team 共有にファイルを保存できません（smbclient: $(echo "$out" | tail -n1)）。"
grp=$(stat -c %G "/srv/team/$f"); rm -f "/srv/team/$f"
[ "$grp" = staff ] || ng "alice が保存したファイルのグループが staff ではなく $grp です。チームの他のメンバーが編集できません。"
src=$(mktemp); echo bob > "$src"
smbclient //127.0.0.1/team -U 'bob%Bob-2026!' -c "put $src gatecheck-bob.txt" >/dev/null 2>&1 || true
rm -f "$src"
if [ -e "/srv/team/gatecheck-bob.txt" ]; then rm -f "/srv/team/gatecheck-bob.txt"; ng "staff に所属しない bob まで書き込めてしまいます。"; fi
echo "OK: alice は team 共有に保存でき（グループ staff）、bob は書き込めません。"
