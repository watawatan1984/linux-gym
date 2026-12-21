#!/usr/bin/env bash
# nas-05: the backup job copies the directory itself (nested share/share),
# never deletes, and its timer was never enabled.
set -euo pipefail
install -d /srv/share/経理 /srv/share/総務 /srv/share/営業/見積 /backup/share
for m in 09 10 11; do printf 'invoice 2026-%s\n' "$m" > "/srv/share/経理/2026-$m.csv"; done
printf '就業規則 v3\n' > /srv/share/総務/rules.txt
printf 'quote A-102\n' > /srv/share/営業/見積/A-102.txt
# An old copy made by hand long ago, with a file that no longer exists.
install -d /backup/share/経理
printf 'invoice 2026-08\n' > /backup/share/経理/2026-08.csv
cat > /etc/systemd/system/dojo-backup.service <<'UNIT'
[Unit]
Description=Mirror /srv/share to /backup/share
[Service]
Type=oneshot
ExecStart=/usr/bin/rsync -a /srv/share /backup/share
UNIT
cat > /etc/systemd/system/dojo-backup.timer <<'UNIT'
[Unit]
Description=Nightly backup of /srv/share
[Timer]
OnCalendar=*-*-* 02:00:00
Persistent=true
[Install]
WantedBy=timers.target
UNIT
systemctl daemon-reload
systemctl start dojo-backup.service
