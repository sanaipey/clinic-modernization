# ADR-0003: Use MySQL 8.4 LTS as the synthetic legacy source

- **Status:** Accepted
- **Date:** 2026-12-15

## Context
Project documentation identifies the clinic's legacy database as MySQL/MariaDB, but the exact engine, version and schema are **unverified**. We need a realistic stand-in that exercises the same SQL dialect and constraint behaviour.

## Decision
Use **MySQL Community Server 8.4 LTS** (`mysql:8.4.13`) with InnoDB, utf8mb4 and enforced CHECK constraints. The schema is a **synthetic model**, not a copy of production.

## Consequences
- **Why LTS:** 8.4 is MySQL's long-term-support line with a long support window and conservative changes. The 9.x "innovation" releases change quickly and suit a stable demo less well.
- **Risk:** if production turns out to be MariaDB or an older MySQL, then collations, CHECK enforcement (MySQL < 8.0.16 ignores CHECK), JSON and auth plugins may differ. Data access sits behind repository interfaces so this can be adapted, and source discovery is an explicit first step of the migration design.
