# ADR-0011: Phased Bahmni interoperability: a permanent mock plus a real synthetic-only sandbox

- **Status:** Proposed (no implementation yet)
- **Date:** 2026-12-16

## Context
The original plan (Feature 2) proved integration logic against a **mock** Bahmni/OpenMRS
only. The project owner's objective is to demonstrate **real** healthcare interoperability,
not just a simulation, alongside secure agentic engineering, backend development and cloud
infrastructure. A mock can't show that the adapter works with the real API, real
authentication or real data shapes. But a real Bahmni can't be the basis of automated
testing: it's large, slow to start, stateful, and not always running.

Hard constraints still apply: synthetic data only, supported APIs only
([ADR-0006](0006-integrate-via-supported-apis.md)), never a production clinical system, and
the `v0.1.0` baseline stays unchanged.

## Decision
Deliver interoperability in three phases, each a separate backlog item:

1. **Mock integration (Feature 2).** A read-only Go adapter behind an interface, configured
   only from settings, tested against a mock OpenMRS service on every run.
2. **Actual Bahmni integration (Feature 4).** The **same adapter**, reconfigured, against a
   **separate** Bahmni Lite sandbox that contains **exclusively synthetic** patients loaded
   through supported APIs. Interoperability, authentication and reconciliation are
   validated end to end, and results are shown in the Angular UI (after Feature 3, auth).
3. **Cloud infrastructure (Feature 5).** Terraform-defined private deployment with network
   isolation, IAM, secrets management and observability.

The **mock is kept permanently** as the repeatable test double. Captured sandbox responses
become **contract fixtures** that the mock replays, so the two can't silently drift apart.
End-to-end tests against the sandbox are **opt-in** (separate build tag and script), so the
default validation stays fast and runnable without Bahmni.

A **host allow-list** in the adapter technically prevents it from being pointed at anything
other than the mock or the sandbox.

## Consequences
- **Positive:** a genuine interoperability demonstration with real Bahmni software, while CI
  stays fast and deterministic. Phase 1 work isn't thrown away, because Phase 2 is a
  configuration change plus verification. Documented API capabilities become *verified*,
  with versions and dates.
- **Negative:** running Bahmni Lite needs large downloads and significant memory, and its
  arm64 (Apple Silicon) support must be verified. The sandbox needs a synthetic-data loader,
  the one component that writes, and only to the sandbox. That adds a component that must
  be kept separate from the read-only adapter. Each phase needs its own approval before it
  starts (downloads, sandbox writes, cloud resources and cost).
- **Honest limit:** "real interoperability" here means real Bahmni/OpenMRS software and APIs
  with **synthetic** patients. It doesn't validate the clinic's real data, configuration or
  production environment, which require a separately authorized project.
