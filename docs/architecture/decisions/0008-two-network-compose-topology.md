# ADR-0008: Two private Docker networks, loopback-only ports

- **Status:** Accepted
- **Date:** 2026-12-15

## Context
The demo must run locally without exposing the database or API to the LAN or internet.

## Decision
Use `edge_net` (frontend and API) and `data_net` (`internal: true`, for API, MySQL and the test runner). Bind published ports to `127.0.0.1`. MySQL publishes **no** host port. Integration tests run **inside** `data_net` instead of opening a database port.

## Consequences
- **Positive:** MySQL can't be reached from the host, the LAN or the internet, and can't make outbound connections.
- **Deviation from the Phase A plan:** the plan proposed an opt-in `127.0.0.1:3307` MySQL port for host-side tests. Running the tests in a container on `data_net` turned out simpler and safer, so no port was added.
- **Negative:** host tools like a GUI SQL client need `docker compose exec mysql mysql …` instead.
