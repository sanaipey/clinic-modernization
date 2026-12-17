# Clinic Modernization & Bahmni Integration Workbench

> **Synthetic Data Demonstration — Not for Clinical Use.**
> Every patient, identifier and record in this repository is artificially generated.
> This is a demonstration codebase, not production-ready clinical software.

A read-only companion application that models an outpatient clinic's **legacy patient
registration and physical paper-chart retrieval** system, as groundwork for modernizing
the clinic and moving its clinical workflows to **Bahmni/OpenMRS**.

It is also the **Target Codebase** for the LaunchCode Agentic Engineer program: a
realistic, tested application that governed AI coding agents will inspect, modify and
improve. Three features are deliberately left unbuilt for that purpose
([docs/requirements/future-features.md](docs/requirements/future-features.md)).

**Provenance:** this repository was created from scratch on 2026-12-15 with an AI coding
assistant (Claude Code). It does **not** contain or derive from the earlier Angular
prototype, and its schema is **not** the clinic's real production schema (which hasn't
been independently verified).

---

## The business problem

Receptionists at a clinic in Kenya search a legacy desktop application (identified as
MySQL/MariaDB-backed) for returning patients, find their **legacy patient ID** and
**chart number**, locate the physical **chart volumes** in the records room, and route
the patient to a provider. Pain points: a single workstation, dependence on an external
vendor, hard-to-reach historical records, slow chart retrieval, and the need to
**preserve existing identifiers** through any migration.

## What exists today (verified)

| Area | Implemented |
|---|---|
| Database | MySQL 8.4 LTS schema: patients, identifier history, charts, chart volumes, filing locations, visits, staff, providers, next of kin. PKs, FKs, unique and CHECK constraints, indexes, utf8mb4. |
| Synthetic data | Deterministic generator (fixed seed): 1,000 patients, 1,011 charts, 1,465 volumes, 3,345 visits, 1,840 filing slots, plus the required edge cases. |
| API (Go) | Read-only REST: `/health`, `/ready`, `/api/v1/summary`, `/api/v1/patients` (paginated), `/api/v1/patients/{id}`, `/{id}/charts`, `/{id}/visits`. |
| UI (Angular) | Dashboard, paginated patient directory, patient record with physical chart retrieval path and visit history. Loading, empty and error states. Responsive and accessible. |
| Runtime | Docker Compose: MySQL, API, nginx frontend. Two private networks, persistent named volume, health checks, non-root read-only containers. |
| Tests | 75 automated tests: 37 Go unit, 12 MySQL integration, 26 Angular. All passing (see [testing summary](docs/launchcode/testing-summary.md) and the frozen [v0.1.0 baseline](evaluations/baseline-v0.1.0/README.md)). |
| Agent environment | `clinic-agent:0.2.0`, built from the root [`Dockerfile`](Dockerfile): the LaunchCode course image plus Go, Node and the MySQL client. Mounts only `/workspace` and `claude-auth`, with no Docker socket ([runbook](docs/runbooks/agent-container.md)). |

## Architecture

```mermaid
flowchart LR
  B[Browser] -->|127.0.0.1:8080| F["frontend<br/>nginx (non-root)<br/>Angular static files"]
  F -->|"/api/*, /ready<br/>edge_net"| A["api<br/>Go REST (non-root, read-only FS)"]
  A -->|"SELECT-only account<br/>data_net (internal)"| M[("mysql 8.4 LTS<br/>volume: clinic_modernization_mysql_data")]
  T["integration-tests<br/>(on demand)"] -.->|data_net| M
  G["agent<br/>(on demand)"] -.->|data_net| M
```

More detail: [docs/architecture/overview.md](docs/architecture/overview.md) ·
schema and ERD: [docs/database/schema.md](docs/database/schema.md) ·
decisions: [docs/architecture/decisions/](docs/architecture/decisions/).

## Technology stack (pinned)

| Layer | Technology | Version |
|---|---|---|
| Backend | Go, `net/http` (stdlib routing), `database/sql`, `log/slog` | Go 1.27 (image `golang:1.27.5-alpine`) |
| DB driver | `github.com/go-sql-driver/mysql` | v1.11.0 (only third-party Go module) |
| Database | MySQL Community Server (LTS) | `mysql:8.4.13` |
| Frontend | Angular (standalone, signals, zoneless), TypeScript | Angular 22.3, TypeScript 6.0 |
| Frontend tests | Vitest + jsdom (Angular CLI default) | Vitest 5 |
| Node (build only) | Node.js LTS | `node:26.15.0-alpine` |
| Web server | nginx unprivileged | `nginxinc/nginx-unprivileged:1.30.6-alpine` |
| API runtime | distroless static, nonroot | `gcr.io/distroless/static-debian12:nonroot` |
| Coding agent | LaunchCode course image (pinned by digest) + Go, Node, mariadb-client | `clinic-agent:0.2.0` |

Images and the git tag follow Semantic Versioning: `clinic-api:0.1.0`, `clinic-web:0.1.0`,
`clinic-agent:0.2.0` (0.1.0 at the `v0.1.0` baseline), tag `v0.1.0`, and [`VERSION`](VERSION).

Exact frontend dependency versions are locked in `frontend/package-lock.json`, and Go
module hashes are locked in `backend/go.sum`.

## Prerequisites

- Docker Desktop (or Docker Engine) with Compose v2+. **This is the only hard requirement.**
- Optional: Go 1.27+ to run backend checks natively (otherwise they run in a container).
- Node.js is **not** needed on the host. Angular commands run in a container via `scripts/frontend.sh`.

## Quick start

```bash
cp .env.example .env
```

Edit `.env` and replace all three `change-me-*` passwords. For example, generate each one with
`openssl rand -hex 24`.

```bash
docker compose up -d --build
```

```bash
docker compose ps
```

Open <http://127.0.0.1:8080>. The first start initializes MySQL from
`database/migrations` and `database/seeds`, which takes about 20 seconds.

| URL | What |
|---|---|
| http://127.0.0.1:8080 | Web UI |
| http://127.0.0.1:8081/health | API liveness |
| http://127.0.0.1:8081/ready | API readiness (database reachable) |
| http://127.0.0.1:8081/api/v1/patients?page=1&page_size=25 | Patient list JSON |

Stop with `docker compose down`. Your synthetic data stays in the named volume.
Full operations guide: [docs/runbooks/local-development.md](docs/runbooks/local-development.md).

## Testing

```bash
scripts/validate.sh
```

```bash
scripts/validate.sh --integration
```

The first command runs every check that needs no database. The second also runs the
MySQL integration tests (Docker required).

Individual checks:

| Check | Command | Proves |
|---|---|---|
| Go unit tests | `cd backend && go test ./...` | HTTP behaviour, validation, pagination, errors, timeouts, log privacy, seed determinism (uses in-memory fakes, **no database**) |
| Go static checks | `cd backend && go vet ./... && go build ./...` | Code compiles and passes vet |
| MySQL integration | `scripts/test-integration.sh` | Real schema, constraints, repeatable initialization, real SQL, read-only DB account |
| Angular tests | `scripts/frontend.sh npx ng test --watch=false` | Rendering, API client, loading and error states |
| Angular build | `scripts/frontend.sh npx ng build` | Production bundle builds within budgets |
| Agent container | `scripts/validate-agent-container.sh` | Agent sandbox boundaries hold and the agent can run the checks above |

## Security boundaries

- **Synthetic data only.** No real patients, clinic spreadsheets, vendor exports or real ID numbers.
- **Least privilege at runtime.** The API connects as `workbench_app` with `SELECT` only. The database enforces this, and a test proves INSERT, UPDATE and DELETE are denied.
- **Least privilege for tests and agents.** Integration tests and the coding agent use `workbench_it`, which can only touch `workbench_it_*` databases (tested). The MySQL root password is never given to them.
- **Agent sandbox.** The coding agent runs in a container with only this repo and the `claude-auth` volume mounted. There's no home directory and no Docker socket, and `.env` is masked. See [what's enforced and what isn't](docs/runbooks/agent-container.md#7-instructions-versus-enforcement).
- **No public exposure.** Host ports bind to `127.0.0.1`. MySQL has no host port, and its network is `internal`.
- **Hardened containers.** Non-root users, read-only root filesystems, all Linux capabilities dropped, `no-new-privileges`.
- **Secrets.** These come from `.env`, which is git-ignored. No defaults for passwords, and secrets are never logged.
- **Privacy in logs.** The API logs route *patterns* (`GET /api/v1/patients/{id}`), never names, phone numbers, national ID references or record contents. A unit test enforces this.
- **Not production-ready.** There is no authentication or authorization yet (that's Future Feature 3), no TLS, and no audit trail.

## Current limitations

- No authentication, authorization or audit logging (reserved: Feature 3).
- No search (reserved: Feature 1). The directory is paginated browsing only.
- No Bahmni/OpenMRS integration (reserved: Feature 2). Design only: [docs/integration/](docs/integration/).
- Read-only. No create, update or delete of patients.
- The chart-volume model (one volume per filing slot) is an **assumption** still to be validated with the clinic.
- CI pipelines (GitHub Actions, GitLab CI) are not implemented yet (later course module).

## Future work

- Three LaunchCode features: [docs/requirements/future-features.md](docs/requirements/future-features.md)
- Migration (ETL) architecture: [docs/integration/legacy-migration-etl.md](docs/integration/legacy-migration-etl.md)
- Bahmni/OpenMRS integration design: [docs/integration/bahmni-openmrs.md](docs/integration/bahmni-openmrs.md)
- Agentic engineering and AI Zero Trust roadmap: [docs/requirements/roadmap.md](docs/requirements/roadmap.md)

## Repository layout

```
backend/            Go API (cmd/api, cmd/seedgen, internal/...) + Dockerfile
frontend/           Angular app + nginx.conf + Dockerfile
database/           migrations/ (schema), seeds/ (generated), init/ (read-only user)
infrastructure/     agent/empty.env (masks .env inside the agent container)
scripts/            validate, integration tests, agent-container check, safe reset, frontend helper
docs/               architecture/, database/, integration/, requirements/, runbooks/, launchcode/
evaluations/        baseline-v0.1.0/ (frozen starter baseline); later evaluation runs go alongside
demo/               reserved for real screenshots/GIF/walkthrough (README only so far)
Dockerfile          the coding-agent image (clinic-agent); Dockerfile.dockerignore keeps its context empty
compose.yaml        local stack (+ profiles: test, agent)
setup.md            how to run the coding agent safely, with verification output
VERSION             current SemVer version
```
