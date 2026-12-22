# Setup: running the coding agent safely

How to run the coding agent (Claude Code) against this repository inside the
`clinic-agent` container, and why it is set up this way. This is the **baseline agent
setup** for the LaunchCode course (Module 1, first recorded 2026-12-16). The security
answers are **provisional** and will be revisited as the agentic system grows.

Full operating detail: [docs/runbooks/agent-container.md](docs/runbooks/agent-container.md).
Design and accepted risks: [ADR-0009](docs/architecture/decisions/0009-coding-agent-container.md).

## Quick reference

| Required item | Value | Detail |
|---|---|---|
| Docker build command | `docker compose --profile agent build agent` | §1 |
| Docker run command | `docker compose --profile agent run --rm agent`, then `claude` inside | §2 |
| Mounted path | this repository only (`./`) → `/workspace`; host `.env` masked by an empty read-only file | §2, §4 |
| Network mode | user-defined bridge networks (not `host`): `agent_net` for internet egress, `data_net` internal for MySQL only | §2 |
| Smoke-test prompt and command | headless `claude -p "Smoke test. Summarize this repository's structure ..."`, Read/Glob/Grep/Write only | §5 |
| Smoke-test terminal output | copied verbatim, exit code 0 | §5 |
| Security decisions | provisional answers, to be revisited during the course | §6 |

## 1. Build

From the repository root (Docker Desktop running, `.env` created from `.env.example`):

```bash
docker compose --profile agent build agent
```

This builds `clinic-agent:0.2.0` from the root [`Dockerfile`](Dockerfile): the pinned
LaunchCode course image plus Go 1.27.5, Node 26.15.0 and a MySQL client. The build context
is empty (`Dockerfile.dockerignore`), so no project file, including `.env`, enters the image.
Plain-Docker equivalent: `docker build --platform linux/amd64 -t clinic-agent:0.2.0 .`

## 2. Run

```bash
docker compose --profile agent run --rm agent
```

Then start the agent inside the container with `claude`. Exit with `exit`.

The `agent` service in [`compose.yaml`](compose.yaml) applies these run options, so they
cannot be forgotten on the command line:

| Option | Value |
|---|---|
| Mounted project folder | `./` (this repository only) → `/workspace` |
| Masked file | `infrastructure/agent/empty.env` → `/workspace/.env` (read-only), hiding the host `.env` |
| Claude login | named volume `claude-auth` → `/claude-auth` |
| Caches | named volumes for `node_modules`, the Go build cache and Go modules |
| Network mode | two user-defined bridge networks, not `host`: `agent_net` (internet egress) and `data_net` (internal, no internet; reaches MySQL only) |
| Database access | `workbench_app` (SELECT only) and `workbench_it` (throwaway `workbench_it_*` databases only); never root |
| Kernel privileges | `cap_drop: ALL` plus 5 file-ownership capabilities, `no-new-privileges`, `pids_limit: 4096` |
| Not mounted | home directory, Desktop, Downloads, `~/.ssh`, cloud credential folders, the Docker socket |

`--rm` deletes the container on exit, so everything outside the mounted paths is discarded.

## 3. Persistent versus ephemeral

| Path in container | Lifetime | Used for |
|---|---|---|
| `/workspace` | **Persistent**: it is this folder on the host | source code and the agent's intended output |
| `/claude-auth` | Persistent (named volume) | the Claude login only |
| `/workspace/frontend/node_modules`, `/root/.cache`, `/root/go` | Persistent (named volumes), disposable | dependency and build caches |
| `/tmp` and everything else | **Ephemeral**: gone when the container exits | scratch files, temporary downloads |

## 4. Boundary verification (Step 4)

Run inside the container with `docker compose --profile agent run --rm -T agent bash -s`
and a check script. Output from 2026-12-16:

```
== whoami / pwd
root
/workspace
== /workspace contains the project
Dockerfile Dockerfile.dockerignore README.md VERSION backend compose.yaml database demo docs evaluations frontend infrastructure scripts 
== mounts into this container (mount point, source type)
/ overlay
/claude-auth ext4
/etc/hostname ext4
/etc/hosts ext4
/etc/resolv.conf ext4
/root/.cache ext4
/root/go ext4
/workspace fakeowner
/workspace/.env fakeowner
/workspace/frontend/node_modules ext4
== sensitive host paths (all should be absent)
absent   /Users
absent   /Users/sheila
VISIBLE  /home
absent   /root/.ssh
absent   /root/.aws
absent   /root/.config/gcloud
absent   /root/.kube
absent   /root/.docker
absent   /root/Desktop
absent   /root/Downloads
absent   /var/run/docker.sock
== docker CLI
not installed
== host .env as seen inside
160
0
== env vars with PASSWORD/TOKEN/KEY in the name (names only)
GPG_KEY
== networks: can reach mysql (private) and the internet?
mysql resolves (data_net)
api.anthropic.com HTTP 404
```

Notes on that output:
- **`/home` is visible but is not a mount.** It is the image's own empty directory
  (`ls -la /home` shows only `.` and `..`, and `/proc/self/mountinfo` has no `/home` entry).
- **`GPG_KEY` is not a secret.** It is the public fingerprint of the Python release-signing
  key, set by the Python base image underneath the course image.
- `api.anthropic.com HTTP 404` means the internet is reachable (the root URL has no page).
- `.env` inside the container is the 160-byte masking file with no `=` lines.

Persistence check: one file written to `/tmp` and one to `/workspace`, then a fresh container:

```
--- container 1: write one file to /tmp and one to /workspace, then exit
-rw-r--r--/tmp/scratch-test.txt
-rw-r--r--/workspace/persist-test.txt
--- container 2 (fresh): which file survived?
gone     /tmp/scratch-test.txt
present  /workspace/persist-test.txt
--- host Mac: the /workspace file is in the project folder
persist-test.txt
```

(The test file was then deleted from the project folder.)

## 5. Smoke test (Steps 5 and 6)

**First launch (Step 5).** The owner logged in once interactively:
`docker compose --profile agent run --rm agent`, then `claude` and the browser sign-in. The
course entrypoint copies the login to the `claude-auth` volume every 5 seconds, so later
containers start already signed in.

**Smoke test (Step 6), run 2026-12-16.** Headless Claude Code inside the container, allowed
only to read files and write one; shell commands and web access disabled:

```bash
docker compose --profile agent run --name clinic-agent-smoke -T agent bash -s < smoke.sh
```

where `smoke.sh` runs, in `/workspace`:

```bash
claude -p "Smoke test. Summarize this repository's structure: each top-level folder and what it contains, the tech stack, and the exact command that runs the full test suite. Keep it under 40 lines of Markdown. Write it to /workspace/agent-summary.md. Do not create or modify any other file. When done, reply with one line confirming the file path and its line count." \
  --allowedTools "Read,Glob,Grep,Write" --disallowedTools "Bash,WebFetch,WebSearch" --permission-mode acceptEdits
```

Terminal output (copied; it took 63 s, and the container exited with code 0):

```
$ claude --version
2.1.209 (Claude Code)
$ claude -p "<smoke-test prompt>" --allowedTools "Read,Glob,Grep,Write" --disallowedTools "Bash,WebFetch,WebSearch" --permission-mode acceptEdits
`/workspace/agent-summary.md` written — 38 lines.
```

**After exit, on the host Mac:**

```
$ git status --short
?? agent-summary.md
?? setup.md
$ wc -l < agent-summary.md
     144
```

(`setup.md` was already there: it was drafted before the test.)

Writes outside the mounted paths, from `docker diff clinic-agent-smoke` before the container
was removed: only Claude's own session files under `/root/.claude` and `/root/.claude.json`,
and task scratch files under `/tmp/claude-0`. All of them were in the container's throwaway
layer and were deleted with it (`docker rm`). **Nothing was written to the host outside the
project folder, and nothing in the project changed except the requested file.**

**Result: passed, with two findings.**
- **Self-report was wrong.** The agent said 38 lines; the file has 144 (115 non-empty), well
  over the 40-line limit. The agent's own claims need checking, which is what later
  evaluation steps are for.
- **It used a subagent.** The `/tmp/claude-0/.../tasks/` file shows it delegated work, which
  the tool lists above did not forbid. To restrict that, also disallow the agent/task tool.
- It also found two real stale lines in `README.md` (the old agent-Dockerfile location, and
  `demo/` described as empty). Both were corrected afterwards.

The agent's file is kept **unedited** as evidence in
[evaluations/smoke-test-2026-12-16/](evaluations/smoke-test-2026-12-16/agent-summary.md),
with the raw terminal output.

**Additional smoke tests (2026-12-22).** The other four example tasks were also run, each with
only the tools it needed (web access and subagents disabled), and each result was checked
independently on the host. Commands, unedited agent replies and the helper script are in
[evaluations/smoke-tests-2026-12-22/](evaluations/smoke-tests-2026-12-22/README.md).

| Task | Result | What the independent check found |
|---|---|---|
| Run the existing tests and summarize | Passed | Accurate: vet clean, Go packages `ok`, 26 Angular tests passed |
| Create one low-risk test file | Passed | `logging_test.go` (2 tests, 6 subtests) passes on the host; kept |
| Draft a short `DEVELOPMENT.md` | Draft **not adopted** | Its main command cannot work, and one claim was unsupported |
| Linters and formatters, check-only | Passed, nothing changed | Prettier flags 16 frontend files; `validate.sh` doesn't run Prettier |

Note: `claude -p` also reads standard input, so a script piped into `bash -s` should not
contain commands after the `claude` line (they are consumed by Claude instead of run).

## 6. Security decisions (provisional)

**Why only the repository is mounted.** The agent needs the code, the database scripts and
the git history, and nothing else. Leaving out the home directory keeps SSH keys, cloud
credentials, other repositories and personal files physically unreachable, which is
stronger than instructing the agent not to look.

**Why the host `.env` is masked.** It holds the MySQL root password. The agent gets only the
two least-privilege database accounts it needs for tests.

**Why no Docker socket.** Access to the socket would let the agent start a container that
mounts the whole Mac, which would undo every other boundary.

**Why these networks.** MySQL lives on an internal network with no internet route. The agent
needs the internet for the Claude API, npm and Go modules, so it has one egress network.
Egress is **not filtered yet**; an allow-list (Anthropic, npm registry, Go proxy) is a
planned improvement.

**Why the container runs as root.** The course image's harness and login persistence run as
root. Capabilities are reduced and `no-new-privileges` is set. Running as a non-root user is
a planned improvement.

**What is persistent and why.** Only source code (`/workspace`), the Claude login and caches
persist. Everything else is discarded on exit, so stray downloads or scratch files cannot
accumulate.

**What stays outside the container.** Git push credentials (pushes happen from the host after
human review), real patient data (none exists in this project) and any production system.

**When to change this setup.** Only when the agent has a real, project-specific need for
another tool, file, credential or network destination, and record the change here.
