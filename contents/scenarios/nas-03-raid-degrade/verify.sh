#!/usr/bin/env bash
set -euo pipefail
grep -A2 '^md0' /proc/mdstat | grep -q '\[UU\]' || { echo "md0 が [UU] になっていません（リビルド完了を待ちましょう）。"; exit 1; }
if mdadm --detail /dev/md0 | grep -q '/dev/xvdb'; then echo "故障ディスク /dev/xvdb がまだアレイに残っています。"; exit 1; fi
mdadm --detail /dev/md0 | grep -q 'active sync.*/dev/xvdc' || { echo "/dev/xvdc がアクティブメンバーになっていません。"; exit 1; }
sha256sum -c --quiet /root/.important.sha256 || { echo "important.txt が破損しています。"; exit 1; }
echo "OK: RAID1 [UU] 正常稼働、データ整合性も確認しました。"
