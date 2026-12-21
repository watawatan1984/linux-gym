#!/usr/bin/env bash
set -euo pipefail
find /var/spool/dojo-sessions -name 'sess_*' -mmin +1440 -delete
sed -i 's#/var/spool/dojo-session #/var/spool/dojo-sessions #' /etc/systemd/system/dojo-sess-clean.service
systemctl daemon-reload
systemctl enable --now dojo-sess-clean.timer
