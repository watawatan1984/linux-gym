#!/usr/bin/env bash
set -euo pipefail
ng() { echo "$*"; exit 1; }
[ -b /dev/md0 ] || ng "/dev/md0 がありません（mdadm --create でアレイを作りましょう）。"
det=$(mdadm --detail /dev/md0 2>/dev/null) || ng "/dev/md0 がアレイとして動いていません。"
grep -q 'Raid Level : raid1' <<<"$det" || ng "/dev/md0 が RAID1 ではありません（$(grep 'Raid Level' <<<"$det" | xargs)）。"
grep -q 'Raid Devices : 2' <<<"$det" || ng "/dev/md0 のディスク本数が 2 ではありません。"
for d in /dev/xvda /dev/xvdb; do
  grep -Eq "(active sync|spare rebuilding).*$d\$" <<<"$det" || ng "$d が /dev/md0 のメンバーとして動いていません。"
done
src=$(findmnt -n -o SOURCE /srv/share || true)
[ "$src" = /dev/md0 ] || ng "/srv/share に /dev/md0 がマウントされていません（現在: ${src:-なし}）。"
[ "$(findmnt -n -o FSTYPE /srv/share)" = ext4 ] || ng "/srv/share のファイルシステムが ext4 ではありません。"
uuid=$(mdadm --detail --export /dev/md0 | sed -n 's/^MD_UUID=//p')
grep -Eq "^ARRAY[[:space:]].*UUID=$uuid" /etc/mdadm/mdadm.conf || ng "/etc/mdadm/mdadm.conf に /dev/md0 の ARRAY 行（UUID=$uuid）がありません。再起動するとアレイが組み上がりません。"
[ "$(grep -c '^ARRAY' /etc/mdadm/mdadm.conf)" = 1 ] || ng "/etc/mdadm/mdadm.conf の ARRAY 行が重複しています。"
line=$(awk '$1 !~ /^#/ && $2 == "/srv/share"' /etc/fstab)
[ -n "$line" ] || ng "/etc/fstab に /srv/share の行がありません。再起動後にマウントされません。"
opts=$(printf '%s\n' "$line" | awk '{print $4}')
case ",$opts," in *,nofail,*) ;; *) ng "/srv/share の行に nofail がありません。";; esac
echo "OK: RAID1 /dev/md0（xvda + xvdb）を /srv/share にマウントし、mdadm.conf と fstab にも登録できました。"
