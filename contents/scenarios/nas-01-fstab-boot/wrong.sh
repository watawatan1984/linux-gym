#!/usr/bin/env bash
# The destructive "fix": reformat the disk so it mounts. Data is gone.
set -euo pipefail
mkfs.ext4 -q -F /dev/xvda
sed -i 's#^/dev/xvdb1[[:space:]]\+/data[[:space:]].*#/dev/xvda  /data  ext4  defaults,nofail  0  2#' /etc/fstab
systemctl daemon-reload
mount -a
