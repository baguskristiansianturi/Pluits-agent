# PLUITS Agent — System Blueprint

## Trust boundary

The owner is the only principal in the first release. The repository must be private before any real credentials, project exports, memory, logs, or user data are stored here. The API is not intended to be internet-public. Put it behind private networking and owner authentication.

## Runtime layers

1. **Control plane** — owner identity, approvals, policy, audit trail.
2. **Orchestrator** — durable tasks, schedules, retries, cancellation, priorities.
3. **Specialists** — research, architecture, coding, QA, security, SEO, content, performance.
4. **Tool adapters** — GitHub, browser, filesystem workspace, deployment provider, model providers.
5. **Knowledge** — project registry, decisions, indexed docs, memory with provenance.
6. **Observability** — task status, logs, health, cost and resource budgets.

## Execution lifecycle

queued → running → (waiting_approval) → completed | failed | cancelled

Every task must have an owner, a declared capability set, a bounded execution budget, and an audit record. Tool output is untrusted. A worker must never infer permission to deploy, delete, publish, spend money, or message third parties.

## Model strategy

Use provider adapters and a router rather than coupling the system to one model. Route simple classification and extraction to small/local models where practical; use stronger hosted models for difficult reasoning or multimodal tasks when approved. Local inference avoids per-token API charges but still consumes compute, electricity, storage, and maintenance. Do not promise frontier-level quality on low-memory hardware.

## Autonomy policy

- Read-only research and diagnostics may run within configured budgets.
- Changes are prepared in isolated branches/workspaces and tested.
- Production deployment, destructive operations, credentials, payments, and external communications require owner approval.
- Keep backups and a rollback path before any production mutation.
- Never store secrets in Git, task payloads, prompts, or model-visible logs.

## Availability

A scheduler/worker can stay online continuously, but the model should be invoked only when a scheduled or event-driven task needs it. A 24/7 process does not imply 24/7 model inference.
