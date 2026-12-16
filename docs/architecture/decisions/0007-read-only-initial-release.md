# ADR-0007: The initial application is read-only

- **Status:** Accepted
- **Date:** 2026-12-15

## Context
The starter must be safe to demonstrate and to hand to AI coding agents, and it has no authentication yet.

## Decision
Expose **only GET endpoints**. The runtime database account has **SELECT only**. Non-GET requests return 405. No create, update or delete of patient data.

## Consequences
- **Positive:** a whole class of risk (data corruption, unauthorized writes) is eliminated by construction, and enforced by the database rather than only by code.
- **Negative:** registration workflows can't be demonstrated yet. Writes would come only after Feature 3 (authentication, authorization and audit) exists.
