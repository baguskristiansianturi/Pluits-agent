# PLUITS Agent — local runtime

This repository contains the source for a self-owned agent. The first runnable component is a deterministic, read-only Bali Trans sitemap auditor. It does not call an AI API, hosted database, or paid service.

## Run one audit

```sh
go run ./cmd/local-agent -once
```

## Keep auditing while this process remains alive

```sh
go run ./cmd/local-agent -interval 30m -max-pages 100
```

Reports are written to `data/audits/` as timestamped JSON files. Stop with Ctrl+C or the process signal.

Environment overrides:
- `PLUITS_AUDIT_INTERVAL` (Go duration, e.g. `30m`)
- `PLUITS_AUDIT_MAX_PAGES` (positive integer)

The crawler is bounded to the sitemap's host, limits response sizes, uses request timeouts, and performs read-only GET requests. This first component checks HTTP response, title, meta description, and H1 count. It is not yet an AI writer, a Google rank tracker, or a deployed 24/7 service.

## Important runtime limitation

A process only keeps running while its host device is powered on and connected. GitHub source hosting does not execute this program continuously. Do not claim the agent is running until this command is started on an always-on device and its reports are observed.
