# PLUITS Agent — first continuous worker

## Target runtime

The first free-tier deployment target is Deplexo as a long-running worker. The application code remains in this repository and is built into a small static Go binary. Deplexo is only the compute host; it is not the agent brain or a third-party agent framework.

## Worker configuration

The repository root contains \`deplexo.yaml\` with \`type: worker\` and \`Dockerfile.worker\`. This is a background process: it has no public HTTP port.

The worker:
- starts immediately;
- audits up to 15 URLs from the Bali Trans sitemap;
- converts concrete audit findings into stable, prioritised opportunities;
- writes each cycle and \`latest.json\` to \`/data/manager\`;
- repeats every 30 minutes;
- handles SIGTERM/SIGINT and exits cleanly;
- retains 14 days of cycle reports in its persistent data mount.

The worker is read-only against Bali Trans. It does not edit, commit or deploy website changes. It does not claim traffic, ranking, leads, bookings or revenue.

## Free plan resource budget

The initial target is Deplexo Free (128 MB RAM, 0.25 shared CPU, 250 MB disk, one app). The worker is deliberately capped at 15 pages per cycle and runs sequentially. If memory or CPU limits are exceeded, reduce the page cap or interval; do not bypass platform limits.

## Deployment steps

1. Create a Deplexo account using its free plan; no card is required according to its published plan.
2. Connect the GitHub account and grant access to \`baguskristiansianturi/Pluits-agent\`.
3. Create a new app named \`pluits-agent-manager\` from the repository's \`main\` branch.
4. Select the Worker app type. The committed \`deplexo.yaml\` selects the Dockerfile build.
5. Keep the default persistent data mount at \`/data\`.
6. Deploy, then inspect build logs and runtime logs.
7. Confirm at least two completed cycles and verify \`/data/manager/latest.json\` before calling the worker operational.

## Honest status

Committing this configuration does not deploy or start the worker. A Deplexo account connection and deployment approval are still required. The Free plan is advertised as no-sleep, but it has no uptime SLA; host maintenance, crashes and resource limits can interrupt it. The worker resumes on restart and records completed cycles on its persistent data volume.
