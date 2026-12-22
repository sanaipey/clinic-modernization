#!/usr/bin/env bash
# usage: run-smoke.sh <name> <allowed-tools> <prompt>
name="$1"; tools="$2"; prompt="$3"; S="${S:-/tmp}"
cd "$(git rev-parse --show-toplevel)"
qp=$(printf '%q' "$prompt"); qt=$(printf '%q' "$tools")
start=$(date +%s)
docker compose --profile agent run --name "clinic-agent-$name" -T agent bash -c "cd /workspace && claude -p $qp --allowedTools $qt --disallowedTools 'WebFetch,WebSearch,Task,Agent' --permission-mode acceptEdits < /dev/null" 2>/dev/null > "$S/$name.out"
code=$(docker inspect "clinic-agent-$name" --format '{{.State.ExitCode}}')
echo "exit code: $code, took $(( $(date +%s) - start ))s"
docker diff "clinic-agent-$name" | grep -vE '^[AC] /(root|tmp)($|/)|^A /claude-auth$' || echo "(no container-layer writes outside /root and /tmp)"
docker rm "clinic-agent-$name" >/dev/null
