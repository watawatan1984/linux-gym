# syntax=docker/dockerfile:1
# Root filesystem of the Incus scenario images (system containers).
# Built with Docker and imported into Incus by build-images.sh, so the lab
# host needs no access to a third-party image server and the base is pinned
# by digest exactly like the drill image.
FROM ubuntu:24.04@sha256:541f4bc68ba6724c7bbf055e3f8e9fd1be134f690a5521a22e7904249ed82f09

ARG DEBIAN_FRONTEND=noninteractive
# Extra packages for a variant (the NAS image adds mdadm/samba/...).
ARG EXTRA_PACKAGES=""
# hadolint ignore=DL3008
RUN apt-get update \
 && apt-get install -y --no-install-recommends \
      systemd systemd-sysv dbus libpam-systemd \
      sudo vim nano less file tree procps psmisc lsof iproute2 iputils-ping \
      dnsutils dnsmasq-base curl ca-certificates ufw iptables nftables \
      nginx python3 cron logrotate rsync acl e2fsprogs util-linux \
      bash-completion locales tzdata man-db manpages \
      ${EXTRA_PACKAGES} \
 && rm -rf /var/lib/apt/lists/* \
 && locale-gen C.UTF-8 en_US.UTF-8 ja_JP.UTF-8 >/dev/null

# Learner account: the image's "ubuntu" user (uid 1000) with passwordless
# sudo, as in the drill image. The instance has no network interface.
RUN id ubuntu >/dev/null 2>&1 || useradd -m -s /bin/bash -u 1000 ubuntu; \
    echo 'ubuntu ALL=(ALL) NOPASSWD:ALL' > /etc/sudoers.d/90-learner \
 && chmod 0440 /etc/sudoers.d/90-learner \
 && mkdir -p /home/ubuntu && chown ubuntu:ubuntu /home/ubuntu

# A quiet, deterministic boot: no apt timers, no units that need a NIC,
# hardware or the host's kernel modules. Scenario setup enables what it needs.
RUN for u in apt-daily.timer apt-daily-upgrade.timer e2scrub_reap.service \
      systemd-networkd-wait-online.service systemd-timesyncd.service \
      getty@tty1.service console-getty.service nmbd.service samba-ad-dc.service \
      mdmonitor.service mdmonitor-oneshot.timer mdcheck_start.timer mdcheck_continue.timer \
      smartmontools.service; do systemctl mask "$u" >/dev/null 2>&1 || true; done; \
    for u in nginx.service dnsmasq.service smbd.service ufw.service cron.service; do \
      systemctl disable "$u" >/dev/null 2>&1 || true; done; \
    : > /etc/machine-id; rm -f /var/lib/dbus/machine-id

ENV LANG=C.UTF-8
CMD ["/sbin/init"]
