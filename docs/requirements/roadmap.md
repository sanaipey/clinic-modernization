# Roadmap — agentic engineering environment and AI Zero Trust

> **Status: Planned.** These are future portfolio objectives drawn from employer requirements.
> None of this is implemented in the starter, and items are introduced incrementally, each with its own approval.

## 1. Governed multi-agent engineering environment

| Agent | Responsibility | Deterministic gate it must pass |
|---|---|---|
| Requirements analysis | Turn a feature brief into acceptance criteria | Criteria reviewed by a human |
| Planning | File-level plan, risks, test plan | Human approval checkpoint |
| Coding | Implement in an isolated workspace | `gofmt`, `go vet`, build |
| Testing | Write and extend tests, run suites | `scripts/validate.sh --integration` |
| Security review | Threat-model the diff, check for secrets and injection | Secret scan, dependency scan, review rubric |
| Documentation | Update README, ADRs and runbook | Docs-link check |
| Release validation | Holdout evals, compare to baseline | Holdout suite and quality rubric |

Planned capabilities, in rough order:
1. Containerized coding harness: the agent sees only the repo, with no Docker socket, no home directory and restricted egress.
2. Parallel isolated workspaces (git worktrees, one container each).
3. Context engineering: repo maps, ADRs and reusable prompts or skills.
4. Orchestration (LangGraph where it fits) with **human approval checkpoints** for merges, pushes, dependency additions and data access.
5. MCP servers and clients with **tool-level authorization**.
6. Enterprise RAG over approved docs (PostgreSQL + pgvector, document-level ACLs).
7. Evaluation: baseline vs improved runs, holdout tests, quality rubrics, and cost and latency measurement, all stored under `evaluations/` and never overwritten.
8. An audit trail of agent actions.

## 2. AI Zero Trust and cloud security roadmap

Principle: **never trust, always verify**, for humans, models, agents, tools, MCP servers,
APIs, data sources, runtimes, cloud infrastructure and delivery pipelines.

| Control area | Planned controls |
|---|---|
| Identity | OpenID Connect and OAuth for humans, JWT validation in the API, **agent-specific identities**, workload identity federation, short-lived credentials |
| Authorization | Deny-by-default, least privilege, role and attribute policies, tool-level authorization for agents and MCP, RAG document ACLs |
| Network | Segmentation (already started: internal `data_net`), Kubernetes NetworkPolicies, controlled egress allowlists for agents |
| Secrets | Secret manager (for example GCP Secret Manager), no long-lived keys, secret scanning in CI |
| AI-specific | Prompt-injection test suites, AI red teaming, output validation, human approval for high-impact actions |
| Supply chain | Pinned versions (started), dependency and container scanning, SBOMs, signed images |
| Policy as code | Checkov for IaC, OPA or Kyverno admission policies |
| Operations | Threat modeling, security auditing, observability (logs, metrics, traces) |

Infrastructure to explore later: Google Cloud Platform, Terraform, Kubernetes (RBAC and
NetworkPolicies), CI/CD security gates on **both** GitHub Actions and GitLab CI. See §3.

## 3. Cloud infrastructure (Phase 3 of the integration roadmap)

The Bahmni integration runs in three phases
([integration design](../integration/bahmni-openmrs.md#phased-roadmap)):

| Phase | What | Backlog |
|---|---|---|
| 1 | Mock integration: read-only Go adapter against a mock OpenMRS service | [Feature 2](future-features.md#feature-2--bahmni-interoperability-and-migration-reconciliation-mock) |
| 2 | Actual Bahmni: same adapter against a synthetic-only Bahmni Lite sandbox, results in the UI | [Feature 4](future-features.md#feature-4--actual-bahmniopenmrs-sandbox-interoperability) |
| 3 | Cloud: infrastructure-as-code for a private deployment of the synthetic demo | [Feature 5](future-features.md#feature-5--cloud-infrastructure-foundation) |

Phase 3 plan (Google Cloud Platform):

| Area | Approach | Why |
|---|---|---|
| Infrastructure as code | Terraform with remote state and pinned providers. `plan` is reviewed by a human, and `apply` is a human-approved step. | Reproducible, reviewable, destroyable |
| Compute | Start with the simplest managed option that fits. Kubernetes (GKE) only where it earns its complexity, for example running the Bahmni sandbox alongside the Workbench, with RBAC and NetworkPolicies. Decision recorded in an ADR. | Avoid needless complexity |
| Network isolation | Private VPC and subnets, no public database endpoint, restricted egress, authenticated entry point only (no open public access) | Same principle as today's `internal` network, at cloud scale |
| IAM | One service identity per workload, workload identity instead of keys, least-privilege roles, no standing owner access | Short-lived credentials, deny by default |
| Secrets | Secret Manager, injected at runtime, never in state outputs, images or Git | Replaces `.env` |
| Observability | Structured logs, metrics, health checks, uptime and error-rate alerts. No patient data in telemetry. | Operate and troubleshoot safely |
| Supply chain and policy | Digest-pinned and scanned images, Checkov, OPA or Kyverno policies, CI security gates | Block insecure changes before deploy |
| Cost | Estimate before first apply, budget alerts, tested `destroy` | Keep the portfolio project affordable |

**Synthetic data only.** No cloud environment in this project will hold real patient data
or connect to a production clinical system.

## 4. Instructions vs technical enforcement (today)

| Rule | Enforced by |
|---|---|
| API can't modify data | **Database grant** (SELECT only). Tested. |
| MySQL not reachable from outside | **Docker network** (`internal: true`, no published port) |
| Services not on the LAN | **Port binding** to 127.0.0.1 |
| Containers can't escalate | **Runtime settings** (non-root, read-only FS, cap_drop ALL, no-new-privileges) |
| No secrets in Git | `.gitignore` plus a manual pre-commit review (automated secret scanning is planned) |
| Agent stays in the project folder | **Container mounts** in `clinic-agent:0.1.0`: only `/workspace` and `claude-auth`, with no home directory and no Docker socket ([runbook](../runbooks/agent-container.md)). Egress is still open. |
| No real patient data | **Policy and instructions only.** Not technically enforceable in code today. |
