#!/usr/bin/env bash
set -euo pipefail
fixed=$(sed 's/^nameserver 127\.0\.0\.99$/nameserver 127.0.0.53/' /etc/resolv.conf)
printf '%s\n' "$fixed" > /etc/resolv.conf
ufw allow 80/tcp
