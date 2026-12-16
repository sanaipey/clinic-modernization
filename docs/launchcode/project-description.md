# LaunchCode Agentic Engineer — Target Codebase description

## Project
**Clinic Modernization & Bahmni Integration Workbench.** This is a read-only, synthetic-data
companion application modelling a Kenyan outpatient clinic's legacy patient registration
and physical paper-chart retrieval, as groundwork for migrating clinical workflows to
Bahmni/OpenMRS.

## Role in the course
The **primary course outcome is the governed, sandboxed multi-agent engineering
environment**, not this application. This repository is the realistic *target* that agents
will inspect, modify, test and improve. It provides:
- a multi-layer codebase (Go API, Angular UI, MySQL schema, Docker Compose)
- deterministic test data, so agent results are comparable across runs
- meaningful automated gates (`scripts/validate.sh --integration`)
- three well-scoped, unimplemented features with acceptance criteria ([future-features.md](../requirements/future-features.md))

## Provenance (honest record)
- Created from scratch on **2026-12-15** with an AI coding assistant (Claude Code), directed and reviewed by the project owner.
- It does **not** reuse the owner's earlier Angular prototype, which wasn't present in the workspace.
- The schema is synthetic. The real clinic schema is unverified, and no real or vendor data was used.

## Starter baseline
The initial verified commit on `main` is the **starting point for all LaunchCode experiments**.
It is tagged **`v0.1.0`** (Semantic Versioning). What was verified at that tag is frozen in
[evaluations/baseline-v0.1.0/](../../evaluations/baseline-v0.1.0/README.md). Agent-workflow
measurements will be collected separately in new folders under `evaluations/` and never
overwrite that baseline.

The coding agent runs in `clinic-agent:0.1.0`, which extends the course image
([ADR-0009](../architecture/decisions/0009-coding-agent-container.md),
[runbook](../runbooks/agent-container.md)).

## Backlog (not implemented)
| # | Feature | Doc |
|---|---|---|
| 1 | Advanced patient and physical chart search | [future-features.md §1](../requirements/future-features.md#feature-1--advanced-patient-and-physical-chart-search) |
| 2 | Bahmni interoperability and migration reconciliation (mock) | [§2](../requirements/future-features.md#feature-2--bahmni-interoperability-and-migration-reconciliation-mock) |
| 3 | Authentication, authorization and audit logging | [§3](../requirements/future-features.md#feature-3--authentication-authorization-and-audit-logging) |
| 4 | Actual Bahmni/OpenMRS sandbox interoperability (synthetic data only) | [§4](../requirements/future-features.md#feature-4--actual-bahmniopenmrs-sandbox-interoperability) |
| 5 | Cloud infrastructure foundation | [§5](../requirements/future-features.md#feature-5--cloud-infrastructure-foundation) |

Features 4 and 5 were added after `v0.1.0`. They take the Bahmni work from a mock to real
interoperability with a synthetic-only sandbox, and then to cloud infrastructure
([ADR-0011](../architecture/decisions/0011-phased-bahmni-interoperability.md)).

Later: CI pipelines (GitHub Actions and GitLab CI), the agent harness, evaluations, and AI Zero Trust controls ([roadmap.md](../requirements/roadmap.md)).
