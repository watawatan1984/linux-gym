# syntax=docker/dockerfile:1
# Drill / dictionary sandbox image.
# The base image is pinned by digest for reproducibility; bump it with
# `make image-bump` (see docs/operations/runbook.md) and let CI re-run the
# content tests before merging.
FROM ubuntu:24.04@sha256:541f4bc68ba6724c7bbf055e3f8e9fd1be134f690a5521a22e7904249ed82f09

ARG DEBIAN_FRONTEND=noninteractive
# hadolint ignore=DL3008
RUN apt-get update \
 && apt-get install -y --no-install-recommends \
      sudo vim nano less file tree procps psmisc lsof iproute2 \
      coreutils findutils grep sed gawk diffutils tar gzip bzip2 xz-utils \
      zip unzip jq bc patch rsync netcat-openbsd acl zstd \
      git curl openssl openssh-client openssh-server \
      bash-completion ca-certificates locales tzdata man-db manpages \
 && rm -rf /var/lib/apt/lists/* \
 && rm -f /etc/ssh/ssh_host_* \
 && locale-gen C.UTF-8 en_US.UTF-8 ja_JP.UTF-8 >/dev/null

# The learner logs in as the image's existing "ubuntu" user (uid 1000) with
# passwordless sudo, as the product spec requires. The container is the
# security boundary, not sudo: it runs with a minimal capability set, no
# network, a read-only root filesystem and resource limits (ADR-0004).
RUN printf '%s\n' \
      'ubuntu ALL=(ALL) NOPASSWD:ALL' \
      'Defaults lecture=never' \
      'Defaults !fqdn' \
      'Defaults !syslog' \
      > /etc/sudoers.d/90-learner \
 && chmod 0440 /etc/sudoers.d/90-learner \
 && visudo -cf /etc/sudoers.d/90-learner \
 && mkdir -p /workspace \
 && chown 1000:1000 /workspace \
 && printf '%s\n' 'cd /workspace 2>/dev/null || true' 'export EDITOR=vim' > /etc/profile.d/99-dojo.sh

ENV LANG=C.UTF-8 TZ=Asia/Tokyo
WORKDIR /workspace
LABEL org.opencontainers.image.title="linuxgym-drill" \
      org.opencontainers.image.source="https://github.com/watawatan1984/linux-gym" \
      io.linuxgym.image="drill" \
      io.linuxgym.drill-tools="2"
CMD ["sleep", "infinity"]
