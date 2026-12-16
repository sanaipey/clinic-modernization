# ADR-0004: Reserve PostgreSQL for staging, analytics and vector retrieval

- **Status:** Accepted
- **Date:** 2026-12-15

## Context
Future work includes migration staging, transformation and validation, reconciliation results, operational analytics, enterprise document retrieval and vector search (pgvector).

## Decision
**Do not** add PostgreSQL to the initial application. Introduce it later, with explicit approval, as a **separate** database for those purposes. Never use it as a replacement for the legacy source or for Bahmni's own database.

## Consequences
- **Positive:** the starter stays small and its scope is clear. It also avoids a second database before there's a workload for it.
- **Later:** a `repository/postgres` implementation or a separate staging service. pgvector for RAG over approved documents, with document-level access control.
