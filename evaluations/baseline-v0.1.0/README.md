# Baseline v0.1.0: Target Codebase state before any agentic engineering work

| | |
|---|---|
| **Recorded** | 2026-12-15 (UTC), on the project owner's Mac |
| **Git tag** | `v0.1.0` (the commit that adds this file) |
| **Version file** | [`VERSION`](../../VERSION) = `0.1.0` |
| **Status** | Frozen. **Do not edit.** Later results go in new, dated folders next to this one. |

This file records what the codebase **is** and what was **actually verified** at `v0.1.0`.
It is the reference point for LaunchCode comparisons.

**What this baseline is not.** It contains no agent-workflow measurements: no task success
rates, quality scores, cost or latency figures. Those come from future agent runs against
this tag and will be recorded separately. The only timings below are wall-clock durations
of the check scripts, read from log timestamps.

---

## 1. Architecture and technology stack

```mermaid
flowchart LR
  B[Browser] -->|127.0.0.1:8080| F["frontend: clinic-web:0.1.0<br/>nginx, Angular static files"]
  F -->|"/api/*, /ready (edge_net)"| A["api: clinic-api:0.1.0<br/>Go REST, read-only"]
  A -->|"SELECT-only account (data_net, internal)"| M[("mysql:8.4.13<br/>volume clinic_modernization_mysql_data")]
  T["integration-tests: clinic-api-test:0.1.0<br/>(profile test)"] -.->|"workbench_it account"| M
  G["agent: clinic-agent:0.1.0<br/>(profile agent)"] -.->|"data_net"| M
  G -->|"agent_net: internet egress"| I((Internet))
```

| Layer | Technology | Pinned version |
|---|---|---|
| Backend | Go stdlib `net/http`, `database/sql`, `log/slog` | Go 1.27 (`golang:1.27.5-alpine` build image) |
| DB driver | `github.com/go-sql-driver/mysql` | v1.11.0 |
| Database | MySQL Community Server LTS | `mysql:8.4.13` |
| Frontend | Angular (standalone, signals, zoneless), TypeScript | 22.3, TypeScript ~6.0 |
| Frontend tests | Vitest + jsdom | Vitest 5 |
| Build-time Node | Node.js | `node:26.15.0-alpine` |
| Web server | nginx unprivileged | `nginxinc/nginx-unprivileged:1.30.6-alpine` |
| API runtime | distroless static, nonroot | `gcr.io/distroless/static-debian12:nonroot` |
| Coding agent | LaunchCode course image + Go 1.27.5, Node 26.15.0, mariadb-client | base pinned by digest `sha256:afc0e932…858b2a` |

Architecture details: [docs/architecture/overview.md](../../docs/architecture/overview.md) ·
schema and ERD: [docs/database/schema.md](../../docs/database/schema.md) ·
decisions: [ADR 0001–0010](../../docs/architecture/decisions/).

### Images built for this baseline (local only, not pushed to any registry)

| Image | Image ID | Platform |
|---|---|---|
| `clinic-api:0.1.0` | `sha256:451d9682745753dc5ce5250238510fb563ce6cea893636c4b1930368e1349ba7` | linux/arm64 |
| `clinic-web:0.1.0` | `sha256:50a4a07c9ccdfe514737656d68043df8c1c30cd30bdfbac746275e1482939a73` | linux/arm64 |
| `clinic-api-test:0.1.0` | `sha256:645969d30dccb7e7a2dcdda566aa33463d280c43a63b77ded3212da1d4297822` | linux/arm64 |
| `clinic-agent:0.1.0` | `sha256:29f441ab4557ab3ddb79d53def12dc9836c5c1b87c075590fdd71000a7f63fa2` | linux/amd64 |
| `mysql:8.4.13` | repo digest `sha256:2eefa37102820b382a2655dd5f0d3c237dc9e7101881cf8606f0552b134676ac` | |

Image IDs change on every rebuild, even from the same source. They identify *these*
builds; they aren't expected to be reproduced byte-for-byte.

### Host environment
macOS 27.2 (arm64), Docker 29.9.2, Docker Compose v5.6.1, host Go 1.27.3 (used by
`scripts/validate.sh` for Go steps, with `GOTOOLCHAIN=local`). No Node.js or MySQL client
on the host; those run in containers.

## 2. Implemented features (verified)

| Area | Feature |
|---|---|
| Database | Schema `001_schema.sql`: `patients`, `patient_identifier_history`, `patient_charts`, `chart_volumes`, `chart_locations`, `visits`, `staff`, `providers`, `next_of_kin`, `schema_migrations`. Primary keys, foreign keys (ON DELETE RESTRICT), unique and CHECK constraints, indexes, utf8mb4. |
| Synthetic data | Deterministic generator (seed `20261214`). Committed SQL is verified against the generator by a test. |
| API | `GET /health`, `/ready`, `/api/v1/summary`, `/api/v1/patients` (paginated), `/api/v1/patients/{id}`, `/{id}/charts`, `/{id}/visits`. Read-only. Validation, consistent JSON envelopes, request IDs, timeouts, graceful shutdown, structured logs without patient data. |
| UI | Synthetic-data banner. Dashboard (counts and status), paginated patient directory, patient record with chart volumes, physical retrieval path (`Records Room A → Cabinet 2 → Shelf 4 → File 18`) and visit history. Loading, empty and error states. Responsive. |
| Runtime | Docker Compose, project `clinic-modernization`. Two private networks plus an agent egress network. Ports bound to loopback only, and no MySQL host port. Non-root, read-only, capability-dropped app containers. Persistent named volume. Health checks. |
| DB accounts | `workbench_app`: SELECT on the demo database (API runtime). `workbench_it`: only `workbench_it_*` databases (tests and agent). Root: first-time init only. |
| Agent environment | `clinic-agent:0.1.0`, compose profile `agent`. `/workspace` and `claude-auth` mounts only, no Docker socket, host `.env` masked. |

Synthetic dataset, measured from the running database at this baseline:

| Measure | Count |
|---|---|
| Patients | 1,000 |
| Charts / volumes / filing slots | 1,011 / 1,465 / 1,840 |
| Visits | 3,345 |
| Charts with 2+ volumes | 322 |
| Patients without a phone number / national ID ref / visits | 198 / 136 / 86 |
| Historical patient IDs / chart numbers | 30 / 22 |
| Patients needing record review | 41 |
| Staff / providers | 15 / 8 |

## 3. Automated test results (actually executed)

**Total: 75 automated tests, all passing.**

| Suite | Kind | Tests | Result | Evidence |
|---|---|---|---|---|
| Go unit tests | in-memory fakes, no database | **37** (47 with subtests) | PASS | [logs/go-unit-tests.jsonl](logs/go-unit-tests.jsonl) |
| Angular unit tests | Vitest + jsdom | **26** in 6 files | PASS | [logs/validate-integration.log](logs/validate-integration.log) |
| MySQL integration tests | real `mysql:8.4.13` | **12** | PASS | [logs/validate-integration.log](logs/validate-integration.log) |

Plus non-test gates: `gofmt`, `go vet` (also with the `integration` tag), `go build`,
`npm ci`, and the Angular production build (292.73 kB raw / 79.81 kB estimated transfer).

**Why 75 and not 74.** The pre-commit report said 74 (37 + 26 + 11). While preparing this
baseline, the integration tests were changed to use a least-privilege account
([ADR-0010](../../docs/architecture/decisions/0010-least-privilege-test-account.md)), and
`TestTestAccountCannotReadDemoDatabase` was added to prove that account can't touch the
demo data. The full suite was then re-run. The 74-test run was before the rename and isn't
the baseline; this 75-test run is.

| Run | Command | Started (UTC) | Finished (UTC) | Exit |
|---|---|---|---|---|
| Full validation | `scripts/validate.sh --integration` | 23:11:29 | 23:12:21 | 0 |
| Go unit tests (JSON) | `go test -count=1 -json ./...` | 23:12 (approx.) | | 0 |
| Agent container | `scripts/validate-agent-container.sh` | 23:15:10 | 23:15:41 | 0 |

The durations (about 52 s and 31 s) were measured with warm Docker and dependency caches.
They are observations, not performance benchmarks. A first, cold agent-container run took
about 1 min 50 s; its log was replaced by the re-run after a fix to the self-check's output
formatting (the result was the same, all PASS).

## 4. Exact commands and what a pass confirms

All commands run from the repository root.

| Check | Command | A pass confirms |
|---|---|---|
| Everything (no DB) | `scripts/validate.sh` | All gates below except integration |
| Everything plus DB | `scripts/validate.sh --integration` | All gates below |
| Go formatting | `cd backend && gofmt -l .` (empty output) | Code is canonically formatted |
| Go static analysis | `cd backend && go vet ./... && go vet -tags integration ./...` | No suspicious constructs, and integration tests compile |
| Go build | `cd backend && go build ./...` | All packages compile |
| Go unit tests | `cd backend && go test -count=1 ./...` | HTTP status codes and envelopes, input validation, pagination, not-found and invalid IDs, multiple chart volumes, empty visit history, repository errors → safe 500, timeouts → 503, **no patient data in logs**, config secret redaction, **seed determinism** |
| MySQL integration | `scripts/test-integration.sh` | Schema and seed initialize cleanly and repeatably. Foreign key, unique and CHECK constraints are enforced by MySQL. Real SQL returns correct patients, historical IDs, multi-volume charts and locations. **The API account can't write. The test account can't read demo data.** |
| Angular tests | `scripts/frontend.sh npx ng test --watch=false` | Patient table, patient details and chart-location rendering, API service URLs and errors, loading, empty and error states |
| Angular build | `scripts/frontend.sh npx ng build` | Production bundle compiles within size budgets |
| Agent container | `scripts/validate-agent-container.sh` | Sandbox boundaries hold, the course harness is intact, and the agent can run Go, integration and Angular checks |

Per-test detail: [docs/launchcode/testing-summary.md](../../docs/launchcode/testing-summary.md).

**What a pass does not confirm:** browser end-to-end behaviour (no Playwright yet), load or
performance, automated accessibility (no axe), or anything about real clinic data or the
real legacy schema.

## 5. Known limitations

- **Not for clinical use.** Synthetic data only. Not production software.
- No authentication, authorization or audit logging (Feature 3).
- No search; browsing is paginated only (Feature 1).
- No Bahmni/OpenMRS integration; design documents only (Feature 2).
- Read-only: no create, update or delete.
- The chart-volume model (one volume per filing slot) and the whole schema are **assumptions**, not the real clinic schema.
- No CI pipelines yet (GitHub Actions and GitLab CI come in a later module).
- No browser end-to-end, load or automated accessibility tests.
- App images are built for arm64 (the host). The agent image is amd64 (emulated on Apple Silicon).

## 6. Security considerations at this baseline

**Enforced:**
- loopback-only ports
- MySQL on an internal network with no host port
- non-root, read-only, capability-dropped app containers
- SELECT-only runtime DB account (tested)
- test account confined to `workbench_it_*` (tested)
- secrets only in git-ignored `.env`
- no patient data in logs (tested)
- strict CSP and security headers
- agent container without home-directory mount, Docker socket or root DB credentials (validated)

**Accepted risks, documented and not yet mitigated:**
- no authentication, so anyone with local access to port 8080 or 8081 can read synthetic records
- no TLS (loopback only)
- the agent container runs as root, with reduced capabilities
- the agent has open internet egress
- the agent can modify any project file, including git history
- the `claude-auth` volume holds a live credential

See [ADR-0009](../../docs/architecture/decisions/0009-coding-agent-container.md) and
[docs/runbooks/agent-container.md §7](../../docs/runbooks/agent-container.md#7-instructions-versus-enforcement).

## 7. The three remaining features (unimplemented at v0.1.0)

Full specification and evaluation methods:
[docs/requirements/future-features.md](../../docs/requirements/future-features.md).

### Feature 1: Advanced patient and physical chart search
1. Matching synthetic patients are returned, paginated.
2. Legacy identifiers remain visible.
3. Results link to the patient record and physical chart location.
4. Empty or invalid input returns 400.
5. No matches returns 200 with an empty list, and the UI shows an empty state.
6. Name matching is case-insensitive.
7. Queries are parameterized, and `LIKE` wildcards are escaped.
8. Unit, integration and Angular tests cover normal and edge cases.

### Feature 2: Bahmni interoperability and migration reconciliation (mock)
1. A legacy ID maps to a simulated OpenMRS UUID.
2. The target patient can be retrieved through the adapter.
3. Missing records and ID mismatches are detected.
4. A reconciliation result is produced (matched, missing, mismatched, rejected).
5. Timeouts and 5xx errors are handled with bounded retries.
6. Integration tests cover success and failure.
7. No production or external system is contacted.
8. No clinical records are modified.

### Feature 3: Authentication, authorization and audit logging
1. Unauthenticated requests return 401 (`/health` stays public).
2. Users get only their role's permissions.
3. Authorization is enforced in the backend.
4. Unauthorized access returns 403.
5. Every decision is audit-logged (who, action, resource ID, decision, time, request ID).
6. Logs exclude sensitive patient data.
7. A role × endpoint test matrix passes.

**Verified absent at this baseline:** there is no `search` route, no Bahmni/OpenMRS client
or adapter package, and no authentication middleware in `backend/`. The full API surface is
the 7 GET routes listed in §2.

## 8. How to reproduce this baseline

```bash
git checkout v0.1.0
```

```bash
cp .env.example .env
```

Edit `.env` and replace each `change-me-*` value with a password such as the output of
`openssl rand -hex 24`.

```bash
docker compose up -d --build
```

```bash
scripts/validate.sh --integration
```

```bash
scripts/validate-agent-container.sh
```

Expect 37 + 26 + 12 tests passing and every agent self-check line `PASS`.
