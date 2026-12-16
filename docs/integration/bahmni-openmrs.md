# Bahmni / OpenMRS interoperability: design and phased roadmap

> **Status: Planned. No integration code exists at `v0.1.0`.** This project has not
> deployed Bahmni and has not connected to it. The Workbench never writes to Bahmni's
> internal databases ([ADR-0006](../architecture/decisions/0006-integrate-via-supported-apis.md))
> and never contacts a production clinical system. The phased strategy is recorded in
> [ADR-0011](../architecture/decisions/0011-phased-bahmni-interoperability.md).

## Goal

Demonstrate **real healthcare interoperability**: the Workbench's Go adapter reading
patients from an actual Bahmni/OpenMRS server through its supported APIs and reconciling
them against the legacy source. This must be **safe** (synthetic data only, never a
production system) and **repeatable** (fast automated tests that don't depend on a running
Bahmni).

Two kinds of test target make that possible:

| Target | Purpose | Runs | Data |
|---|---|---|---|
| **Mock OpenMRS service** (Go `httptest`) | Repeatable automated tests of mapping, reconciliation, timeouts and errors | Every validation run and CI. Fast, no network. | Synthetic, defined in test code |
| **Bahmni Lite sandbox** (real Bahmni/OpenMRS) | End-to-end interoperability: real APIs, real authentication, real responses | On demand, through an opt-in script | **Exclusively synthetic**, loaded by us |
| Production clinic Bahmni | — | **Never contacted from this project** | Real patients |

The mock is **kept permanently**. It isn't scaffolding that the sandbox replaces.
Interoperability work needs both: the mock gives fast, deterministic regression tests, and
the sandbox proves the mock tells the truth about the real system.

## Phased roadmap

```mermaid
flowchart LR
  subgraph P1["Phase 1: Mock integration (Feature 2)"]
    A1["Go adapter<br/>(read-only, REST/FHIR)"] --> M["Mock OpenMRS<br/>httptest, synthetic"]
  end
  subgraph P2["Phase 2: Actual Bahmni (Feature 4)"]
    A2["Same Go adapter<br/>(new config only)"] --> S["Bahmni Lite sandbox<br/>synthetic patients only"]
    A2 --> UI["Angular: reconciliation view"]
  end
  subgraph P3["Phase 3: Cloud (Feature 5)"]
    T["Terraform: network isolation,<br/>IAM, secrets, observability"]
  end
  P1 -->|"adapter interface + contract fixtures"| P2 -->|"proven containers + config"| P3
```

| Phase | Backlog item | Outcome | Depends on |
|---|---|---|---|
| **1. Mock integration** | [Feature 2](../requirements/future-features.md#feature-2--bahmni-interoperability-and-migration-reconciliation-mock) | Read-only adapter, identifier mapping and reconciliation proven against a mock | — |
| **2. Actual Bahmni integration** | [Feature 4](../requirements/future-features.md#feature-4--actual-bahmniopenmrs-sandbox-interoperability) | The same adapter talks to a real Bahmni Lite sandbox. Documented capabilities become **verified**. Results appear in the UI. | Phase 1. Feature 3 (auth) before the UI view. |
| **3. Cloud infrastructure** | [Feature 5](../requirements/future-features.md#feature-5--cloud-infrastructure-foundation) | Infrastructure-as-code foundation for a private, secured cloud deployment of the synthetic demo | Phases 1–2 and Feature 3 |

### Phase 1: Mock integration (repeatable automated testing)

- **Adapter.** A Go package (proposed `internal/bahmni`) behind a `TargetPatientDirectory` interface. It is **read-only**: lookup by identifier, fetch by UUID, and list identifier types. It has no create, update or delete methods.
- **Protocol.** It uses the supported OpenMRS REST API and/or the FHIR R4 `Patient` resource. Whichever is chosen, the mock must reproduce *that* protocol's request and response shapes.
- **Mock service.** A `net/http/httptest` server with synthetic patients and UUIDs. It can inject failures: 404, 401, 429, 500, 503, slow responses and malformed JSON.
- **Configuration seam.** The adapter is built from config: base URL, credentials, timeout and retry limits. Tests point it at the mock. **Phase 2 changes only this configuration, not the adapter code.**
- **Tests.** Identifier mapping, reconciliation categories, timeouts, bounded retries and error classification. They run in `scripts/validate.sh`, with no network needed.

### Phase 2: Actual Bahmni integration (end-to-end interoperability)

**Sandbox environment**
- A **separate** Bahmni Lite deployment, run from Bahmni's official distribution as its **own** Docker Compose project and network. It is not added to this repository's `compose.yaml`, because its life cycle, resources and upgrades belong to Bahmni.
- **Exclusively synthetic data.** Patients are loaded from this repository's deterministic generator through the sandbox's **supported APIs**, by a separate, explicitly approved loader. That loader is the only component allowed to write, and only to the sandbox. The Workbench adapter stays read-only.
- The Bahmni version and image digests are **pinned and recorded**, because API behaviour is version-specific.
- An existing local Bahmni installation may be reused **only after confirming it contains no real patient data**. Otherwise start from an empty sandbox.

**Connecting the adapter**
- The same adapter from Phase 1, configured with the sandbox URL and a **dedicated service account**. Give that account an OpenMRS role with view-only privileges for patients and identifiers.
- Credentials come from git-ignored environment variables, the same way the database passwords do. They are never committed and never logged.
- Network path: the Workbench API joins a dedicated `bahmni_net` shared with the sandbox's web entry point only. It never gets general internet access for this.
- **Guard against the wrong target.** The adapter refuses to start unless the configured host is on an allow-list of sandbox hosts (for example `localhost` or the sandbox's container name). This is a technical control, not just an instruction, against accidentally pointing at a production server.

**Validation**
- Authentication: the expected login succeeds, while missing or wrong credentials and an insufficient role are cleanly rejected (401/403).
- Every **"Documented (to verify)"** row in this document is checked against the sandbox and moved to **Verified**, with the Bahmni version and date.
- **Contract fixtures.** Real sandbox responses (synthetic data only) are captured and committed. The mock then serves those exact shapes, so the mock can't drift away from the real API.
- **Reconciliation run.** Legacy (MySQL) against sandbox (Bahmni). The report shows matched, missing, mismatched, duplicate and rejected records, and is checked against an expected result computed from the seed.
- These end-to-end tests use a separate build tag (proposed `bahmni_e2e`) and script (proposed `scripts/test-bahmni-e2e.sh`). They run **only when the sandbox is up**, so the default validation stays fast and runnable anywhere.

**Display in the Angular interface**
- A read-only reconciliation view: summary counts, per-patient match status, and the OpenMRS UUID shown beside the legacy ID and chart number on the patient record.
- It is served by new read-only API endpoints (proposed `GET /api/v1/reconciliation/...`) that never call Bahmni during a page load. They read the stored results of the last reconciliation run, so the UI stays fast and works when the sandbox is down.
- It ships **after Feature 3** (authentication, authorization and audit logging). Cross-system identity data shouldn't be shown on an unauthenticated page.

### Phase 3: Cloud infrastructure

Prepare the synthetic demo (Workbench and optionally the Bahmni sandbox) for a **private**
cloud deployment. See [Feature 5](../requirements/future-features.md#feature-5--cloud-infrastructure-foundation)
and the [roadmap](../requirements/roadmap.md#3-cloud-infrastructure-phase-3-of-the-integration-roadmap).
It covers Terraform, Kubernetes where it earns its complexity, network isolation, IAM,
secrets management and observability. Synthetic data only, and no public exposure.

## Verification status labels

| Label | Meaning |
|---|---|
| **Documented (to verify)** | Described in public OpenMRS/Bahmni documentation, but **not yet verified** in this project against a running instance of the target version |
| **Proposed** | Our design choice. Needs stakeholder and implementer review. |
| **Verified (version, date)** | Observed against the Phase 2 sandbox. *No rows have this label yet.* |

## Supported interfaces

| Interface | Use | Status |
|---|---|---|
| OpenMRS REST Web Services (`/openmrs/ws/rest/v1/...`, e.g. `patient`, `person`, `patientidentifiertype`) | Patient lookup by identifier, identifier types | Documented (to verify) |
| OpenMRS FHIR R4 module (`/openmrs/ws/fhir2/R4/Patient`) | Standards-based read of Patient resources, searching by identifier | Documented (to verify). Module presence depends on the Bahmni version. |
| Authentication for both APIs (HTTP Basic or session-based) | Service-account login | Documented (to verify) |
| Bahmni-specific registration APIs | Possibly needed for Bahmni registration extensions | To investigate |
| Bahmni Lite distribution (official Docker Compose setup) | Phase 2 sandbox | Documented (to verify): exact version, hardware needs and arm64 (Apple Silicon) image support |

## Identifier mapping (Proposed)

```mermaid
flowchart LR
  L["Legacy patient ID<br/>LEG-P-001004"] -->|"stored as OpenMRS identifier<br/>type: 'Legacy Patient ID'"| U["OpenMRS patient UUID<br/>(assigned by OpenMRS)"]
  C["Legacy chart number<br/>CH-024002"] -->|"identifier type 'Legacy Chart Number'<br/>or person attribute"| U
  H["Historical IDs<br/>OLD-P-00012"] -->|"additional identifiers<br/>(non-preferred)"| U
```
- Create dedicated **identifier types** in OpenMRS: *Legacy Patient ID* and *Legacy Chart Number*. In Phase 2 this is part of the sandbox configuration.
- The OpenMRS **UUID** is the target key. The Workbench stores a crosswalk: `legacy_patient_id ↔ openmrs_uuid`, with mapping version and load timestamp. Its storage (MySQL table or PostgreSQL staging) is decided in Phase 2 and needs approval if it's PostgreSQL ([ADR-0004](../architecture/decisions/0004-postgresql-reserved.md)).
- Legacy identifiers are **never** reused as the OpenMRS primary identifier unless the clinic decides to.

## Demographic field mapping (Proposed)

| Workbench / legacy | OpenMRS | Notes |
|---|---|---|
| `first_name`, `last_name` | `person.names[].givenName/familyName` | Preserve the original casing in an audit field |
| `sex` (female/male/unknown) | `person.gender` (F/M/U or O) | Confirm the code set used by the Bahmni version |
| `date_of_birth` | `person.birthdate` | `birthdateEstimated=true` when DOB is unknown or estimated |
| `phone_number` | Person attribute "Phone Number" | Attribute type is configuration-dependent |
| `national_id_ref` | Identifier type (for example "National ID") | Synthetic `SYN-…` values only, in every environment this project controls |
| `status=deceased` | `person.dead=true` | Death date is unknown in the legacy data |
| `registration_date` | Audit or attribute | OpenMRS `dateCreated` is set by the server |

## Duplicate detection (Proposed)

1. Search OpenMRS by **Legacy Patient ID** identifier first. If found, reconcile it rather than create.
2. Then search by name, DOB and sex, and flag possible duplicates for **human review**.
3. Never auto-merge. OpenMRS patient merge is an administrative clinical decision.

## Reconciliation (Proposed)

- Counts: legacy patients vs OpenMRS patients carrying a Legacy Patient ID identifier.
- Per-record: each legacy ID maps to exactly one UUID, and demographic fields match after normalization.
- Output categories: matched, missing in target, identifier mismatch, duplicate in target, rejected.
- Phase 1 computes this against the mock. Phase 2 computes it against the sandbox and shows it in the UI.

## Error handling and retries (Proposed)

| Failure | Handling |
|---|---|
| Timeout, connection reset, 502/503/504, 429 | Retry with exponential backoff and jitter, up to N times, then mark `failed_transient` |
| 400/422 validation | No retry. Record as `rejected` with the server message (no patient data in logs). |
| 401/403 | Stop the run and report a configuration or credential problem. Never retry in a loop. |
| 404 on identifier lookup | `missing in target`. This is a normal result, not an error. |
| Malformed response | Fail the record with a contract error. This signals the mock and real API have drifted apart. |

All calls use per-request timeouts, the adapter's host allow-list, and structured logs with
request IDs and **no patient data**.

## Test strategy summary

| Layer | Against | When | What it proves |
|---|---|---|---|
| Unit tests | in-memory fakes | every run | Mapping and reconciliation logic |
| Adapter integration tests | mock OpenMRS (`httptest`) | every run and CI | HTTP handling, auth headers, retries, timeouts, error classification |
| Contract fixtures | recorded sandbox responses replayed by the mock | every run and CI | The mock matches the real API's shapes |
| End-to-end tests | Bahmni Lite sandbox | on demand (`bahmni_e2e`) | Real interoperability, real authentication, verified capabilities |
| Production | — | **never** | — |
