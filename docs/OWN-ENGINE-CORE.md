# PLUITS Agent — Own Engine Core

This is the implementation contract for the self-built manager engine.

## Core principle

PLUITS Agent is a Go application owned by this repository. It must not depend on a third-party agent framework. Its first decision layer is deterministic and works without model tokens or paid inference. Optional local inference may be added later behind an internal interface, but it must never be required for core operations.

## Engine layers

1. **Observation** — bounded, read-only collection from Bali Trans pages, sitemaps, public competitor pages and explicitly connected first-party data.
2. **Evidence ledger** — every observation retains its source URL, capture time, exact finding and content hash. Unknowns remain unknown.
3. **Decision engine** — deterministic rules score reliability, accessibility, content structure, SEO hygiene, freshness and commercial opportunities. Scores are prioritisation heuristics, never invented business metrics.
4. **Work planner** — turns findings into deduplicated tasks with acceptance criteria, confidence and required approval level.
5. **Execution engine** — runs bounded Go tools, tests and isolated repository edits. External side effects are denied unless explicitly authorised.
6. **Memory and audit** — records decisions, completed work, failed attempts, evidence and rollback references in owner-controlled storage.
7. **Supervisor** — recovers leases, enforces rate limits, schedules rotations, monitors health and resumes after process restarts.

## First implemented decision layer

The internal/manager Plan function converts the existing Go sitemap audit report into a stable ordered list of management opportunities. It preserves the observed evidence, uses deterministic IDs for deduplication and prioritises page availability before metadata and heading improvements.

This planner does not claim keyword rankings, traffic, conversions, revenue or competitor sales. Those require authoritative connected data or direct observable evidence.

## 24/7 operating truth

The program can supervise itself while its host process is running. A Git repository is source storage, not a computer that runs a Go process continuously. A genuine always-on deployment requires an always-powered host. The engine is being built independently of that hosting decision so the same binary can run on an owner-controlled machine later.
