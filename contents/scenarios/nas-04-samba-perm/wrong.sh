#!/usr/bin/env bash
# "Make it work": world-writable directory and a writable share.
set -euo pipefail
sed -i 's/^\([[:space:]]*read only[[:space:]]*=[[:space:]]*\)yes/\1no/' /etc/samba/smb.conf
chmod 777 /srv/team
systemctl restart smbd.service
sleep 1
