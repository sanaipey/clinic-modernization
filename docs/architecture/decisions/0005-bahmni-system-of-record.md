# ADR-0005: Bahmni/OpenMRS is the clinical system of record

- **Status:** Accepted
- **Date:** 2026-12-15

## Context
The clinic intends to move clinical workflows (registration, consultations, lab, pharmacy, billing) to Bahmni. Building those features in the Workbench would duplicate a mature open-source HIS.

## Decision
Treat **Bahmni/OpenMRS as the eventual system of record**. The Workbench is a **companion** for migration, validation, reconciliation, integration and operational support (such as physical chart retrieval during the transition).

## Consequences
- Lab, pharmacy, inventory, billing, prescribing and clinical documentation stay **out of scope** here.
- Workbench data models are only as rich as migration and reconciliation need.
