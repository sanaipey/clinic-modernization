# Reserved future features (LaunchCode agentic engineering tasks)

These features are **intentionally not implemented** in the starter. Structured,
governed AI agents will attempt them during the LaunchCode program. Each has acceptance
criteria and a proposed evaluation method, so attempts can be compared fairly
(baseline vs improved workflow).

| # | Feature | Integration phase | Status |
|---|---|---|---|
| 1 | Advanced patient and physical chart search | — | Not implemented |
| 2 | Bahmni interoperability and migration reconciliation (mock) | **Phase 1**: mock integration | Not implemented |
| 3 | Authentication, authorization and audit logging | — (prerequisite for Phase 2's UI and Phase 3) | Not implemented |
| 4 | Actual Bahmni/OpenMRS sandbox interoperability | **Phase 2**: actual Bahmni | Not implemented (added after `v0.1.0`) |
| 5 | Cloud infrastructure foundation | **Phase 3**: cloud | Not implemented (added after `v0.1.0`) |

Features 1–3 are the original three recorded in the frozen
[`v0.1.0` baseline](../../evaluations/baseline-v0.1.0/README.md). Features 4 and 5 were
added afterwards to extend the Bahmni work from simulated to **real** interoperability
([ADR-0011](../architecture/decisions/0011-phased-bahmni-interoperability.md),
[phased roadmap](../integration/bahmni-openmrs.md#phased-roadmap)).
Suggested order: 1 → 2 → 3 → 4 → 5. Features 1 and 2 are independent of each other.

Starting point for every attempt: the tagged starter commit (see
[../launchcode/project-description.md](../launchcode/project-description.md)).

Common gates for all features: `scripts/validate.sh --integration` passes, no new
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

**Integration Phase 1.** **Goal:** prove the integration and reconciliation logic without touching any real system, and build the adapter that Phase 2 (Feature 4) will point at a real Bahmni.

Scope: a read-only Go adapter using the supported OpenMRS REST or FHIR R4 API, behind an interface, plus a **mock** Bahmni/OpenMRS HTTP service with synthetic data. The mock is **kept permanently** as the repeatable test double, even after Feature 4. See [../integration/bahmni-openmrs.md](../integration/bahmni-openmrs.md#phase-1-mock-integration-repeatable-automated-testing).

### Acceptance criteria
1. A legacy patient identifier maps to a simulated OpenMRS UUID.
2. The corresponding synthetic target patient can be retrieved through the adapter.
3. Missing records and identifier mismatches are detected and reported.
4. A reconciliation result is produced: counts, matched, missing, mismatched, rejected.
5. Timeouts and 5xx service errors are handled (bounded retries, clear error results).
6. Automated integration tests cover successful and unsuccessful scenarios.
7. **No production or external system is contacted.** Tests use a local mock only.
8. **No clinical records are modified** (read-only adapter).
9. The adapter is configured entirely from settings (base URL, credentials, timeouts), so pointing it at the Phase 2 sandbox needs **no code change**.
10. The adapter refuses to start if its configured host isn't on an allow-list of mock or sandbox hosts.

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

## Feature 4 — Actual Bahmni/OpenMRS sandbox interoperability

**Integration Phase 2.** **Goal:** demonstrate **real** healthcare interoperability. Feature 2's adapter talks to an actual Bahmni/OpenMRS server through its supported APIs, authenticates, and reconciles patients. Everything runs in a sandbox that holds **only synthetic data**.

Scope: see [../integration/bahmni-openmrs.md](../integration/bahmni-openmrs.md#phase-2-actual-bahmni-integration-end-to-end-interoperability).
**Requires:** Feature 2. Feature 3 before the UI part (criterion 8).
**Needs separate approval before starting:** downloading and running Bahmni Lite (large images, significant memory), and the synthetic-data loader that writes to the sandbox.

### Acceptance criteria
1. A Bahmni Lite sandbox runs as a **separate** Docker Compose project and network, from Bahmni's official distribution, with its version and image digests pinned and recorded.
2. The sandbox contains **exclusively synthetic patients**, loaded from this repository's deterministic generator through supported APIs. A check confirms that every patient identifier in the sandbox carries a synthetic prefix.
3. The **same** adapter from Feature 2 connects to the sandbox by configuration only. The adapter's code has no sandbox-specific branches.
4. Authentication works with a dedicated, view-only service account. Wrong or missing credentials and insufficient privileges give clean 401/403 results, and credentials are never committed or logged.
5. Every "Documented (to verify)" capability in the integration design is checked and relabelled **Verified (version, date)** or corrected.
6. A reconciliation run (MySQL legacy vs Bahmni sandbox) produces a report that matches the expected result computed from the seed, including deliberately introduced mismatches.
7. Real sandbox responses are captured as **contract fixtures**. The Feature 2 mock serves them, and the default test suite still passes without the sandbox running.
8. The Angular interface shows the latest reconciliation results (summary counts, per-patient status, OpenMRS UUID next to the legacy ID and chart number). It's read-only, served from stored results, and only for authenticated users (Feature 3).
9. End-to-end tests run with an opt-in build tag and script (proposed `bahmni_e2e`, `scripts/test-bahmni-e2e.sh`). `scripts/validate.sh` stays runnable without Bahmni.
10. **No production or clinic system is contacted.** The host allow-list rejects any non-sandbox host, and a test proves it.

### Evaluation method
- Run the end-to-end suite against a freshly reset sandbox twice. Results must be identical (repeatability).
- Holdout: introduce mismatches directly in the sandbox (through the API), then check the report finds exactly those.
- Negative security tests: wrong password, view-only role attempting a write, non-allow-listed host.
- Rubric: interoperability correctness, verified-vs-documented accuracy, mock/sandbox contract agreement, security of credential handling.

---

## Feature 5 — Cloud infrastructure foundation

**Integration Phase 3.** **Goal:** prepare a **private**, secured cloud deployment of the synthetic demo, defined entirely as code.

Scope: [roadmap §3](roadmap.md#3-cloud-infrastructure-phase-3-of-the-integration-roadmap). Google Cloud Platform is the planned provider.
**Requires:** Features 2–4 (proven containers and configuration) and Feature 3 (no unauthenticated access in the cloud).
**Needs separate approval before starting:** creating any cloud project, billing, or resources. `terraform apply` is always a human-approved step.

### Acceptance criteria
1. All infrastructure is defined in Terraform under `infrastructure/terraform/`, with remote state, pinned provider versions, and `terraform validate`, `fmt -check` and Checkov passing.
2. Network isolation: private network and subnets, no public database endpoint, egress restricted, and the application reachable only through an authenticated entry point (no open public access).
3. IAM is least-privilege: one service identity per workload, no long-lived keys (workload identity), and no humans holding project owner for day-to-day work.
4. Secrets live in a secrets manager and are injected at runtime. None are in Terraform state outputs, images or the repository.
5. Observability: structured logs, metrics and health checks for every service, and dashboards or alerts for availability and error rate. No patient data in any telemetry.
6. Kubernetes is used **only where justified** (with RBAC and NetworkPolicies if used). The choice is recorded in an ADR against simpler managed alternatives.
7. Images are scanned and pinned by digest, and a CI security gate blocks deployment on critical findings.
8. A documented, tested `terraform destroy` path, and a cost estimate recorded before the first apply.
9. **Synthetic data only.** The deployment can't be pointed at a real clinic database or production Bahmni.

### Evaluation method
- Static checks: `terraform validate`, `tflint`, Checkov, and the policy-as-code rules all pass.
- Plan review: a `terraform plan` reviewed by a human against criteria 2–4 before any apply.
- Post-deploy checks (if approved): no public IPs on data services, IAM bindings match the documented matrix, secrets not readable by unrelated identities.
- Rubric: security posture, reproducibility, cost awareness, operational readiness.

---

## What "not implemented" means today (verified)
- `GET /api/v1/patients/search` → handled as patient ID `"search"` and returns **400**, covered by `TestReadOnlyAndUnknownRoutes`.
- No auth middleware exists. All endpoints are open on loopback.
- No Bahmni adapter code, mock OpenMRS service, Bahmni sandbox or cloud infrastructure code exists.
