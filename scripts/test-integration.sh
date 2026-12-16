#!/usr/bin/env bash
# Runs the MySQL integration tests inside the private data network.
# Starts MySQL if needed. Creates/drops throwaway workbench_it_* databases only;
# the demo database is read, never modified.
set -euo pipefail
cd "$(dirname "$0")/.."
[[ -f .env ]] || { echo "Missing .env — run: cp .env.example .env  (then set passwords)"; exit 1; }
docker compose up -d --wait mysql
docker compose --profile test build integration-tests
docker compose --profile test run --rm integration-tests
