# PLUITS Agent — Free-First, Self-Owned Architecture

## Non-negotiable rule

PLUITS Agent must be built from source code we own. Do not introduce paid hosting, paid model APIs, paid databases, paid search APIs, or mandatory third-party agent frameworks. Do not ask the owner to add a credit card. Any optional paid integration is out of scope unless separately approved.

## What "build it ourselves" means

The core agent is our Go application, not a wrapper around a commercial agent platform. It owns:
- task queue, task state, retries, leases, and audit history;
- deterministic planning and prioritisation;
- website crawling and local technical checks;
- article inventory, source records, freshness checks, and content-quality rules;
- change proposals, test gates, deployment verification, and rollback records;
- a provider-neutral interface for optional local inference.

The first implementation must work without an LLM. Deterministic tools can inspect HTML, metadata, links, sitemap/robots files, page status, and repository content. The agent must label unknowns as unknown; it must never invent Google rankings, traffic, competitor facts, prices, or citations.

## Free execution strategy

1. Development and source control: GitHub Free.
2. Static website publishing: GitHub Pages only for permitted static-site use. Do not treat Pages as a general-purpose commercial transaction backend.
3. Verification: event-triggered GitHub Actions on pushes/manual runs. No cron schedule is used as a substitute for a continuous agent.
4. Persistent agent runtime: first target is an owner-controlled computer or server that is already available and can stay on. No paid cloud worker is provisioned.
5. Local AI: optional local inference through an open model runtime such as Ollama, only on hardware with enough memory/compute. No API key is required for local inference, but compute is not magically free.
6. State: begin with a local SQLite store for single-node operation. Keep repository interfaces so PostgreSQL can be added later without vendor lock-in. Do not require a hosted database.

## Operating loop

The long-running process should repeatedly:
1. recover expired task leases and load the next plan;
2. inspect the configured Bali Trans sitemap and public pages;
3. check HTTP status, canonical/title/description/H1, internal links, image alt text, robots directives, and mobile/performance signals available without a paid service;
4. inventory articles and flag thin, stale, duplicate, unsupported, or missing information;
5. collect competitor/public-web observations only from accessible pages and preserve URL + retrieval time;
6. create prioritised recommendations with evidence and confidence;
7. prepare isolated changes, run tests, and inspect diffs;
8. publish only low-risk, evidence-backed frontend/editorial changes under the existing authorization policy;
9. verify the live result and record outcome;
10. wait briefly and repeat, rotating through the site rather than repeatedly hammering it.

## Google search and ranking truth

A crawler can inspect public search result pages only where access is permitted and stable; it cannot claim authoritative ranking or Search Console performance data without an authorised data source. Never bypass access controls, CAPTCHAs, rate limits, or robots restrictions. Until an authorised source is connected, report keyword opportunities and observed search snippets as observations—not verified rank, impressions, or clicks.

## Safety gates

- Never publish fabricated travel facts or unsourced claims.
- Never alter prices, booking terms, legal/business claims, payment, customer data, or credentials autonomously.
- Never make broad CSS changes to solve isolated layout issues.
- Run tests and inspect changed files before deployment.
- Keep a recoverable commit history; deploy direct to main only for isolated, low-risk changes already authorised by the owner.
- Stop on uncertainty, failed tests, destructive operations, or missing evidence.
- Respect crawl rate limits and avoid excessive requests.

## Current honest status

The repository has a Go HTTP API and a PostgreSQL-backed task worker foundation, but its processor currently supports only a maintenance task. This document is an architecture direction, not proof of an autonomous 24/7 system. The Render paid-worker blueprint has been removed from the repository. No always-on runtime is claimed until a real, free, owner-controlled execution host is available and verified.

## Immediate implementation sequence

1. Remove cloud-provider-specific deployment assumptions.
2. Add SQLite-backed local task storage and migrations.
3. Implement deterministic sitemap/site auditing in Go.
4. Implement a planner that turns findings into deduplicated, prioritised tasks.
5. Add safe repository change proposals and local test execution.
6. Add local-model adapter as optional capability, not a dependency.
7. Add an operator dashboard showing last cycle, pages checked, findings, proposed changes, tests, and deployment status.
8. Verify the complete loop on Bali Trans before enabling unattended publishing.
