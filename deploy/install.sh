#!/usr/bin/env bash
# Idempotent installer for a single Ubuntu 24.04 host (OCI A1 or similar).
# Usage (as root, from an extracted release directory):
#   ./deploy/install.sh --binary dist/linuxgym-linux-arm64 [--enable-nas]
# First administrator (only while none exists, runbook §4):
#   sudo LINUXGYM_INITIAL_ADMIN_USER=NAME ./deploy/install.sh --binary ...
# asks for the password on the terminal. For unattended installs the
# password may come from LINUXGYM_INITIAL_ADMIN_PASSWORD instead; it is
# passed on stdin, never on a command line or into a file, and must be
# changed at the first login.
# It never touches Tailscale, firewall rules or existing data; it refuses
# to continue if the binary checksum does not match SHA256SUMS.
set -euo pipefail

# Keep the initial admin password out of every child process's environment.
INIT_ADMIN_PW="${LINUXGYM_INITIAL_ADMIN_PASSWORD:-}"
unset LINUXGYM_INITIAL_ADMIN_PASSWORD

BIN=""
ENABLE_NAS=0
while [ $# -gt 0 ]; do
  case "$1" in
    --binary) BIN="$2"; shift 2 ;;
    --enable-nas) ENABLE_NAS=1; shift ;;
    *) echo "unknown option $1" >&2; exit 2 ;;
  esac
done
[ "$(id -u)" -eq 0 ] || { echo "run as root" >&2; exit 1; }
if [ -z "$BIN" ] || [ ! -f "$BIN" ]; then echo "--binary PATH is required" >&2; exit 2; fi
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"

sums="$(dirname "$BIN")/SHA256SUMS"
if [ -f "$sums" ]; then
  (cd "$(dirname "$BIN")" && grep " $(basename "$BIN")\$" SHA256SUMS | sha256sum -c -) || { echo "checksum mismatch" >&2; exit 1; }
else
  echo "WARNING: no SHA256SUMS next to the binary; integrity not verified" >&2
fi

command -v docker >/dev/null || { echo "Docker Engine is required (see runbook §2)" >&2; exit 1; }

getent group linuxgym >/dev/null || groupadd --system linuxgym
id linuxgym >/dev/null 2>&1 || useradd --system --gid linuxgym --home-dir /var/lib/linuxgym --shell /usr/sbin/nologin linuxgym
usermod -aG docker linuxgym

install -m 0755 "$BIN" /usr/local/bin/linuxgym
install -m 0755 "$ROOT/deploy/bin/linuxgym-admin" /usr/local/sbin/linuxgym-admin
install -d -m 0755 /opt/linuxgym
# Contents are root-owned and read-only for the service.
rm -rf /opt/linuxgym/contents.new
cp -a "$ROOT/contents" /opt/linuxgym/contents.new
chown -R root:root /opt/linuxgym/contents.new
chmod -R a-w,a+rX /opt/linuxgym/contents.new
/usr/local/bin/linuxgym contents:validate -dir /opt/linuxgym/contents.new
if [ -d /opt/linuxgym/contents ]; then
  chmod u+w /opt/linuxgym/contents
  mv /opt/linuxgym/contents "/opt/linuxgym/contents.prev.$(date +%Y%m%d%H%M%S)"
fi
mv /opt/linuxgym/contents.new /opt/linuxgym/contents

install -d -m 0750 -o root -g linuxgym /etc/linuxgym
if [ ! -f /etc/linuxgym/linuxgym.env ]; then
  install -m 0640 -o root -g linuxgym "$ROOT/deploy/linuxgym.env.example" /etc/linuxgym/linuxgym.env
  echo "Created /etc/linuxgym/linuxgym.env — edit LINUXGYM_PUBLIC_ORIGIN and LINUXGYM_DRILL_IMAGE, then re-run." >&2
fi
install -d -m 0750 -o linuxgym -g linuxgym /var/lib/linuxgym
install -d -m 0700 -o linuxgym -g linuxgym /var/backups/linuxgym

for u in linuxgym.service linuxgym-backup.service linuxgym-backup.timer; do
  install -m 0644 "$ROOT/deploy/systemd/$u" /etc/systemd/system/$u
done
if [ "$ENABLE_NAS" -eq 1 ]; then
  getent group incus-admin >/dev/null && usermod -aG incus-admin linuxgym
  install -m 0755 "$ROOT/deploy/bin/linuxgym-loopdev-setup" /usr/local/sbin/linuxgym-loopdev-setup
  install -m 0644 "$ROOT/deploy/systemd/linuxgym-loopdev.service" /etc/systemd/system/
  install -m 0644 "$ROOT/deploy/udev/60-linuxgym-loop.rules" /etc/udev/rules.d/
  if ! grep -qs '^AUTO -all' /etc/mdadm/mdadm.conf; then
    install -d /etc/mdadm
    printf '\n# linux-gym: never auto-assemble arrays found on lab loop devices\nAUTO -all\n' >> /etc/mdadm/mdadm.conf
    if command -v update-initramfs >/dev/null; then
      update-initramfs -u || echo "WARNING: update-initramfs failed; run it manually" >&2
    fi
  fi
  udevadm control --reload
  systemctl daemon-reload
  systemctl enable --now linuxgym-loopdev.service
fi
systemctl daemon-reload

set -a
# shellcheck source=/dev/null
. /etc/linuxgym/linuxgym.env
set +a
if grep -q 'REPLACE_WITH_DIGEST' /etc/linuxgym/linuxgym.env; then
  echo "Set LINUXGYM_DRILL_IMAGE in /etc/linuxgym/linuxgym.env first (runbook §3)." >&2
  exit 1
fi
runuser -u linuxgym -- /usr/local/bin/linuxgym migrate
runuser -u linuxgym -- /usr/local/bin/linuxgym doctor

has_admin() {
  runuser -u linuxgym -- /usr/local/bin/linuxgym user:list 2>/dev/null | awk 'NR > 1 && $3 == "admin" { found = 1 } END { exit !found }'
}
if ! has_admin; then
  admin_user="${LINUXGYM_INITIAL_ADMIN_USER:-}"
  if [ -z "$admin_user" ] && [ -t 0 ]; then
    read -r -p "No administrator yet. Username for the first administrator: " admin_user
  fi
  if [ -z "$admin_user" ]; then
    echo "No administrator exists. Create one with: sudo linuxgym-admin user:bootstrap-admin NAME (runbook §4)" >&2
  elif [ -n "$INIT_ADMIN_PW" ]; then
    printf '%s\n' "$INIT_ADMIN_PW" | runuser -u linuxgym -- /usr/local/bin/linuxgym user:bootstrap-admin "$admin_user"
  else
    runuser -u linuxgym -- /usr/local/bin/linuxgym user:bootstrap-admin "$admin_user"
  fi
fi
INIT_ADMIN_PW=""
systemctl enable --now linuxgym.service linuxgym-backup.timer
systemctl --no-pager status linuxgym.service | head -n 5
