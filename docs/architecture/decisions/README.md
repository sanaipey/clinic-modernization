# Architecture Decision Records

An ADR records one significant decision: its context, what was decided and the consequences. ADRs are never rewritten. A changed decision gets a new ADR that supersedes the old one.

| ADR | Decision |
|---|---|
| [0001](0001-go-backend.md) | Use Go for the backend API |
| [0002](0002-angular-frontend.md) | Use Angular for the frontend |
| [0003](0003-mysql-synthetic-legacy-source.md) | Use MySQL 8.4 LTS as the synthetic legacy source |
| [0004](0004-postgresql-reserved.md) | Reserve PostgreSQL for staging, analytics and vector retrieval |
| [0005](0005-bahmni-system-of-record.md) | Bahmni/OpenMRS is the clinical system of record |
| [0006](0006-integrate-via-supported-apis.md) | Integrate with Bahmni/OpenMRS only through supported APIs |
| [0007](0007-read-only-initial-release.md) | The initial application is read-only |
| [0008](0008-two-network-compose-topology.md) | Two private Docker networks, loopback-only ports |
| [0009](0009-coding-agent-container.md) | Coding-agent container extends the LaunchCode course image |
| [0010](0010-least-privilege-test-account.md) | Integration tests use a least-privilege MySQL account, not root |
| [0011](0011-phased-bahmni-interoperability.md) | Phased Bahmni interoperability: permanent mock plus a real synthetic-only sandbox (Proposed) |
