#!/usr/bin/env bash
set -euo pipefail
mdadm --create /dev/md0 --run --level=1 --raid-devices=2 --metadata=1.2 /dev/xvda /dev/xvdb
mkfs.ext4 -q /dev/md0
install -d /srv/share
mount /dev/md0 /srv/share
mdadm --detail --scan | grep '/dev/md0' >> /etc/mdadm/mdadm.conf
printf '%s\n' '/dev/md0  /srv/share  ext4  defaults,nofail  0  2' >> /etc/fstab
