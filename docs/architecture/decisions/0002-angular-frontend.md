# ADR-0002: Use Angular for the frontend

- **Status:** Accepted
- **Date:** 2026-12-15

## Context
A prior Angular prototype exists (it was not available in this workspace and was not reused), and the user has Angular experience. The UI is an internal administration tool with tables, detail views and forms later on.

## Decision
Use **Angular 22** with standalone components, signals, zoneless change detection, the built-in router with component input binding, and the CLI's default **Vitest** test runner. No UI component library; plain CSS with design tokens.

## Consequences
- **Positive:** an opinionated structure that agents can navigate predictably. Strong TypeScript typing of API models. First-party testing and build tooling. No extra UI dependency to patch.
- **Negative:** heavier than a minimal framework. The CLI generates config that has to be kept current with Angular's roughly six-monthly major releases.
- Node runs **only in containers**, so no host install is needed.
