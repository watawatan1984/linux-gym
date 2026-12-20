#!/usr/bin/env bash
# Build the Incus base images used by scenarios:
#   dojo-ubuntu-2404      Ubuntu 24.04 + systemd + troubleshooting tools
#   dojo-ubuntu-2404-nas  the above + mdadm / samba / smartmontools
# Run as a member of incus-admin on the lab host. Status: written against
# the Incus CLI documentation; not yet exercised in CI (no Incus runner).
set -euo pipefail
PROJECT=${LINUXGYM_INCUS_PROJECT:-linuxgym}
SRC_IMAGE=${SRC_IMAGE:-images:ubuntu/24.04}

build() {
  local alias="$1"; shift
  local name="lg-build-$alias"
  incus --project "$PROJECT" delete -f "$name" 2>/dev/null || true
  incus --project "$PROJECT" launch "$SRC_IMAGE" "$name"
  incus --project "$PROJECT" exec "$name" -- cloud-init status --wait >/dev/null 2>&1 || true
  incus --project "$PROJECT" exec "$name" -- bash -euo pipefail -c "
    export DEBIAN_FRONTEND=noninteractive
    apt-get update
    apt-get install -y --no-install-recommends sudo vim nano less lsof psmisc procps iproute2 dnsutils curl \
      ufw nginx openssh-server cron rsync python3 ca-certificates $*
    id ubuntu >/dev/null 2>&1 || useradd -m -s /bin/bash -u 1000 ubuntu
    echo 'ubuntu ALL=(ALL) NOPASSWD:ALL' > /etc/sudoers.d/90-learner && chmod 0440 /etc/sudoers.d/90-learner
    systemctl disable --now unattended-upgrades apt-daily.timer apt-daily-upgrade.timer 2>/dev/null || true
    apt-get clean && rm -rf /var/lib/apt/lists/*
    truncate -s 0 /etc/machine-id
  "
  incus --project "$PROJECT" stop "$name"
  incus --project "$PROJECT" image delete "$alias" 2>/dev/null || true
  incus --project "$PROJECT" publish "$name" --alias "$alias"
  incus --project "$PROJECT" delete "$name"
}

build dojo-ubuntu-2404
build dojo-ubuntu-2404-nas mdadm samba smbclient smartmontools
incus --project "$PROJECT" image list
