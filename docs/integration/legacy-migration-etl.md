# Legacy migration (ETL) architecture — design only

> **Status: Planned. Nothing in this document is implemented.**
> The real migration must be designed, tested and executed in a **separately authorized
> environment**. This repository never connects to, or processes, real patient information.

## Goal
Move **approved** legacy registration and chart data into modern targets, preserving every
legacy identifier, with full reconciliation and safe retries.

```mermaid
flowchart LR
  subgraph Sources["Extract (authorized only)"]
    S1[("Legacy MySQL/MariaDB<br/>read-only account")]
    S2["Approved export files<br/>(SQL dump / CSV)"]
  end
  subgraph Svc["Go migration service (planned)"]
    E[Extract + schema discovery] --> T["Transform<br/>map · validate · normalize · dedupe"]
    T --> L[Load]
    L --> R[Reconcile]
  end
  S1 --> E
  S2 --> E
  L --> PG[("PostgreSQL staging<br/>(optional, approved)")]
  L --> BH["Bahmni / OpenMRS<br/>supported APIs only"]
  R --> RPT["Reconciliation report<br/>counts · ID matches · rejects"]
  T --> REJ[("Rejected records<br/>+ reasons")]
```

## Extract
- Connect with a **read-only** account to an **authorized** source, or read an **approved** export.
- **Schema discovery** first: read `information_schema` (tables, columns, types, keys, collations, engine and version) and produce a source-schema report. Never assume it matches this repo's synthetic schema.
- Extract in a consistent snapshot (a single transaction, `REPEATABLE READ`) or from a frozen export, and record the snapshot time and row counts.

## Transform
| Step | Examples |
|---|---|
| Field mapping | Versioned, declarative source→target mapping (for example a YAML file), reviewed by a human |
| Identifier validation | Legacy patient ID and chart number formats, uniqueness, no collisions with historical IDs |
| Normalization | Dates to ISO 8601. Name casing and whitespace. Phone formats (E.164 where valid). Sex codes. |
| Duplicate detection | Exact matches on identifiers. Fuzzy name and DOB matching (for example `Mary Wanjiku` vs `MARY WANJIKU` vs `Marie Wanjiku`). Results go to **human review**, never auto-merge. |
| Completeness | Flag missing DOB, missing chart, orphan volumes, impossible dates |
| Identifier preservation | Carry the legacy patient ID and chart number(s) unchanged into the target as identifiers or attributes |

Every record ends in exactly one state: `accepted`, `rejected(reason)` or `needs_review(reason)`.

## Load
- **PostgreSQL staging** (optional, requires approval): holds transformed records, the mapping version, batch IDs and outcomes. This gives repeatable, auditable runs.
- **Bahmni/OpenMRS:** only through supported APIs ([integration design](bahmni-openmrs.md)). Load in batches with rate limits.

## Reconcile
- Source vs target **record counts** per entity
- **Identifier matching:** every accepted legacy ID resolves to exactly one target patient (OpenMRS UUID)
- **Rejected records** listed with reasons
- **Discrepancy report**, stored and versioned per run

## Retries and idempotency
- A deterministic **idempotency key** per record (for example `legacy_patient_id` + mapping version).
- Before creating in the target, **look up by legacy identifier**. If it exists, compare instead of creating a duplicate.
- Retry transient failures (timeouts, 5xx, 429) with exponential backoff and jitter. Never retry validation errors (4xx).
- Store checkpoints so a crashed run resumes rather than restarting.

## Testing strategy (planned)
- Unit tests for each transform rule, using synthetic edge cases from this repo's seed.
- Contract tests against a **mock** OpenMRS adapter (Feature 2).
- End-to-end rehearsal against a synthetic **Bahmni Lite** demo environment. Never production.
