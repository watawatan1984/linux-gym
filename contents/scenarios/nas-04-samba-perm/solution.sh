#!/usr/bin/env bash
set -euo pipefail
sed -i 's/^\([[:space:]]*read only[[:space:]]*=[[:space:]]*\)yes/\1no/' /etc/samba/smb.conf
chgrp staff /srv/team
chmod 2770 /srv/team
systemctl restart smbd.service
sleep 1
