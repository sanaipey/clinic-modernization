# ADR-0010: Integration tests use a dedicated least-privilege MySQL account

- **Status:** Accepted (supersedes the "root for tests" detail of the original starter)
- **Date:** 2026-12-15

## Context
The integration tests create and drop throwaway databases. The first version used the
MySQL **root** account for that. Once a coding agent can run the tests, whoever runs them
would hold the root password, which can read, change or delete the demo database and all
accounts.

## Decision
`database/init/003_app_user.sh` creates a second account, `workbench_it`, with
`ALL PRIVILEGES ON \`workbench\_it\_%\`.*`: full control of databases whose names start
with `workbench_it_`, and **no access to anything else**. The test runner and the agent get
`WORKBENCH_IT_DSN` for this account. The root password is used only during MySQL's first
initialization (`003_app_user.sh`), and is never passed to the API, the tests or the agent.
The MySQL health check uses the read-only account.

## Consequences
- **Positive:** a misbehaving test or agent cannot read or damage the demo data.
  `TestTestAccountCannotReadDemoDatabase` proves this (SELECT and DELETE on the demo
  database are denied with error 1142).
- **Negative:** one more secret in `.env` (`WORKBENCH_IT_DB_PASSWORD`). Existing MySQL
  volumes created before this change do not have the account; run
  `scripts/reset-synthetic-db.sh` once.
