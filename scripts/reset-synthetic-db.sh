#!/usr/bin/env bash
# -----------------------------------------------------------------------------
# Destroys and re-creates ONLY the synthetic demonstration database volume,
# then re-initializes it from database/migrations + database/seeds.
#
#   scripts/reset-synthetic-db.sh          asks for confirmation
#   scripts/reset-synthetic-db.sh --yes    no prompt (for automation)
#
# Safety guards:
#   - operates only on the compose project "clinic-modernization"
#   - removes only the volume named exactly clinic_modernization_mysql_data
#   - refuses to run if that volume is attached to a container outside this project
# -----------------------------------------------------------------------------
set -euo pipefail
cd "$(dirname "$0")/.."

PROJECT="clinic-modernization"
VOLUME="clinic_modernization_mysql_data"

if docker volume inspect "$VOLUME" >/dev/null 2>&1; then
  label=$(docker volume inspect "$VOLUME" -f '{{ index .Labels "com.docker.compose.project" }}')
  if [[ "$label" != "$PROJECT" ]]; then
    echo "Refusing: volume $VOLUME is not owned by compose project $PROJECT (label: '${label}')." >&2
    exit 1
  fi
  others=$(docker ps -a --filter "volume=$VOLUME" --format '{{.Names}}' | grep -v "^${PROJECT}-" || true)
  if [[ -n "$others" ]]; then
    echo "Refusing: volume $VOLUME is used by containers outside this project: $others" >&2
    exit 1
  fi
fi

if [[ "${1:-}" != "--yes" ]]; then
  echo "This permanently deletes the SYNTHETIC demo database volume '$VOLUME'"
  echo "and re-seeds it from database/seeds/002_synthetic_seed.sql."
  read -r -p "Type 'reset' to continue: " answer
  [[ "$answer" == "reset" ]] || { echo "Cancelled."; exit 1; }
fi

docker compose down
docker volume rm "$VOLUME" 2>/dev/null || true
docker compose up -d --wait
echo "Synthetic database re-initialized. Summary:"
curl -s "http://127.0.0.1:${API_HOST_PORT:-8081}/api/v1/summary"; echo
