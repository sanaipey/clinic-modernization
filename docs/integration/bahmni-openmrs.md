# Bahmni / OpenMRS interoperability — design only

> **Status: Planned. No live integration exists.** Bahmni isn't deployed by this project. The
> Workbench never writes to Bahmni's internal databases ([ADR-0006](../architecture/decisions/0006-integrate-via-supported-apis.md)).

## Verification status
| Label | Meaning |
|---|---|
| **Documented (to verify)** | Described in public OpenMRS/Bahmni documentation, but **not yet verified** in this project against a running instance of the target version |
| **Proposed** | Our design choice. Needs stakeholder and implementer review. |

Nothing here is marked "Verified" yet. Verification happens in a synthetic Bahmni Lite
environment (see below).

## Supported interfaces
| Interface | Use | Status |
|---|---|---|
| OpenMRS REST Web Services (`/openmrs/ws/rest/v1/...`, e.g. `patient`, `person`, `patientidentifiertype`) | Patient lookup and creation, identifier types | Documented (to verify) |
| OpenMRS FHIR R4 module (`/openmrs/ws/fhir2/R4/Patient`) | Standards-based read (and possibly write) of Patient resources, searching by identifier | Documented (to verify). Module presence and write support depend on the Bahmni version. |
| Bahmni-specific registration APIs | Possibly needed for Bahmni registration extensions | To investigate |

## Identifier mapping (Proposed)
```mermaid
flowchart LR
  L["Legacy patient ID<br/>LEG-P-001004"] -->|"stored as OpenMRS identifier<br/>type: 'Legacy Patient ID'"| U["OpenMRS patient UUID<br/>(assigned by OpenMRS)"]
  C["Legacy chart number<br/>CH-024002"] -->|"identifier type 'Legacy Chart Number'<br/>or person attribute"| U
  H["Historical IDs<br/>OLD-P-00012"] -->|"additional identifiers<br/>(non-preferred)"| U
```
- Create dedicated **identifier types** in OpenMRS: *Legacy Patient ID* and *Legacy Chart Number*.
- The OpenMRS **UUID** is the target key. The Workbench stores a crosswalk table: `legacy_patient_id ↔ openmrs_uuid`, with mapping version and load timestamp.
- Legacy identifiers are **never** reused as the OpenMRS primary identifier unless the clinic decides to.

## Demographic field mapping (Proposed)
| Workbench / legacy | OpenMRS | Notes |
|---|---|---|
| `first_name`, `last_name` | `person.names[].givenName/familyName` | Preserve the original casing in an audit field |
| `sex` (female/male/unknown) | `person.gender` (F/M/U or O) | Confirm the code set used by the Bahmni version |
| `date_of_birth` | `person.birthdate` | `birthdateEstimated=true` when DOB is unknown or estimated |
| `phone_number` | Person attribute "Phone Number" | Attribute type is configuration-dependent |
| `national_id_ref` | Identifier type (for example "National ID") | Real IDs only in the authorized environment |
| `status=deceased` | `person.dead=true` | Death date is unknown in the legacy data |
| `registration_date` | Audit or attribute | OpenMRS `dateCreated` is set by the server |

## Duplicate detection (Proposed)
1. Before creating a patient, search OpenMRS by **Legacy Patient ID** identifier. If found, reconcile it rather than create.
2. Then search by name, DOB and sex, and flag possible duplicates for **human review**.
3. Never auto-merge. OpenMRS patient merge is an administrative clinical decision.

## Reconciliation (Proposed)
- Counts: legacy patients accepted vs OpenMRS patients carrying a Legacy Patient ID identifier.
- Per-record: each legacy ID maps to exactly one UUID, and demographic fields match after normalization.
- Output: matched, missing in target, identifier mismatch, duplicate in target, rejected.

## Error handling and retries (Proposed)
| Failure | Handling |
|---|---|
| Timeout, connection reset, 502/503/504, 429 | Retry with exponential backoff and jitter, up to N times, then mark `failed_transient` |
| 400/422 validation | No retry. Record as `rejected` with the server message (no PHI in logs). |
| 401/403 | Stop the batch and alert. It's a configuration or credential problem. |
| 409 / duplicate | Look up by identifier, then reconcile |

All calls use per-request timeouts, an idempotency check (lookup by identifier first) and
structured logs with request IDs.

## Integration testing plan
1. **Mock adapter (Future Feature 2):** a Go interface `TargetPatientDirectory` with a mock OpenMRS HTTP server (`httptest`) returning synthetic patients, UUIDs, 404s, timeouts and 5xx. No external system is contacted.
2. **Bahmni Lite demo** (later, separately approved): a synthetic-data-only deployment to verify every "Documented (to verify)" row above and record the verified versions.
3. Contract tests pin the request and response shapes observed in step 2.
