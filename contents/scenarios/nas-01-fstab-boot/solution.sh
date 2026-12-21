#!/usr/bin/env bash
set -euo pipefail
sed -i 's#^/dev/xvdb1[[:space:]]\+/data[[:space:]].*#/dev/xvda  /data  ext4  defaults,nofail  0  2#' /etc/fstab
systemctl daemon-reload
mount -a
