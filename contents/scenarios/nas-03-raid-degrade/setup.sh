#!/usr/bin/env bash
set -euo pipefail
for d in /dev/xvda /dev/xvdb /dev/xvdc; do [ -b "$d" ] || { echo "missing $d" >&2; exit 1; }; done
mdadm --create /dev/md0 --run --level=1 --raid-devices=2 --metadata=1.2 /dev/xvda /dev/xvdb
mkfs.ext4 -q -L nas /dev/md0
install -d /srv/nas
mount /dev/md0 /srv/nas
echo "payroll-2026-12.csv checksum=7f3a" > /srv/nas/important.txt
sha256sum /srv/nas/important.txt > /root/.important.sha256
mdadm --wait /dev/md0 || true
mdadm --manage /dev/md0 --fail /dev/xvdb
