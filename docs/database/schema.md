# Database design — synthetic legacy source (MySQL 8.4 LTS)

> This is a **synthetic demonstration schema**. The clinic's real production database engine,
> version, schema and data export have **not** been independently verified. Do not assume they match.

Source of truth: [`database/migrations/001_schema.sql`](../../database/migrations/001_schema.sql).

## Entity relationship diagram

```mermaid
erDiagram
  patients ||--o{ patient_identifier_history : "was previously known as"
  patients ||--o{ patient_charts : "has"
  patient_charts ||--o{ chart_volumes : "is split into"
  chart_locations ||--o| chart_volumes : "holds (one slot, one volume)"
  patients ||--o{ visits : "attends"
  providers |o--o{ visits : "sees"
  staff ||--o| providers : "may be"
  patients ||--o{ next_of_kin : "lists"

  patients {
    BIGINT id PK
    VARCHAR legacy_patient_id UK "business ID, preserved"
    VARCHAR first_name
    VARCHAR last_name
    ENUM sex
    DATE date_of_birth "nullable"
    VARCHAR phone_number "nullable, synthetic"
    VARCHAR national_id_ref UK "nullable, synthetic"
    ENUM status
    VARCHAR review_reason "required if needs_review"
    DATE registration_date
    DATETIME created_at
    DATETIME updated_at
  }
  patient_identifier_history {
    BIGINT id PK
    BIGINT patient_id FK
    ENUM identifier_type
    VARCHAR identifier_value "UK with type"
    DATE valid_from
    DATE valid_to
  }
  patient_charts {
    BIGINT id PK
    BIGINT patient_id FK
    VARCHAR legacy_chart_number UK "printed on folder"
    ENUM status
    DATETIME created_at
  }
  chart_volumes {
    BIGINT id PK
    BIGINT chart_id FK "UK with volume_number"
    SMALLINT volume_number
    INT location_id FK,UK
    ENUM status
  }
  chart_locations {
    INT id PK
    VARCHAR records_room "UK across all address parts"
    SMALLINT cabinet
    ENUM unit_type "shelf | drawer"
    SMALLINT unit_number
    SMALLINT file_position
    VARCHAR description
  }
  visits {
    BIGINT id PK
    BIGINT patient_id FK
    INT provider_id FK "nullable"
    DATE visit_date
    ENUM status
  }
  providers {
    INT id PK
    INT staff_id FK,UK
    ENUM provider_type
    VARCHAR specialty
  }
  staff {
    INT id PK
    VARCHAR staff_code UK
    ENUM role
  }
  next_of_kin {
    BIGINT id PK
    BIGINT patient_id FK
    VARCHAR full_name
    VARCHAR relationship
    VARCHAR phone_number
  }
```

## Design decisions

### Primary keys vs business identifiers
Every table has a **surrogate primary key** (`id`, auto-increment). It's internal and
meaningless, and nothing outside the database should depend on it. The identifiers people
actually use, `legacy_patient_id` and `legacy_chart_number`, are separate columns with
`UNIQUE` constraints.

*Why:* a migration may renumber internal IDs, merge duplicates or move to Bahmni, which
assigns its own UUIDs. Keeping business identifiers separate means the number printed on a
paper folder never changes because of a technical decision.

### Preservation of historical identifiers
`patient_identifier_history` stores identifiers a patient or chart was **previously** known
by (for example after re-registration or records-room renumbering). Old values are kept and never
overwritten, and `UNIQUE(identifier_type, identifier_value)` prevents the same historical ID
from pointing to two patients. This is the raw material for duplicate detection and for
mapping legacy IDs to OpenMRS identifiers later.

### One-to-many relationships
- patient → charts (usually 1; a few patients have an older archived chart)
- chart → volumes (a thick chart is split into Volume 1, 2, 3…)
- patient → visits, patient → next of kin, patient → identifier history

Each "many" side holds a foreign key to its parent.

### Normalization
The schema is in roughly third normal form. A filing slot's address (room, cabinet, shelf or
drawer, file position) lives **once** in `chart_locations`, and volumes reference it, rather
than each volume repeating free-text location strings. Provider names come from `staff` and
aren't copied into visits. *Benefit:* one fact in one place, so it can't contradict itself.

### Foreign key constraints
All foreign keys use `ON DELETE RESTRICT ON UPDATE RESTRICT`. You can't delete a patient
who still has charts or visits, or a location still holding a volume. Healthcare records
should never disappear as a side effect. Integration tests prove MySQL rejects orphans
(error 1452) and referenced deletes (error 1451).

### Uniqueness and CHECK constraints
| Constraint | Rule |
|---|---|
| `uq_patients_legacy_id` | Each legacy patient ID belongs to one patient |
| `uq_patients_national_id_ref` | Unique when present (NULLs allowed) |
| `uq_charts_legacy_number` | Each chart number is unique |
| `uq_volumes_chart_number` | No two "Volume 2"s for one chart |
| `uq_volumes_location` | **Assumption:** one volume per filing slot |
| `uq_locations_physical_address` | A physical slot is defined once |
| `chk_patients_review_reason` | `needs_review` requires a reason |
| `chk_patients_dob_before_registration` | DOB ≤ registration date |
| `chk_volumes_number_positive` | Volume numbers start at 1 |

### Index selection
Indexes exist for real access paths, not "just in case":
| Index | Serves |
|---|---|
| PKs | Lookups by internal ID, pagination ordered by `id` |
| `uq_*` unique indexes | Identifier lookups. They double as indexes for FK checks. |
| `idx_charts_patient` | Charts for a patient |
| `uq_volumes_chart_number (chart_id, volume_number)` | Volumes for a chart, already in volume order |
| `idx_visits_patient_date (patient_id, visit_date)` | Visit history newest-first, and last visit date |
| `idx_patients_status` | Dashboard count of records needing review |

Name and phone **search** indexes are deliberately absent. Designing them (for example a
collation-aware index on names, or a normalized phone column) is part of Future Feature 1.

### Data types and encoding
- `utf8mb4` with `utf8mb4_0900_ai_ci` collation on every table. This gives full Unicode, and
  comparisons ignore case and accents, so `MARY` = `Mary`.
- `DATE` for calendar dates (DOB, visit date) and `DATETIME` for timestamps (no 2038 limit, unlike `TIMESTAMP`).
- `ENUM` for small closed sets (status, sex), so invalid values are rejected by the database.
- `BIGINT UNSIGNED` IDs for high-volume tables and `INT UNSIGNED` for small reference tables.

## Chart-volume model (to validate)

The volume and location model comes from prior design work and **remains subject to
validation against the real clinic workflow**. Open questions:
- Can one filing slot hold more than one volume? (The schema currently says no.)
- When a volume is checked out, does the clinic record *where* it went? Chart-location
  history is a planned enhancement.
- Are archive rooms organised by drawer, shelf or box?

## Planned enhancements (not implemented)
- `appointments`
- `chart_location_history` (movements and check-outs, with who and when)

## Synthetic data

Generated by [`backend/cmd/seedgen`](../../backend/cmd/seedgen/main.go) →
[`database/seeds/002_synthetic_seed.sql`](../../database/seeds/002_synthetic_seed.sql).

- **Deterministic.** Uses a fixed seed (`20261214`), the PCG generator (algorithm fixed by
  the Go spec), a fixed reference date of 2026-12-01, and no wall-clock values. A unit test
  regenerates the file and requires byte-for-byte equality with the committed file, so it
  can't be hand-edited unnoticed.
- **Clearly synthetic formats.** Legacy IDs `LEG-P-nnnnnn`, charts `CH-nnnnnn`, national ID refs
  `SYN-NID-nnnnnnn`, phones `SYN-07xx-nnnnnn`, historical `OLD-P-…` and `OLD-CH-…`. None
  can be mistaken for real Kenyan ID or phone numbers.
- **Volumes:** 1,000 patients · 1,011 charts · 1,465 volumes · 3,345 visits · 1,840 slots · 15 staff · 8 providers.

| Required edge case | How it is generated | Count in committed seed |
|---|---|---|
| Similar names | Patients 11–19: `Mary Wanjiku` ×2, `Mary Wanjiru`, `Marie Wanjiku`, `MARY WANJIKU`, `John Otieno` ×2, `Jon Otieno`, `John Ochieng` | 9 patients. MySQL's case-insensitive collation groups `MARY WANJIKU` with `Mary Wanjiku`. |
| Multiple chart volumes | Target about 30% of charts with 2–4 volumes | 322 charts |
| Volumes in different locations | Older volumes of 3+ volume charts and archived second charts sit in the Records Room C archive drawers | (see integration test) |
| Missing optional contact info | Target about 20% no phone, about 15% no national ID ref | 198 without phone · 136 without ID ref |
| No visit history | Target about 10% | 86 patients |
| Historical identifiers | Target about 4% old patient IDs and about 2% old chart numbers | 30 + 22 |
| Records requiring review | Target about 4%, each with a reason | 41 patients (10 without DOB, 9 volumes marked missing) |
| Archived older charts | Target about 1% | 11 charts |

Counts were measured on 2026-12-15 by querying the initialized database as the read-only account.

All of these are asserted by `TestEdgeCasesArePresent`.

Reset instructions: [runbook §7](../runbooks/local-development.md#7-safely-reset-the-synthetic-database).
