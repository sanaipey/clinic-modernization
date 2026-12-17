# Repository summary: Clinic Modernization & Bahmni Integration Workbench

> Synthetic data only. Not for clinical use. This is a demonstration codebase, not production software.

## Purpose

This is a **read-only companion app** that models an outpatient clinic's legacy patient
registration and paper-chart retrieval workflow. It lays the groundwork for migrating the
clinic to **Bahmni/OpenMRS**. It is also the **Target Codebase** for the LaunchCode Agentic
Engineer program: governed AI coding agents will work on it, and three features
(search, Bahmni integration, auth/audit) are deliberately left unbuilt for them.

**Stack:** Go 1.27 REST API (stdlib `net/http`, `database/sql`, one third-party module:
`go-sql-driver/mysql`) · Angular 22 standalone/zoneless SPA served by nginx · MySQL 8.4 LTS
· Docker Compose. Current version: `VERSION` (images `clinic-api:0.1.0`, `clinic-web:0.1.0`,
`clinic-agent:0.2.0`).

## Top-level layout

```
.
├── backend/          Go API, seed generator, unit + integration tests, Dockerfile
├── frontend/         Angular SPA, nginx.conf, Dockerfile
├── database/         SQL schema, generated synthetic seed, DB-user init script
├── scripts/          Validation, integration tests, DB reset, frontend helper, agent checks
├── docs/             Architecture, ADRs, schema, integration designs, requirements, runbooks, course docs
├── evaluations/      Frozen v0.1.0 baseline plus future agent-evaluation results
├── infrastructure/   agent/empty.env (masks .env inside the agent container)
├── demo/             Reserved for real screenshots and walkthroughs
├── Dockerfile        clinic-agent image (coding-agent container)
├── Dockerfile.dockerignore  Keeps the agent build context empty
├── compose.yaml      Full local stack plus `test` and `agent` profiles
├── .env.example      Environment template (copy to .env, which is git-ignored)
├── VERSION           Current SemVer version
├── README.md         Project overview, quick start, testing, security boundaries
└── setup.md          (untracked) How to run the coding agent safely, with verification output
```

## Key files and directories

### Root

| File | Purpose |
|---|---|
| `README.md` | Main entry point: business problem, what's implemented, architecture diagram, pinned stack, quick start, test commands, security boundaries, limitations. |
| `compose.yaml` | Services: `mysql`, `api`, `frontend` (default); `integration-tests` (profile `test`); `agent` (profile `agent`). Networks: `edge_net` (frontend↔api), `data_net` (internal, no internet; api/tests/agent↔mysql), `agent_net` (internet egress for the agent only). Host ports bind to 127.0.0.1 only. MySQL has no host port. Containers are hardened (non-root where possible, read-only FS, `cap_drop: ALL`, `no-new-privileges`). |
| `Dockerfile` | Builds `clinic-agent:0.2.0`: the LaunchCode course image (pinned by digest) plus Go 1.27.5, Node 26.15.0 and mariadb-client, copied from digest-pinned official images. It keeps the course image's Claude Code harness, entrypoint and root user. A build-time check fails if anything is missing. |
| `Dockerfile.dockerignore` | Empty build context, so no repo files (including `.env`) get into the agent image. |
| `.env.example` | Template for the MySQL root password, the `workbench_app` (SELECT-only) and `workbench_it` (test-only) accounts, API tuning settings and host ports. |
| `.gitignore` / `.dockerignore` | Exclude secrets, `.cache/`, Go/Angular build output, `node_modules`, DB dumps. |
| `setup.md` | Untracked. Baseline agent-container setup for course Module 1: build/run steps, mount and network table, persistent vs. ephemeral paths, boundary-verification output, and provisional security decisions. |

### `backend/` — Go API

| Path | Purpose |
|---|---|
| `cmd/api/main.go` | API entry point: config, logging, DB pool, HTTP server, graceful shutdown. |
| `cmd/seedgen/main.go` | Deterministic synthetic-data generator that writes `database/seeds/002_synthetic_seed.sql`. |
| `internal/config` | Reads `WORKBENCH_*` environment variables (ports, timeouts, pool sizes). Has tests. |
| `internal/domain` | Core types. Imports nothing else from the project. |
| `internal/httpapi` | Routing, handlers, middleware (recover → request ID → timeout → logging → security headers), JSON envelopes and errors. Tests include `TestLogsExcludePatientData`. |
| `internal/service` | Use cases: pagination and not-found rules for patients, charts and visits. |
| `internal/repository` | Repository interfaces (the extension point), with `mysql/` (parameterized SQL plus `integration_test.go`) and `memory/` (fakes and fixtures for unit tests). |
| `internal/validation` | Input validation (IDs, pagination). |
| `internal/logging` | `log/slog` setup. Logs route patterns only, never patient data. |
| `internal/seed` | Seed generation logic and SQL emission. Has determinism tests. |
| `Dockerfile` | Multi-stage build: `runtime` (distroless nonroot) and `test` (integration-test runner). |

Endpoints: `/health`, `/ready`, `/api/v1/summary`, `/api/v1/patients` (paginated),
`/api/v1/patients/{id}`, `/{id}/charts`, `/{id}/visits`. Non-GET methods return 405.

### `frontend/` — Angular SPA

| Path | Purpose |
|---|---|
| `src/app/app.ts`, `app.routes.ts`, `app.config.ts` | Root component, routes, providers. |
| `src/app/core/` | `api.service.ts` (HTTP client), `models.ts` (API types), `loadable.ts` (loading/error state helper). |
| `src/app/features/` | `dashboard/`, `patients/` (list and detail with chart retrieval path and visits), `not-found.ts`. |
| `src/app/shared/` | Formatting, status badge, location-path helpers. |
| `*.spec.ts` | Vitest + jsdom tests (26). |
| `nginx.conf` | Serves the SPA and proxies `/api/*` and `/ready` to the API. |
| `proxy.conf.json` | Dev-server API proxy. |
| `Dockerfile` | Node build stage, then an unprivileged nginx runtime. |

### `database/`

| Path | Purpose |
|---|---|
| `migrations/001_schema.sql` | MySQL schema: patients, identifier history, charts, chart volumes, filing locations, visits, staff, providers, next of kin. Includes constraints, indexes and utf8mb4. |
| `seeds/002_synthetic_seed.sql` | Generated synthetic data (1,000 patients, 1,011 charts, 1,465 volumes, 3,345 visits, 1,840 filing slots). |
| `init/003_app_user.sh` | Creates `workbench_app` (SELECT only) and `workbench_it` (only `workbench_it_*` databases). |

These run once, in name order, when the `mysql_data` volume is empty.

### `scripts/`

| Script | Purpose |
|---|---|
| `validate.sh [--integration]` | Runs every check in one command: Go vet, build and tests, plus Angular tests and build. `--integration` adds the MySQL integration tests. |
| `test-integration.sh` | Runs the MySQL integration tests on `data_net` using throwaway `workbench_it_*` databases. |
| `frontend.sh` | Runs npm or Angular CLI commands in a pinned Node container, mounting only `frontend/`. No Node needed on the host. |
| `reset-synthetic-db.sh [--yes]` | Destroys and re-seeds only the `clinic_modernization_mysql_data` volume, with safety guards. |
| `validate-agent-container.sh` | From the host, runs `agent-selfcheck.sh` inside the agent container. |
| `agent-selfcheck.sh` | Inside the agent container: checks sandbox boundaries (mounts, absent host paths, no Docker socket), the toolchain, and that the repo's checks run. |

### `docs/`

| Path | Purpose |
|---|---|
| `architecture/overview.md` | Context, runtime components, request flow, backend layering, network design, persistence, modernization strategy. |
| `architecture/decisions/` | ADRs 0001–0010: Go backend, Angular frontend, MySQL as the synthetic legacy source, PostgreSQL reserved, Bahmni as system of record, integration only via supported APIs, read-only first release, two-network Compose topology, coding-agent container, least-privilege test account. |
| `database/schema.md` | Schema reference and ERD. |
| `integration/` | Designs (not implemented) for Bahmni/OpenMRS integration and legacy migration ETL. |
| `requirements/` | `future-features.md` (the three reserved agent tasks, with acceptance criteria and evaluation methods) and `roadmap.md` (agentic engineering and AI Zero Trust). |
| `runbooks/` | `local-development.md` (operations) and `agent-container.md` (agent sandbox operation, and what is enforced versus instruction-only). |
| `launchcode/` | Course docs: project description, testing summary, evidence log. |

### `evaluations/`

`baseline-v0.1.0/` is the frozen record of the starter at tag `v0.1.0`: README and logs
(Go unit test JSONL, integration validation, agent-container validation). Later
agent-workflow runs are added as new folders and never overwrite the baseline.

## Tests

There are 75 automated tests: 37 Go unit (in-memory fakes, no DB), 12 MySQL integration and
26 Angular. Run them with `scripts/validate.sh --integration`.

## Reserved (unbuilt) features

1. Patient and physical-chart search.
2. Bahmni/OpenMRS integration.
3. Authentication, authorization and audit logging.

## Notes and inconsistencies found

- `README.md`'s layout section says `infrastructure/agent/` holds the coding-agent
  Dockerfile. That Dockerfile was merged into the root `Dockerfile` (commit `9183978`), and
  `infrastructure/agent/` now contains only `empty.env`.
- `README.md` calls `demo/` "empty by design", but it contains a `README.md`.
- `setup.md` is untracked on branch `chore/course-starter-dockerfile`. Its smoke-test section
  (Steps 5–6) is still marked pending.
- `frontend/dist/` and `frontend/node_modules/` exist locally but are git-ignored. They make
  up most of the ~21.5k files on disk.
