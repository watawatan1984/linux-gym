#!/usr/bin/env bash
# nas-02: two blank disks; the learner builds the array.
set -euo pipefail
for d in /dev/xvda /dev/xvdb; do [ -b "$d" ] || { echo "missing $d" >&2; exit 1; }; done
install -d /etc/mdadm
[ -f /etc/mdadm/mdadm.conf ] || printf '%s\n' '# mdadm.conf' 'HOMEHOST <system>' 'MAILADDR root' > /etc/mdadm/mdadm.conf
sed -i '/^ARRAY/d' /etc/mdadm/mdadm.conf
