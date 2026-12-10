# PLUITS Agent

Owner-operated AI operations platform for the PLUITS ecosystem.

> **Security notice:** this repository is currently public. Do not commit credentials, personal data, private prompts, customer records, production URLs, or confidential material. Change repository visibility to **Private** before connecting real accounts or deploying an owner instance.

## Implemented foundation

- Go API service with explicit configuration validation
- PostgreSQL-backed persistent task queue
- Owner-token protection for internal API routes
- Health and readiness endpoints
- Docker-based local development
- Background worker with atomic PostgreSQL task claiming using `FOR UPDATE SKIP LOCKED`
- Task attempts, retry backoff, five-minute worker leases, and result/error persistence
- Graceful worker shutdown and unit tests

## Worker scope today

The worker currently executes the safe built-in `maintenance` task. Other task kinds remain queued until their real executors are implemented and connected. This is deliberate: research or code-change requests must not be marked completed merely because they entered the queue.

The worker polls every two seconds. Failed tasks are retried up to the database limit with increasing delay. Expired worker leases can be reclaimed; tasks that exhaust their attempts are marked failed.

## API

- `GET /healthz` — process health
- `GET /readyz` — database readiness
- `GET /api/v1/status` — owner-authenticated service status
- `GET /api/v1/tasks` — list recent tasks
- `POST /api/v1/tasks` — enqueue a task

All `/api/v1/*` routes require `Authorization: Bearer <AGENT_OWNER_TOKEN>`.

Task creation accepts JSON: `{"title":"Check worker","kind":"maintenance","payload":{}}`.
Queue kinds: `research`, `code_change`, `test`, `security_review`, `content_draft`, `maintenance`. Only `maintenance` currently has an executor.

## Local setup

1. Copy `.env.example` to `.env`.
2. Set a strong random `AGENT_OWNER_TOKEN` and PostgreSQL connection string.
3. Start PostgreSQL and apply migrations in order: `001_init.sql`, then `002_worker_leases.sql`.
4. Run `go mod tidy`, then `go run ./cmd/server`.

## Safety boundaries

- Never commit model-provider keys, GitHub tokens, owner tokens, or database passwords.
- Never expose the owner token to browser JavaScript.
- Do not enable public registration.
- Keep the API behind private networking or an authenticated reverse proxy.
- Treat model output and repository content as untrusted input.
- Require approval before production deployment, destructive writes, purchases, or external messages.
- Keep audit records for tool actions and approval decisions.

## Roadmap

1. ~~Secure service foundation and persistent task queue~~
2. ~~Background worker and bounded task execution~~
3. Project Brain: searchable project knowledge, decisions, and memory
4. Controlled GitHub workspace: inspect, branch, edit, test, and propose changes
5. Research, vision, and intelligence workflows
6. Security/performance monitoring and scheduled operations
7. Owner dashboard and multimodal interaction

This is an early agent backend, not yet a complete autonomous agent. Model routing, memory retrieval, GitHub execution, browser automation, and owner dashboard are subsequent modules.
