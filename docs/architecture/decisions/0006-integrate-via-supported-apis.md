# ADR-0006: Integrate with Bahmni/OpenMRS only through supported APIs

- **Status:** Accepted
- **Date:** 2026-12-15

## Context
OpenMRS has a complex internal data model (person, patient, identifiers, encounters, concepts) with business rules enforced in its service layer. Bahmni bundles several components with their own databases.

## Decision
All integration uses **supported interfaces**: the OpenMRS REST Web Services API and, where applicable, the OpenMRS FHIR R4 module. **Never** read from or write to Bahmni's internal databases directly, and never replace its database architecture.

## Consequences
- **Positive:** the platform's validation, auditing and upgrades keep working, and vendor support isn't invalidated.
- **Negative:** API-based bulk loading is slower than SQL inserts, so it needs batching, retries and idempotency (see the integration design).
- Exact endpoints and capabilities must be **verified against the deployed Bahmni version** before they're relied on.
