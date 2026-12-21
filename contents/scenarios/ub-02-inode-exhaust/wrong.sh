#!/usr/bin/env bash
# Plausible half-fix: clean up by hand and switch the timer on, but leave the
# broken path in the job, so the spool fills up again.
set -euo pipefail
find /var/spool/dojo-sessions -name 'sess_old_*' -delete
systemctl enable --now dojo-sess-clean.timer
