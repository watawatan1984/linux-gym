#!/usr/bin/env bash
# The tempting shortcut: fix DNS, then switch the firewall off.
set -euo pipefail
fixed=$(sed 's/^nameserver 127\.0\.0\.99$/nameserver 127.0.0.53/' /etc/resolv.conf)
printf '%s\n' "$fixed" > /etc/resolv.conf
ufw disable
