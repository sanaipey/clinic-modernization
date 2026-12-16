#!/usr/bin/env bash
# Runs an npm/Angular CLI command in the pinned Node container, mounting ONLY
# frontend/ and running as your own UID (no root-owned files, nothing installed
# on the host). npm's cache lives inside the throwaway container.
#
#   scripts/frontend.sh npm ci
#   scripts/frontend.sh npx ng test --watch=false
#   scripts/frontend.sh npx ng build
set -euo pipefail
cd "$(dirname "$0")/../frontend"
[[ $# -gt 0 ]] || { echo "usage: scripts/frontend.sh <command...>"; exit 1; }
docker run --rm -it --user "$(id -u):$(id -g)" -e HOME=/tmp -e npm_config_cache=/tmp/npm-cache \
  -e NG_CLI_ANALYTICS=false -v "$PWD:/work" -w /work node:26.15.0-alpine "$@"
