#!/usr/bin/env bash
set -euo pipefail
ng() { echo "$*"; exit 1; }
det=$(mdadm --detail /dev/md0 2>/dev/null) || ng "/dev/md0 がアレイとして動いていません。"
if grep -q '/dev/xvdb$' <<<"$det"; then ng "故障ディスク /dev/xvdb がまだアレイに残っています（--remove）。"; fi
grep -Eq 'active sync.*/dev/xvdc$' <<<"$det" || {
  if grep -Eq 'spare rebuilding.*/dev/xvdc$' <<<"$det"; then ng "/dev/xvdc はリビルド中です。完了まで待ちましょう（cat /proc/mdstat）。"; fi
  ng "/dev/xvdc がアクティブなメンバーになっていません（--add）。"
}
grep -Eq 'active sync.*/dev/xvda$' <<<"$det" || ng "/dev/xvda がアクティブなメンバーではありません。"
grep -Eq 'Active Devices : 2$' <<<"$det" || ng "アクティブなディスクが2本になっていません。"
grep -Eq 'Failed Devices : 0$' <<<"$det" || ng "故障扱いのディスクがアレイに残っています。"
grep -Eq 'State : (clean|active)[[:space:]]*$' <<<"$det" || ng "アレイの状態が正常ではありません（$(grep 'State :' <<<"$det" | xargs)）。"
[ "$(findmnt -n -o SOURCE /srv/nas || true)" = /dev/md0 ] || ng "/srv/nas に /dev/md0 がマウントされていません。"
sha256sum -c --quiet /root/.important.sha256 >/dev/null 2>&1 || ng "important.txt が読めないか、内容が変わっています。"
echo "OK: RAID1 が2本のアクティブなディスクで正常稼働し、データの整合性も確認できました。"
