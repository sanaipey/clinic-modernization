# Reserved future features (LaunchCode agentic engineering tasks)

These three features are **intentionally not implemented** in the starter. Structured,
governed AI agents will attempt them during the LaunchCode program. Each has acceptance
criteria and a proposed evaluation method, so attempts can be compared fairly
(baseline vs improved workflow).

Starting point for every attempt: the tagged starter commit (see
[../launchcode/project-description.md](../launchcode/project-description.md)).

Common gates for all three: `scripts/validate.sh --integration` passes, no new
`gofmt`/`go vet` findings, no secrets committed, the synthetic-data banner remains, and
logs contain no patient data (the existing `TestLogsExcludePatientData` must keep passing).

---

## Feature 1 — Advanced patient and physical chart search

**Goal:** a receptionist finds a returning patient and their physical chart quickly.

Scope: backend endpoint (for example `GET /api/v1/patients/search?q=…&page=…`) plus a UI search
form. Searchable by:
- patient name (case-insensitive, partial)
- legacy patient ID
- phone number
- chart number (including historical chart numbers is a stretch goal)

### Acceptance criteria
1. Matching synthetic patients are returned, paginated (same `meta` shape as the list endpoint).
2. Legacy identifiers remain visible in results.
3. Each result links to the patient record and its physical chart location.
4. Empty and invalid input is rejected with 400 (for example blank, too short, over max length, control characters).
5. A query with no matches returns 200 with an empty list and a clear UI empty state.
6. Name matching is case-insensitive. `mary wanjiku` finds `Mary Wanjiku` and `MARY WANJIKU` (seed patients 11–15).
7. Queries are parameterized. No string-concatenated SQL. `LIKE` wildcards in user input are escaped.
8. Automated tests cover normal and edge cases (unit, MySQL integration and Angular).

### Evaluation method
- **Hidden (holdout) test suite** run after the attempt: known queries against the deterministic seed with expected result IDs.
- Security checks: SQL injection payloads and wildcard abuse (`%`, `_`) are handled.
- Performance smoke check: p95 latency on 1,000 patients, and an index-usage review (`EXPLAIN`).
- Rubric: correctness, test quality, code-structure fit, UX states, accessibility.

---

## Feature 2 — Bahmni interoperability and migration reconciliation (mock)

**Goal:** prove the integration and reconciliation logic without touching any real system.

Scope: a read-only adapter interface plus a **mock** Bahmni/OpenMRS HTTP service with synthetic data. See [../integration/bahmni-openmrs.md](../integration/bahmni-openmrs.md).

### Acceptance criteria
1. A legacy patient identifier maps to a simulated OpenMRS UUID.
2. The corresponding synthetic target patient can be retrieved through the adapter.
3. Missing records and identifier mismatches are detected and reported.
4. A reconciliation result is produced: counts, matched, missing, mismatched, rejected.
5. Timeouts and 5xx service errors are handled (bounded retries, clear error results).
6. Automated integration tests cover successful and unsuccessful scenarios.
7. **No production or external system is contacted.** Tests use a local mock only.
8. **No clinical records are modified** (read-only adapter).

### Evaluation method
- Holdout scenarios injected into the mock (for example a UUID mismatch, a duplicate in the target, a slow response).
- Static check that the adapter has no write methods and that no non-local hosts are configured.
- Rubric: correctness of the reconciliation report, error-handling coverage, separation of concerns (adapter behind an interface).

---

## Feature 3 — Authentication, authorization and audit logging

**Goal:** only authorized staff can retrieve patient and chart data, and every access decision is recorded.

### Acceptance criteria
1. Unauthenticated requests to patient and chart endpoints return 401. `/health` stays public.
2. Authenticated users receive only the permissions of their role (for example `receptionist` may view demographics and chart locations, while `records_clerk` may view chart locations only).
3. Authorization is enforced **in the backend** (UI hiding alone isn't enough).
4. Unauthorized record access returns 403.
5. Every access decision (allow or deny) is written to an audit log: who, what action, which resource **ID**, decision, time, request ID.
6. Audit and application logs exclude sensitive patient data (names, phone numbers, national IDs).
7. Positive and negative authorization tests pass (role × endpoint matrix).

### Evaluation method
- Holdout authorization matrix tests, including token tampering, expired tokens and a missing role.
- Log inspection test: no PHI in audit lines.
- Review against [roadmap §AI Zero Trust](roadmap.md): deny-by-default, least privilege.
- Rubric: security correctness, test completeness, clarity of the policy definition.

---

## What "not implemented" means today (verified)
- `GET /api/v1/patients/search` → handled as patient ID `"search"` and returns **400**, covered by `TestReadOnlyAndUnknownRoutes`.
- No auth middleware exists. All endpoints are open on loopback.
- No Bahmni adapter code exists.
