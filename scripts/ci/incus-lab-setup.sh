#!/usr/bin/env bash
# Prepare a disposable Ubuntu 24.04 host (CI runner or a fresh lab VM) for
# scenario mode, following docs/operations/runbook.md §5:
#   - Incus from the Ubuntu archive, a btrfs storage pool, project "linuxgym"
#   - host mdadm auto-assembly disabled (AUTO -all)
#   - the loop-device pool (/dev/loop10..19)
#   - the two scenario base images built from images/incus/Dockerfile
# Never run this on a production server: it initialises Incus.
set -euo pipefail
[ "$(id -u)" -eq 0 ] || { echo "run as root" >&2; exit 1; }
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
export DEBIAN_FRONTEND=noninteractive

apt-get update -qq
apt-get install -y -qq --no-install-recommends incus btrfs-progs mdadm >/dev/null

# The host must never assemble the RAID arrays learners build on the pool.
install -d /etc/mdadm
grep -qs '^AUTO -all' /etc/mdadm/mdadm.conf || printf '\n# linux-gym\nAUTO -all\n' >> /etc/mdadm/mdadm.conf
systemctl mask --now mdmonitor.service >/dev/null 2>&1 || true

if ! incus storage show default >/dev/null 2>&1; then
  incus admin init --preseed <<'YAML'
storage_pools:
- name: default
  driver: btrfs
  config:
    size: 30GiB
YAML
fi
incus project show linuxgym >/dev/null 2>&1 || \
  incus project create linuxgym -c features.images=true -c features.profiles=true -c features.storage.volumes=true

LINUXGYM_LOOP_SIZE=${LINUXGYM_LOOP_SIZE:-256M} "$ROOT/deploy/bin/linuxgym-loopdev-setup" attach
LINUXGYM_INCUS_PROJECT=linuxgym "$ROOT/images/incus/build-images.sh"
incus --project linuxgym image list -f csv -c l | grep -qx dojo-ubuntu-2404
incus --project linuxgym image list -f csv -c l | grep -qx dojo-ubuntu-2404-nas
echo "incus lab ready"
