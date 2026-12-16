# Architecture overview

Status legend: **Implemented** (exists and is tested) · **Planned** (designed, not built) · **Unverified** (assumption to confirm).

## 1. Context

```mermaid
flowchart TB
  subgraph Today["Clinic today (real, NOT accessed by this project)"]
    L["Legacy desktop app<br/>MySQL/MariaDB (unverified)"] --- P[(Paper charts<br/>records room)]
  end
  subgraph Workbench["This repository (synthetic)"]
    W["Workbench<br/>read-only companion app"] --- S[("Synthetic legacy MySQL")]
  end
  subgraph Future["Target (planned)"]
    BH["Bahmni / OpenMRS<br/>clinical system of record"]
  end
  W -. "Planned: migration + reconciliation<br/>via supported APIs" .-> BH
```

The Workbench is a **companion** application for migration, validation, integration and
operational support. Bahmni/OpenMRS is the intended clinical system of record (see
[ADR-0005](decisions/0005-bahmni-system-of-record.md)).

## 2. Runtime components (Implemented)

| Component | Responsibility | Tech | Runs as |
|---|---|---|---|
| `frontend` | Serves the Angular SPA. Reverse-proxies `/api/*` and `/ready` to the API. | nginx 1.30 | UID 101, read-only FS |
| `api` | Read-only REST API, input validation, JSON envelopes, structured logs | Go 1.27 | `nonroot`, read-only FS, distroless |
| `mysql` | Synthetic legacy source database | MySQL 8.4.13 | official image |
| `integration-tests` | On-demand test runner (compose profile `test`), DB account `workbench_it` | Go toolchain image | UID 65532, read-only FS |
| `agent` | On-demand coding-agent shell (compose profile `agent`) | `clinic-agent:0.1.0` (course image + Go/Node) | root in container, caps reduced, no Docker socket ([ADR-0009](decisions/0009-coding-agent-container.md)) |

### Request flow

```mermaid
sequenceDiagram
  participant B as Browser
  participant N as nginx (frontend)
  participant A as Go API
  participant D as MySQL
  B->>N: GET /patients/2 (SPA route)
  N-->>B: index.html + JS bundle
  B->>N: GET /api/v1/patients/2/charts
  N->>A: proxy (edge_net)
  A->>A: request ID · 5s timeout · validate id
  A->>D: parameterized SELECT (data_net, SELECT-only account)
  D-->>A: rows
  A-->>N: 200 {"data":[...]}  + no-store, nosniff
  N-->>B: JSON
  A->>A: log {pattern, status, duration} (no patient data)
```

## 3. Backend component boundaries (Implemented)

```mermaid
flowchart LR
  H["httpapi<br/>routing · middleware · JSON"] --> V[validation]
  H --> S["service<br/>use cases · pagination · not-found rules"]
  S --> R{{"repository<br/>interfaces"}}
  R --> MY["repository/mysql<br/>database/sql + parameterized SQL"]
  R --> MEM["repository/memory<br/>fakes for unit tests"]
  S --> D[domain]
  H --> D
  C[config] --> Main[cmd/api]
  LG[logging] --> Main
  Main --> H
```

- **Dependencies point inward.** `domain` imports nothing from the project, and handlers never see SQL.
- **The repository interface is the seam** where PostgreSQL staging, a Bahmni adapter or a
  different legacy engine (MariaDB) can be plugged in without touching handlers or services.
- **Middleware order** (outermost first): recover → request ID → timeout → logging →
  security headers → router.

Key runtime behaviours:

| Concern | Implementation |
|---|---|
| Timeouts | Per-request context timeout (default 5s) passed to every query. Server Read, Write, Idle and ReadHeader timeouts are also set. |
| Graceful shutdown | SIGTERM/SIGINT: stop accepting connections, drain in-flight requests (default 10s), close the DB pool. |
| Connection pooling | `database/sql` pool: max open 10, max idle 5, lifetime 30m, idle time 5m (all env-configurable). |
| Liveness vs readiness | `/health` never touches the DB, so a DB outage doesn't restart the API. `/ready` pings the DB. |
| Errors | `{"error":{"code","message","request_id"}}`. Internal details are logged, never returned. |
| Read-only | Non-GET methods return 405 with `Allow: GET, HEAD`. The DB account is SELECT-only. |

## 4. Network design (Implemented)

```mermaid
flowchart LR
  subgraph Host["Your Mac (loopback only)"]
    P8080["127.0.0.1:8080"]
    P8081["127.0.0.1:8081"]
  end
  subgraph edge_net["edge_net (bridge)"]
    F[frontend]
    A[api]
  end
  subgraph data_net["data_net (bridge, internal: true)"]
    A2[api]
    M[(mysql)]
    T[integration-tests]
    G[agent]
  end
  subgraph agent_net["agent_net (bridge, internet egress)"]
    G2[agent]
  end
  P8080 --> F
  P8081 --> A
  F --> A
  A2 --> M
  T --> M
  G --> M
```

- `data_net` is **internal**: no route to the internet and no published ports. MySQL can't be
  reached from the host or the LAN, and can't make outbound connections.
- The on-demand `agent` is the **only** container on both a private network and an
  internet-facing one (`agent_net`). It reaches MySQL only with limited accounts
  (SELECT-only, and `workbench_it_*`-only). That bridge is an accepted risk until egress
  controls arrive ([ADR-0009](decisions/0009-coding-agent-container.md)).
- Published ports bind to **127.0.0.1**, so other devices on your Wi‑Fi can't reach them.
- The API is published on 8081 for local debugging only. In a real deployment only the
  frontend or an ingress would be exposed.

## 5. Data and persistence (Implemented)

- The named volume `clinic_modernization_mysql_data` survives `docker compose down`. It's verified
  that the init scripts don't re-run on restart.
- Initialization runs once, on an empty volume: `001_schema.sql` → `002_synthetic_seed.sql` → `003_app_user.sh`.
- Source code lives on the host in Git. Containers hold no state except the DB volume.

## 6. Legacy modernization strategy (Planned)

1. **Understand.** Model the legacy domain with synthetic data (this repo).
2. **Discover.** Read-only schema discovery of the *authorized* real source, in a separate approved environment.
3. **Stage and validate.** ETL into PostgreSQL staging with validation and duplicate detection ([ETL design](../integration/legacy-migration-etl.md)).
4. **Load via supported APIs** into Bahmni/OpenMRS, preserving legacy identifiers ([integration design](../integration/bahmni-openmrs.md)).
   Interoperability is proven in three phases before any real use:
   **(1)** a read-only Go adapter tested against a mock OpenMRS service,
   **(2)** the same adapter against a real Bahmni Lite sandbox holding only synthetic data, with results in the Angular UI,
   **(3)** a private cloud deployment defined in Terraform
   ([ADR-0011](decisions/0011-phased-bahmni-interoperability.md)).
   The mock stays as the repeatable test double; the sandbox is for end-to-end testing. No production clinical system is ever contacted from this project.
5. **Reconcile.** Counts, identifiers, rejects. Idempotent retries.
6. **Operate.** The Workbench supports chart retrieval and reconciliation while Bahmni becomes the system of record.

## 7. Future agentic engineering architecture (Planned)

See [../requirements/roadmap.md](../requirements/roadmap.md). In short, governed agents
(requirements, planning, coding, testing, security review, docs, release validation) work in
isolated containerized workspaces against *this* repository. They use the existing automated
checks (`scripts/validate.sh`) as deterministic gates, with human approval checkpoints for
high-impact actions.
