#!/usr/bin/env bash
# Runs INSIDE the clinic-agent container (see validate-agent-container.sh).
set -uo pipefail
fail=0
check() { local name="$1"; shift; if "$@" >/dev/null 2>&1; then echo "PASS  $name"; else echo "FAIL  $name"; fail=1; fi; }
not()   { ! "$@"; }

echo "==> Sandbox boundaries"
check "/workspace is this repository"          test -f /workspace/compose.yaml -a -d /workspace/backend
check "no Docker socket"                       not test -e /var/run/docker.sock
check "no docker CLI"                          not command -v docker
# Mount points (field 5 of mountinfo): nothing at /home or /Users, and under /root only the agent's cache volumes.
check "no host home directory mounted"         not bash -c "awk '{print \$5}' /proc/self/mountinfo | grep -E '^/(home|Users)(/|$)|^/root$|^/root/(\.ssh|\.claude)'"
check "/claude-auth volume mounted"            grep -q ' /claude-auth ' /proc/self/mountinfo
check "host .env masked (empty, read-only)"    bash -c '! grep -q "=" /workspace/.env && ! touch /workspace/.env'
check "MySQL root password not in environment" not bash -c 'env | grep -q "^MYSQL_ROOT_PASSWORD="'
check "no-new-privileges set"                  grep -qE '^NoNewPrivs:\s+1' /proc/self/status

echo "==> Course harness preserved"
check "entrypoint present"                     test -x /usr/local/bin/docker-entrypoint.sh
check "Claude Code runs"                       claude --version
check "Claude settings present"                test -f /root/.claude/settings.json

echo "==> Toolchain"
echo "      $(go version)"; echo "      node $(node --version), npm $(npm --version)"
echo "      $(mariadb --version)"; echo "      claude $(claude --version 2>/dev/null)"
check "Go 1.27.5"                              bash -c 'go version | grep -q go1.27.5'
check "Node 26.15.0 first on PATH"             bash -c '[ "$(node --version)" = v26.15.0 ]'
check "MySQL reachable as read-only app user"  bash -c 'u="${WORKBENCH_IT_APP_DSN%%:*}"; r="${WORKBENCH_IT_APP_DSN#*:}"; db="${r##*/}"; MYSQL_PWD="${r%%@*}" mariadb --skip-ssl -h mysql -u"$u" -N -e "SELECT COUNT(*) FROM patients" "$db"'

echo "==> Repository checks run by the agent"
export GOFLAGS=-buildvcs=false
( cd /workspace/backend && go vet ./... && go test -count=1 ./... ) >/tmp/go.log 2>&1 \
  && echo "PASS  Go vet + unit tests" || { echo "FAIL  Go vet + unit tests"; tail -30 /tmp/go.log; fail=1; }
( cd /workspace/backend && go test -count=1 -tags integration ./internal/repository/mysql/ ) >/tmp/it.log 2>&1 \
  && echo "PASS  MySQL integration tests" || { echo "FAIL  MySQL integration tests"; tail -30 /tmp/it.log; fail=1; }
( cd /workspace/frontend && npm ci --no-audit --no-fund && npx ng test --watch=false ) >/tmp/ng.log 2>&1 \
  && echo "PASS  npm ci + Angular tests ($(sed -E 's/\x1b\[[0-9;]*m//g' /tmp/ng.log | grep -oE 'Tests +[0-9]+ passed' | head -1))" \
  || { echo "FAIL  npm ci + Angular tests"; tail -30 /tmp/ng.log; fail=1; }

echo "==> Result: $([ $fail = 0 ] && echo ALL PASSED || echo FAILURES)"
exit $fail
