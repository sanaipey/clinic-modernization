#!/usr/bin/env bash
# Validates the clinic-agent container from the INSIDE: sandbox boundaries,
# toolchain, and that the agent can run this repository's real checks.
# Run from the host:   scripts/validate-agent-container.sh
# (It executes:  docker compose --profile agent run --rm -T agent bash /workspace/scripts/agent-selfcheck.sh)
set -euo pipefail
cd "$(dirname "$0")/.."
exec docker compose --profile agent run --rm -T agent bash /workspace/scripts/agent-selfcheck.sh
