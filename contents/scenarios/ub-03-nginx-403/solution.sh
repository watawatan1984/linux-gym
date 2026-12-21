#!/usr/bin/env bash
set -euo pipefail
find /srv/www/portal -type d -exec chmod 755 {} +
find /srv/www/portal -type f -exec chmod 644 {} +
