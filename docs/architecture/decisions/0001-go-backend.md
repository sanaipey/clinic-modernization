# ADR-0001: Use Go for the backend API

- **Status:** Accepted
- **Date:** 2026-12-15

## Context
The Workbench needs a small, reliable REST API and, later, a migration (ETL) service and integration adapters. It must be easy for humans and AI agents to read, test and containerize.

## Decision
Use **Go** with the standard library wherever practical: `net/http` (method-and-path routing), `database/sql`, `log/slog`, and `testing`. The only third-party module is the MySQL driver.

## Consequences
- **Positive:** a single static binary, so the runtime image can be distroless (no shell) and small. Strong concurrency for later ETL work. Fast compilation and tests. `gofmt` and `go vet` give agents deterministic quality gates. Minimal supply-chain surface.
- **Negative:** more boilerplate than a full framework (no ORM). That's acceptable, and even useful, because the SQL is explicit and reviewable.
- **Alternatives considered:** Java/Spring (OpenMRS's own ecosystem, but heavier), Node/Express (would share a language with Angular, but has a larger dependency tree), Python/FastAPI (good for data work, weaker single-binary deployment).
