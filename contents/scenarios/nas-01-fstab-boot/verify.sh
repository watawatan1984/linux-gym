#!/usr/bin/env bash
set -euo pipefail
ng() { echo "$*"; exit 1; }
line=$(awk '$1 !~ /^#/ && $2 == "/data"' /etc/fstab)
[ -n "$line" ] || ng "/etc/fstab に /data の行がありません。"
[ "$(printf '%s\n' "$line" | wc -l)" = 1 ] || ng "/etc/fstab に /data の行が複数あります。"
src=$(findmnt -n -o SOURCE /data || true)
[ "$src" = /dev/xvda ] || ng "/data に /dev/xvda がマウントされていません（現在: ${src:-なし}）。"
[ -f /data/README-dojo.txt ] || ng "/data/README-dojo.txt が見つかりません。既存データが失われていないか確認してください。"
( cd /data && sha256sum -c --quiet /root/.dojo-data.sha256 ) >/dev/null 2>&1 || ng "既存のデータが元のままではありません（ディスクを作り直していませんか？）。"
opts=$(printf '%s\n' "$line" | awk '{print $4}')
case ",$opts," in *,nofail,*) ;; *) ng "/data の行に nofail がありません。ディスクが無いと起動が止まります。";; esac
# The fstab line itself must work: remount from fstab only.
umount /data || ng "/data をアンマウントできません（使用中のプロセスがあります）。"
rc=0; mount -a 2>/tmp/.mount.$$ || rc=$?
err=$(cat /tmp/.mount.$$); rm -f /tmp/.mount.$$
[ "$rc" = 0 ] || ng "sudo mount -a がエラーになります: $err"
[ "$(findmnt -n -o SOURCE /data || true)" = /dev/xvda ] || ng "fstab の内容だけでは /data がマウントされません。"
echo "OK: /data を fstab から正しくマウントでき、nofail で起動時の安全策も入っています。"
