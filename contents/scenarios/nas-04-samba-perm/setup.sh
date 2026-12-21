#!/usr/bin/env bash
# nas-04: the [team] share is read only, and /srv/team is root:root 0755.
set -euo pipefail
getent group staff >/dev/null || groupadd staff
id alice >/dev/null 2>&1 || useradd -m -s /bin/bash -G staff alice
id bob >/dev/null 2>&1 || useradd -m -s /bin/bash bob
printf 'Alice-2026!\nAlice-2026!\n' | smbpasswd -s -a alice >/dev/null
printf 'Bob-2026!\nBob-2026!\n' | smbpasswd -s -a bob >/dev/null
install -d -o root -g root -m 0755 /srv/team
printf '営業会議メモ（2026-12）\n' > /srv/team/README.txt
cat > /etc/samba/smb.conf <<'CONF'
[global]
   workgroup = DOJO
   server string = dojo nas
   server role = standalone server
   map to guest = never
   log file = /var/log/samba/log.%m
   max log size = 1000
   disable netbios = yes
   smb ports = 445

[team]
   comment = 営業チーム共有
   path = /srv/team
   valid users = @staff
   read only = yes
   browseable = yes
   create mask = 0660
   directory mask = 2770
CONF
testparm -s >/dev/null 2>&1
systemctl enable --now smbd.service
for _ in $(seq 20); do smbclient -N -L //127.0.0.1 >/dev/null 2>&1 && break; ss -ltn | grep -q ':445 ' && break; sleep 1; done
