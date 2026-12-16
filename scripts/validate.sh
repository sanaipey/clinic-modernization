#!/usr/bin/env bash
# -----------------------------------------------------------------------------
# Consolidated validation: every automated check in one command.
#
#   scripts/validate.sh                 Go + Angular checks (no database needed)
#   scripts/validate.sh --integration   ...plus MySQL integration tests (needs Docker)
#
# Go runs on the host if installed (caches kept in ./.cache), otherwise in the
# golang container. Angular always runs in the node container (only frontend/
# is mounted). Exit code is non-zero if any check fails.
# -----------------------------------------------------------------------------
set -uo pipefail
cd "$(dirname "$0")/.."
ROOT="$PWD"

GO_IMAGE="golang:1.27.5-alpine"
NODE_IMAGE="node:26.15.0-alpine"
RUN_INTEGRATION=false
[[ "${1:-}" == "--integration" ]] && RUN_INTEGRATION=true

declare -a RESULTS=()
FAILED=0

step() {
  local name="$1"; shift
  printf '\n\033[1m==> %s\033[0m\n' "$name"
  if "$@"; then
    RESULTS+=("PASS  $name")
  else
    RESULTS+=("FAIL  $name")
    FAILED=1
  fi
}

go_cmd() {
  if command -v go >/dev/null 2>&1; then
    (cd backend && GOCACHE="$ROOT/.cache/go-build" GOMODCACHE="$ROOT/.cache/go-mod" GOTOOLCHAIN=local "$@")
  else
    docker run --rm -v "$ROOT:/src" -w /src/backend -e GOCACHE=/tmp/gocache -e GOFLAGS=-buildvcs=false "$GO_IMAGE" "$@"
  fi
}

node_cmd() {
  docker run --rm --user "$(id -u):$(id -g)" -e HOME=/tmp -e npm_config_cache=/tmp/npm-cache \
    -e NG_CLI_ANALYTICS=false -e CI=true -v "$ROOT/frontend:/work" -w /work "$NODE_IMAGE" sh -c "$*"
}

gofmt_check() {
  local out
  out=$(go_cmd gofmt -l .) || return 1
  [[ -z "$out" ]] || { echo "Files need gofmt:"; echo "$out"; return 1; }
}

step "Go formatting (gofmt -l)"            gofmt_check
step "Go static analysis (go vet)"         go_cmd go vet ./...
step "Go vet incl. integration tests"      go_cmd go vet -tags=integration ./...
step "Go build (go build ./...)"           go_cmd go build ./...
step "Go unit tests (go test ./...)"       go_cmd go test -count=1 ./...
step "Frontend dependencies (npm ci)"      node_cmd "npm ci --no-audit --no-fund --loglevel=error"
step "Angular unit tests (ng test)"        node_cmd "npx ng test --watch=false"
step "Angular production build (ng build)" node_cmd "npx ng build --configuration production"

if $RUN_INTEGRATION; then
  step "MySQL integration tests" scripts/test-integration.sh
fi

printf '\n\033[1m==> Summary\033[0m\n'
printf '%s\n' "${RESULTS[@]}"
$RUN_INTEGRATION || echo "SKIP  MySQL integration tests (run with --integration)"
exit $FAILED
