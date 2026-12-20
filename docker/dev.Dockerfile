# Development container: Go + Node + docker CLI. Production does NOT use
# this image (the service runs as a systemd unit, see deploy/).
FROM node:22-bookworm AS node

FROM golang:1.27-bookworm
# Node comes from the official image (no curl | bash installers).
COPY --from=node /usr/local/bin/node /usr/local/bin/node
COPY --from=node /usr/local/lib/node_modules /usr/local/lib/node_modules
RUN ln -s ../lib/node_modules/npm/bin/npm-cli.js /usr/local/bin/npm \
 && ln -s ../lib/node_modules/npm/bin/npx-cli.js /usr/local/bin/npx \
 && apt-get update \
 && apt-get install -y --no-install-recommends ca-certificates docker.io shellcheck sqlite3 \
 && rm -rf /var/lib/apt/lists/*
WORKDIR /src
