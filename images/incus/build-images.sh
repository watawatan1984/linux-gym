#!/usr/bin/env bash
# Build the Incus base images used by scenarios and import them into the
# linuxgym project:
#   dojo-ubuntu-2404      Ubuntu 24.04 + systemd + troubleshooting tools
#   dojo-ubuntu-2404-nas  the above + mdadm / samba / smbclient / smartmontools
# The root filesystem is built with Docker from a digest-pinned ubuntu:24.04
# (images/incus/Dockerfile), exported and imported as a split Incus image,
# so no third-party image server is involved.
# Run on the lab host as a member of the docker and incus-admin groups.
set -euo pipefail
cd "$(dirname "$0")"
PROJECT=${LINUXGYM_INCUS_PROJECT:-linuxgym}
WORK=$(mktemp -d)
trap 'rm -rf "$WORK"' EXIT
arch=$(uname -m)

build() {
  local alias="$1" extra="$2" tag="linuxgym-incus-$1:build" cid
  docker build --pull=false -t "$tag" --build-arg EXTRA_PACKAGES="$extra" .
  cid=$(docker create "$tag")
  docker export "$cid" | gzip -1 > "$WORK/$alias.rootfs.tar.gz"
  docker rm -f "$cid" >/dev/null
  mkdir -p "$WORK/$alias.meta"
  cat > "$WORK/$alias.meta/metadata.yaml" <<META
architecture: "$arch"
creation_date: $(date +%s)
properties:
  description: "linux-gym $alias (Ubuntu 24.04, built $(date -u +%Y-%m-%dT%H:%MZ))"
  os: "ubuntu"
  release: "noble"
META
  tar -C "$WORK/$alias.meta" -czf "$WORK/$alias.meta.tar.gz" metadata.yaml
  incus --project "$PROJECT" image delete "$alias" 2>/dev/null || true
  incus --project "$PROJECT" image import "$WORK/$alias.meta.tar.gz" "$WORK/$alias.rootfs.tar.gz" --alias "$alias"
}

build dojo-ubuntu-2404 ""
build dojo-ubuntu-2404-nas "mdadm samba smbclient smartmontools"
incus --project "$PROJECT" image list
