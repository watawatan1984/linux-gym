#!/usr/bin/env bash
set -euo pipefail
ng() { echo "$*"; exit 1; }
systemctl is-enabled --quiet dojo-backup.timer || ng "dojo-backup.timer が有効（enabled）になっていません。"
systemctl is-active --quiet dojo-backup.timer || ng "dojo-backup.timer が動いていません（start）。"
cal=$(systemctl show -p TimersCalendar --value dojo-backup.timer)
grep -Eq 'OnCalendar=(\*-\*-\* )?0?2:00(:00)?' <<<"$cal" || ng "タイマーの実行時刻が毎日 2:00 になっていません（${cal:-未設定}）。"
# Prove the job now mirrors: a file only in the backup must disappear and a
# new file in the source must appear.
touch /backup/share/.gate-stale-$$
printf 'gate\n' > /srv/share/.gate-new-$$
rc=0; systemctl start dojo-backup.service 2>/dev/null || rc=$?
stale=0; [ -e /backup/share/.gate-stale-$$ ] && stale=1
rm -f /backup/share/.gate-stale-$$ /srv/share/.gate-new-$$ /backup/share/.gate-new-$$
[ "$rc" = 0 ] || ng "dojo-backup.service の実行に失敗します（journalctl -u dojo-backup）。"
[ ! -e /backup/share/share ] || ng "/backup/share/share という入れ子のフォルダがあります。コピー元の指定を見直しましょう。"
[ "$stale" = 0 ] || ng "元に無いファイルがバックアップに残ります。ミラーにするオプションが必要です。"
d=$(diff -r /srv/share /backup/share 2>&1 || true)
[ -z "$d" ] || ng "/backup/share が /srv/share と一致しません: $(echo "$d" | head -n1)"
echo "OK: バックアップは /srv/share の正確なミラーになり、毎日 2:00 に自動実行されます。"
