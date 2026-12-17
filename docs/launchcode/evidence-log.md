# Evidence log — starter build (2026-12-14 to 2026-12-15)

A factual record of what was done, which errors occurred and how they were resolved.
It distinguishes **implemented**, **tested**, **planned** and **unverified** items.

## Environment discovered (Phase A)
- The workspace was empty. There was no Git repository, no earlier Angular prototype and no Go code. Everything here is **new**.
- Host: macOS arm64, Git 2.56.0, Go 1.27.3, Docker 29.9.2, Compose v5.6.1. No Node.js and no MySQL client on the host.
- The Docker daemon wasn't running at first. The user started it before Phase D.

## Decisions taken with the user (Phase A approval)
- D1: Node only in containers, mounting only `frontend/`.
- D2: added `GET /api/v1/summary` (counts only) for the dashboard. This is a deviation from the original endpoint list.
- D3: an opt-in MySQL host port was proposed, then **not used**. Integration tests run inside the internal network instead ([ADR-0008](../architecture/decisions/0008-two-network-compose-topology.md)).
- D4: the repository was created as `clinic-modernization/`.

## Versions resolved (pinned)
| Component | Version |
|---|---|
| `github.com/go-sql-driver/mysql` | v1.11.0 (transitive: `filippo.io/edwards25519` v1.2.0) |
| MySQL | 8.4.13 |
| Go image | golang:1.27.5-alpine |
| Node image | node:26.15.0-alpine |
| Angular | 22.3.x (CLI 22.3.1), TypeScript ~6.0, Vitest ^5 |
| nginx | nginxinc/nginx-unprivileged:1.30.6-alpine |

## Errors encountered and resolutions
| # | Error | Root cause | Resolution |
|---|---|---|---|
| 1 | MySQL init: `003_app_user.sh: docker_process_sql: command not found`. MySQL stayed **unhealthy**. | The script was executable, so the image entrypoint *executed* it rather than *sourcing* it, and the helper function wasn't defined. | Use the `mysql` client over the local socket with `MYSQL_PWD` (env, not argv). The health check, which requires the read-only user to exist, caught the failure, which shows why a meaningful health check matters. |
| 2 | Integration tests: `fork/exec /tmp/.../mysql.test: permission denied` | Docker mounts `tmpfs` with `noexec` by default, and `go test` executes compiled binaries from `/tmp`. | `exec` enabled on `/tmp` for the **test runner only**. Production containers keep `noexec`. |
| 3 | `npx @angular/cli new`: `npm error code ECOMPROMISED` | npm cache lock files on a macOS bind mount | Kept the npm cache inside the throwaway container (`/tmp`) |
| 4 | Two Angular tests failed: path text `Records Room A→Cabinet 2` had no spaces | Angular removes whitespace between elements. The arrow separators had no text spacing. | The separator text is now `' → '`, so copied text reads correctly. Tests assert the exact string. |
| 5 | Browser console: CSP blocked an inline script | Angular's critical-CSS inlining adds an inline `onload` handler. The CSP is `script-src 'self'`. | Disabled `inlineCritical` rather than weakening the CSP. The console is clean afterwards. |
| 6 | Bulk rename: `sed` received one huge filename | In zsh, an unquoted `$FILES` is **not** split into words, unlike bash | Used `grep -l … \| xargs sed -i ''` instead |
| 7 | Agent image build: lint warning `FromPlatformFlagConstDisallowed` | `--platform=linux/amd64` is a constant on purpose (the course image is amd64-only) | Kept, and documented with `# check=skip=` plus a comment |
| 8 | **Process error.** A stray `docker run alpine:3 …` in a verification command pulled `alpine:3` (about 8 MB) from Docker Hub **without the owner's approval** | My mistake: an unneeded command was included | Disclosed to the owner straight away, and the image was removed. It mounted only an empty cache volume and ran `true`, so nothing was changed. |

## Phase H preparation (2026-12-15, after the owner approved naming, baseline and agent image)
- **Naming and SemVer.** Project and folder `clinic-modernization`. Compose project `clinic-modernization`. Images `clinic-api:0.1.0`, `clinic-web:0.1.0`, `clinic-api-test:0.1.0`, `clinic-agent:0.1.0`. Go module `clinic-modernization/backend`, npm package `clinic-web@0.1.0`. `VERSION` file. Tag `v0.1.0`.
- **Least-privilege test account** ([ADR-0010](../architecture/decisions/0010-least-privilege-test-account.md)). Integration tests used MySQL root before. They now use `workbench_it`, and a new test proves it can't read demo data. The volume was re-initialized from scratch, and pre-rename Docker leftovers (old volume and `clinic-workbench/*` images, all synthetic and created in this session) were removed.
- **Agent image** ([ADR-0009](../architecture/decisions/0009-coding-agent-container.md)). `clinic-agent:0.1.0` extends the course image, pinned by digest. Inspection found the course image is amd64-only, Debian 13, runs as root, and its entrypoint persists `/claude-auth/.credentials.json`. It has Claude Code 2.1.209, Debian Node 20 (too old for Angular 22), and no Go or MySQL client. The image adds Go 1.27.5, Node 26.15.0 and mariadb-client. Validated with `scripts/validate-agent-container.sh`: 19/19 PASS.
- **Baseline frozen** at [evaluations/baseline-v0.1.0/](../../evaluations/baseline-v0.1.0/README.md): 75 tests (37 Go, 26 Angular, 12 integration). The earlier 74-test run predates the extra isolation test.

## Agent Dockerfile consolidation (2026-12-16, approved by the owner)
- **Order of events.** The agent image `clinic-agent:0.1.0` (`infrastructure/agent/Dockerfile`) was created at `v0.1.0`, before the Module 1 exercise asked for the course starter. The starter `module_1/Dockerfile` was then copied unmodified (`403bcc4`) and adapted as a standalone non-root image (`0ca3357`).
- **Decision.** Keep one agent Dockerfile, at the repository root, built on the pinned course image so the harness and `claude-auth` login persistence are kept ([ADR-0009 amendment](../architecture/decisions/0009-coding-agent-container.md)). `infrastructure/agent/Dockerfile` and its `.dockerignore` were removed. `Dockerfile.dockerignore` keeps the build context empty. Image tag bumped to `clinic-agent:0.2.0`; `0.1.0` is kept for the baseline.
- **Lint.** `docker build --check --platform linux/amd64 .` reports one warning, `InvalidBaseImagePlatform` (the course image is amd64-only on an arm64 host). The `v0.1.0` agent Dockerfile gives the same warning, so it is not new.
- **Results.** `docker compose --profile agent build agent` succeeded. `scripts/validate-agent-container.sh`: 19/19 PASS (Go 1.27.5, Node 26.15.0, npm 11.21.3, Claude Code 2.1.209). `scripts/validate.sh --integration`: 9/9 steps PASS (Angular 26 passed, MySQL integration 12 passed, all Go packages ok).

## Verified behaviours (manual, through the running stack)
- `/health` 200, `/ready` 200, `/api/v1/patients/0` 400, `/api/v1/patients/999999` 404, `page_size=500` 400, `POST` 405.
- Patient 2 charts: Volume 1 in `Records Room C (Archive) → Cabinet 1 → Drawer 1 → File 1`, Volumes 2–3 in Records Room A.
- `docker compose down` then `up`: the volume persists, the init scripts don't re-run, and the counts are unchanged.
- API SIGTERM: logs `shutdown signal received` then `server stopped`.
- MySQL port 3306 isn't reachable from the host. `data_net` has `internal=true`.
- The API runs as `nonroot` and the frontend as UID 101, both with read-only root filesystems.

## Unverified / assumptions
- The real clinic database engine, version and schema.
- The chart-volume model (one volume per slot) against the real records-room workflow.
- All Bahmni/OpenMRS endpoint details ([integration doc](../integration/bahmni-openmrs.md)).
