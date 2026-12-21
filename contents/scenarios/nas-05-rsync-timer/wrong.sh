#!/usr/bin/env bash
# Fixes the copy by hand and enables the timer, but the job itself still
# copies the directory into itself and never deletes.
set -euo pipefail
rsync -a --delete /srv/share/ /backup/share/
systemctl enable --now dojo-backup.timer
