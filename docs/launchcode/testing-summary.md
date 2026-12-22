# Automated testing summary (starter baseline)

**Recorded:** 2026-12-15, on macOS arm64 with Docker 29.9.2 and Compose v5.6.1.
**Command:** `scripts/validate.sh --integration`. Result: **all 9 steps PASS, 75 tests**.
Frozen baseline with raw logs: [evaluations/baseline-v0.1.0/](../../evaluations/baseline-v0.1.0/README.md).

| Step | Tool | Result |
|---|---|---|
| Go formatting | `gofmt -l` | PASS (0 files) |
| Go static analysis | `go vet ./...` and `go vet -tags=integration ./...` | PASS |
| Go build | `go build ./...` (Go 1.27.3 host) | PASS |
| Go unit tests | `go test -count=1 ./...` | **PASS: 37 tests (47 including subtests)** |
| Frontend install | `npm ci` (Node 26.15.0 container) | PASS |
| Angular unit tests | `ng test --watch=false` (Vitest 5 + jsdom) | **PASS: 26 tests in 6 files** |
| Angular production build | `ng build` | PASS: 292.7 kB raw, 79.8 kB transferred |
| MySQL integration tests | `go test -tags=integration` against `mysql:8.4.13` | **PASS: 12 tests** |

**Update 2026-12-22.** The table records the `v0.1.0` run. Since then an agent smoke test added `backend/internal/logging/logging_test.go`, so Go unit tests are now **39 (55 including subtests)**, all passing, and the total is **77** ([evidence](../../evaluations/smoke-tests-2026-12-22/README.md)).

Plus manual end-to-end checks through the running stack (curl and browser): all endpoints
gave the expected status codes, the UI rendered on desktop and mobile widths, there were no
console errors after the CSP fix, data persisted across `docker compose down`/`up`, and the
API shut down gracefully.

## Unit tests (mocks/fakes, no database)
These use `repository/memory`, an in-memory fake. They prove HTTP, service and validation
behaviour, **not** SQL correctness.

| Area | What a pass confirms |
|---|---|
| `httpapi` | `/health` stays 200 when the DB is down. `/ready` is 200 or 503. Patient list defaults and custom pagination. Invalid pagination → 400. Patient found, not found → 404, invalid IDs → 400. Multiple chart volumes across rooms with correct display paths. Empty visits → `[]`. Repository errors → generic 500 with no leak. Request timeout → 503. Non-GET → 405. Unknown route → 404. Security headers and request ID. **Logs contain no patient data.** Panic recovery. |
| `service` | Pagination math, including past the last page. Not-found rules for charts and visits. Errors wrap and propagate. |
| `validation` | Strict ID parsing (rejects `0`, `-1`, `007`, `1e3`, overflow…). Page bounds. |
| `config` | Required secrets, invalid values rejected, password never appears in `String()` or errors. |
| `seed` | **Byte-identical output for the same seed.** The committed seed file equals the generator output. Referential integrity, synthetic ID prefixes, uniqueness. All required edge cases present. |

## Integration tests (real MySQL)
These run inside the private `data_net` as the least-privilege `workbench_it` account
([ADR-0010](../architecture/decisions/0010-least-privilege-test-account.md)) and create
throwaway `workbench_it_*` databases.

| Test | What a pass confirms |
|---|---|
| `TestInitializationAppliedMigrationsAndSeed` | Schema and seed apply cleanly. Row counts match the generator. Tables are utf8mb4. |
| `TestInitializationIsRepeatable` | Two fresh initializations produce identical table checksums |
| `TestForeignKeyConstraints` | Orphans are rejected (1452) and referenced deletes are rejected (1451) |
| `TestUniqueIdentifierConstraints` | Duplicate legacy ID, chart number, volume number, filing slot or physical address are rejected (1062) |
| `TestCheckConstraints` | `needs_review` without a reason, DOB after registration, and volume 0 are rejected (3819) |
| `TestStore*` (5 tests) | The real SQL returns correct pages, historical identifiers, multi-volume charts across rooms, empty visit lists and summary counts |
| `TestRuntimeAccountIsReadOnly` | The API's DB account can SELECT, and INSERT, UPDATE and DELETE are **denied** (1142) |
| `TestTestAccountCannotReadDemoDatabase` | The test account can't SELECT from or DELETE in the demo database (1142) |

## Agent container validation
`scripts/validate-agent-container.sh` runs `scripts/agent-selfcheck.sh` inside the `clinic-agent` image (0.1.0 at the baseline, 0.2.0 since the Dockerfile consolidation).
Result: **all 19 checks PASS**. It covers sandbox boundaries, the course harness, the toolchain,
and Go unit, MySQL integration and Angular tests run by the agent
([runbook](../runbooks/agent-container.md#4-validate-the-container)).

## Not covered yet (known gaps)
- No browser end-to-end tests (for example Playwright). UI checks so far are component tests plus manual browser verification.
- No load or performance tests.
- No automated accessibility audit (axe). Accessibility is by construction (semantic HTML, labels, contrast) and has been manually reviewed only.
- CI pipelines are not set up (planned for a later module).
