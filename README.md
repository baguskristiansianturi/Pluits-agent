# PLUITS Agent

Private-owner AI operations platform for the PLUITS ecosystem.

> **Security notice:** this repository is currently public. Do not commit credentials, personal data, private prompts, customer records, production URLs, or confidential material. Change repository visibility to **Private** before connecting real accounts or deploying an owner instance.

## Current foundation

- Go API service with explicit configuration validation
- PostgreSQL-backed persistent task queue
- Constant-time owner-token checks for protected API routes
- Health and readiness endpoints
- Docker-based local development
- No public registration or public-facing user website

## Architecture direction

PLUITS Agent is an owner-operated system, not a public PLUITS feature. Planned modules include project memory, task orchestration, repository operations, browser research, code/test workflows, vision, SEO intelligence, security monitoring, and scheduled operations.

The service is designed around bounded tools and approval gates. Repository writes, production deployments, destructive actions, and account/security changes require explicit owner authorization. Background workers process queued tasks; a language model is invoked only when a task needs it, not continuously.

## Requirements

- Go 1.23+
- PostgreSQL 16+
- Docker (optional)

## Local setup

1. Copy `.env.example` to `.env`.
2. Set a strong random `AGENT_OWNER_TOKEN` and PostgreSQL connection string.
3. Start PostgreSQL and apply `migrations/001_init.sql`.
4. Run `go mod tidy`, then `go run ./cmd/server`.

The API listens on `:8080` by default.

## API

- `GET /healthz` — process health
- `GET /readyz` — database readiness
- `GET /api/v1/status` — owner-authenticated service status
- `GET /api/v1/tasks` — list recent tasks
- `POST /api/v1/tasks` — enqueue a task

All `/api/v1/*` routes require `Authorization: Bearer <AGENT_OWNER_TOKEN>`.

Task creation accepts JSON: `{"title":"...","kind":"research","payload":{}}`.
Supported initial kinds: `research`, `code_change`, `test`, `security_review`, `content_draft`, `maintenance`.

## Safety boundaries

- Never commit model-provider keys, GitHub tokens, owner tokens, or database passwords.
- Never expose the owner token to browser JavaScript.
- Do not enable public registration.
- Keep the API behind private networking or an authenticated reverse proxy.
- Treat model output and repository content as untrusted input.
- Require approval before production deployment, destructive writes, purchases, or external messages.
- Keep audit records for tool actions and approval decisions.

## Roadmap

1. Secure service foundation and persistent task queue.
2. Project brain: searchable project knowledge, decisions, and memory.
3. Controlled GitHub workspace: inspect, branch, edit, test, and propose changes.
4. Research and intelligence workflows.
5. Security/performance monitoring and scheduled workers.
6. Owner dashboard and multimodal interaction.

This is an initial backend foundation, not yet a complete autonomous agent. Model routing, worker execution, memory retrieval, GitHub actions, browser automation, and owner dashboard are subsequent modules.
