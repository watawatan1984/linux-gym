#!/usr/bin/env bash
# Works until the next reboot: nothing is registered for boot.
set -euo pipefail
mdadm --create /dev/md0 --run --level=1 --raid-devices=2 --metadata=1.2 /dev/xvda /dev/xvdb
mkfs.ext4 -q /dev/md0
install -d /srv/share
mount /dev/md0 /srv/share
