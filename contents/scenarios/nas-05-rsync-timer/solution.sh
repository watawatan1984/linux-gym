#!/usr/bin/env bash
set -euo pipefail
sed -i 's#^ExecStart=.*#ExecStart=/usr/bin/rsync -a --delete /srv/share/ /backup/share/#' /etc/systemd/system/dojo-backup.service
systemctl daemon-reload
systemctl enable --now dojo-backup.timer
systemctl start dojo-backup.service
