# Runbook: the coding-agent container (`clinic-agent:0.2.0`)

The coding agent (Claude Code from the LaunchCode course image) runs **inside a container**,
not on your Mac. The container can see this repository and nothing else from your machine.
Design and accepted risks: [ADR-0009](../architecture/decisions/0009-coding-agent-container.md).

The image is built from the repository-root [`Dockerfile`](../../Dockerfile), the only agent
Dockerfile. (`clinic-agent:0.1.0`, built from the former `infrastructure/agent/Dockerfile`, is
kept only as the image the v0.1.0 baseline evidence refers to.)

Run every command from the repository root.

## 1. One-time prerequisites

| Need | Check | Notes |
|---|---|---|
| Docker Desktop running | `docker version` | |
| Course image available | `docker image ls us-central1-docker.pkg.dev/hire-human/hire-human-ai/agentic_engineer_1` | Pulled during course setup. The Dockerfile pins it by digest. |
| `claude-auth` volume | `docker volume inspect claude-auth` | Created by the course setup. It holds only your persisted Claude login. |
| `.env` with all passwords | `grep -c '^WORKBENCH_IT_DB_PASSWORD=' .env` prints `1` | Copy from `.env.example` if missing. |
| MySQL running | `docker compose ps mysql` shows `healthy` | The agent service waits for it automatically. |

If `claude-auth` doesn't exist yet, create it (empty) with `docker volume create claude-auth`.
You'll log in to Claude Code inside the container the first time, and the course entrypoint
saves the login there.

## 2. Build

```bash
docker compose --profile agent build agent
```

`--profile agent` switches on the `agent` service, which is otherwise ignored, so a plain
`docker compose up` never starts an agent. The build adds Go, Node and the MySQL client on top of
the course image, then runs a self-test that fails the build if the course harness
(entrypoint, `/claude-auth` handling, Claude Code, settings) is missing. On Apple Silicon
the build runs under amd64 emulation.

## 3. Launch an interactive agent shell

```bash
docker compose --profile agent run --rm agent
```

- `run` starts a one-off container from the service definition; `--rm` deletes the container
  on exit. Your work survives because it lives in `/workspace`, which is this folder.
- The course entrypoint restores your Claude login from `/claude-auth`, then drops you into
  `bash` in `/workspace`. Start the agent with `claude`.
- Exit with `exit` or Ctrl-D.

What the container can and cannot reach:

| Can | Cannot |
|---|---|
| Read and write this repository (`/workspace`) | See your home directory, SSH keys, Desktop, other repos |
| Reach the internet (Claude API, npm, Go modules) | Use Docker (no socket, no CLI) |
| Reach `mysql` and `api` on the private `data_net` | Read the host `.env` (masked by an empty read-only file) |
| Use DB accounts `workbench_app` (SELECT) and `workbench_it` (`workbench_it_*` only) | Use the MySQL root account |

## 4. Validate the container

```bash
scripts/validate-agent-container.sh
```

This starts a throwaway agent container and runs `scripts/agent-selfcheck.sh` inside it.
It takes about 2 minutes under emulation and checks:

1. **Sandbox boundaries.** `/workspace` is the repo. There's no Docker socket or CLI, and no home directory mounted. `/claude-auth` is mounted. `.env` is masked. The root password isn't in the environment. `no-new-privileges` is active.
2. **Harness preserved.** The entrypoint exists, Claude Code runs, and the settings file is present.
3. **Toolchain.** Go 1.27.5 and Node 26.15.0 are first on PATH, and MySQL is reachable as the read-only user.
4. **The agent can do real work.** Go vet and unit tests pass, MySQL integration tests pass, and `npm ci` plus the Angular tests pass.

It prints `PASS`/`FAIL` per line and exits non-zero on any failure. The v0.1.0 baseline result
(for `clinic-agent:0.1.0`) is in [evaluations/baseline-v0.1.0/logs/agent-container-validation.log](../../evaluations/baseline-v0.1.0/logs/agent-container-validation.log).

## 5. Running checks from inside the agent shell

| What | Command (inside the container) |
|---|---|
| Go unit tests | `cd /workspace/backend && go test ./...` |
| MySQL integration tests | `cd /workspace/backend && go test -tags integration ./internal/repository/mysql/` |
| Angular install and tests | `cd /workspace/frontend && npm ci && npx ng test --watch=false` |
| Angular build | `cd /workspace/frontend && npx ng build` |
| Query the demo DB (read-only) | `mysql -h mysql -u workbench_app -p clinic_workbench`. Type the password when prompted; it's in the host `.env`, which the agent can't read. |

`scripts/validate.sh` is a **host** script: it starts its own containers through Docker,
which the agent deliberately cannot do. Inside the agent, use the commands above.

## 6. Where the agent's files go

| Path in container | Backed by | Why |
|---|---|---|
| `/workspace` | this folder (bind mount) | the agent's work |
| `/workspace/frontend/node_modules` | volume `clinic_agent_node_modules` | Linux amd64 packages, kept apart from the host's copy |
| `/root/.cache` | volume `clinic_agent_go_cache` | Go build cache |
| `/root/go` | volume `clinic_agent_go_mod` | Go module downloads |
| `/claude-auth` | volume `claude-auth` | persisted Claude login |

Remove the cache volumes with
`docker volume rm clinic_agent_node_modules clinic_agent_go_cache clinic_agent_go_mod`.
Never remove `claude-auth` unless you want to log in again.

## 7. Instructions versus enforcement

Some boundaries are **technically enforced**: the container physically cannot do it. Others
rely on **instructions** to the agent.

| Boundary | Enforced by |
|---|---|
| No access to your home directory or other repos | Docker: not mounted |
| No Docker control | Docker: no socket |
| No MySQL root | Not passed in, and `.env` is masked |
| No writes to demo data | MySQL grants (tested) |
| No pushing to GitHub/GitLab | **Partly.** No git credentials are mounted, so pushes fail. An agent could still be given a token, so keep tokens out of the container. |
| No real patient data | **Instruction only.** The container can't tell real data from synthetic. |
| Internet access only for legitimate purposes | **Not enforced.** Egress is open. Allow-listing is a roadmap item. |
| Review before commit | **Process.** Review `git diff` on the host before committing agent work. |

## 8. Troubleshooting

| Symptom | Cause and fix |
|---|---|
| `external volume "claude-auth" not found` | Run `docker volume create claude-auth` |
| `set WORKBENCH_IT_DB_PASSWORD in .env` | Add the variable (see `.env.example`) |
| Integration tests: `Access denied for user 'workbench_it'` | The MySQL volume predates the test account. Run `scripts/reset-synthetic-db.sh` once. |
| Very slow builds/tests | Expected under amd64 emulation on Apple Silicon |
| `npm ci` fails with `EBUSY` on `node_modules` | Run `docker volume rm clinic_agent_node_modules` and retry |
