# ADR-0009: Coding-agent container extends the LaunchCode course image

- **Status:** Accepted
- **Date:** 2026-12-15

## Context
The course provides a coding-agent image
(`us-central1-docker.pkg.dev/hire-human/hire-human-ai/agentic_engineer_1`) with the Claude
Code harness, its startup process, agents, skills and a credential-persistence entrypoint.
That image does not contain what this codebase needs: no Go and no MySQL client, and its
Node.js (Debian's v20) is too old for Angular 22. The agent must be able to build and test
this repository, without weakening the sandbox.

## Decision
Build `clinic-agent` from a single Dockerfile (originally `infrastructure/agent/Dockerfile`;
since 0.2.0 the repository-root `Dockerfile`, see the amendment below), which:
- **extends** the course image, pinned by digest (`:latest` alone could change silently);
- **adds** Go 1.27.5, Node.js 26.15.0 + npm, and `mariadb-client`, copied from official
  amd64 images or installed from Debian's repository;
- **changes nothing** in the harness: `USER`, `WORKDIR`, `ENTRYPOINT` and `CMD` are inherited,
  and a build-time check fails if the entrypoint, its `/claude-auth` handling, Claude Code or
  `/root/.claude/settings.json` are missing.

It runs through a compose service (`profiles: [agent]`) that encodes the boundaries:
| Boundary | How it is enforced |
|---|---|
| Project at `/workspace` only | the only bind mount is `./:/workspace` |
| Claude login persisted | named external volume `claude-auth:/claude-auth` |
| No home-directory mount | no such mount exists; checked by `scripts/agent-selfcheck.sh` |
| No Docker socket | not mounted, no docker CLI; checked by the self-check |
| No embedded credentials | nothing in the Dockerfile; the host `.env` is masked by an empty read-only file |
| Least-privilege DB access | only the `workbench_app` (SELECT) and `workbench_it` accounts are passed in; never root |
| Reduced kernel privileges | `cap_drop: ALL` + 5 file-ownership caps, `no-new-privileges`, `pids_limit` |

## Consequences
- **Positive:** an agent inside the container can run every check in this repository
  (verified: `scripts/validate-agent-container.sh`). The course harness is untouched.
- **Negative / accepted risks (documented, not solved):**
  - The course image runs as **root** inside the container. Capabilities are reduced, but
    root still owns files it creates in `/workspace`.
  - The agent has **unrestricted internet egress** (needed for the Claude API, npm and Go
    modules). Egress allow-listing is a later Zero Trust roadmap item.
  - The agent can read and modify **all project files**, including the git history. Git
    is the recovery mechanism; review every agent change before committing.
  - The course image is **amd64-only**, so on Apple Silicon it runs under emulation (slower).
  - The image is large (about 5.7 GB unpacked) because the base image is large.

## Amendment (2026-12-16): one agent Dockerfile at the repository root
For the LaunchCode Module 1 exercise the course's `module_1/Dockerfile` starter was copied
unmodified to the repository root (`403bcc4`) and adapted (`0ca3357`), leaving two agent
Dockerfiles. To keep one maintainable agent environment they were consolidated into the root
`Dockerfile`, built as **`clinic-agent:0.2.0`**:
- The base stays the pinned **course image**, so the Claude Code harness, its entrypoint and
  the `claude-auth` login persistence are preserved (the standalone adaptation lost them).
- Kept from the adaptation: Go and Node source images pinned by **digest**, `GOFLAGS=-buildvcs=false`
  in the image, and a header recording every change from the course starter.
- Not kept: the non-root user, because the course harness runs as root (accepted risk above).
- `Dockerfile.dockerignore` (`*`) keeps the agent's build context empty, as the old
  `infrastructure/agent/.dockerignore` did. `infrastructure/agent/empty.env` is still used to mask `.env`.
- `clinic-agent:0.1.0` is not overwritten; it remains the image the v0.1.0 baseline evidence refers to.
