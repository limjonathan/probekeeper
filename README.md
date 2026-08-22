<div align="center">

# probekeeper

**Git-as-config status page**

Your whole status page is YAML in a repo.<br>
Probes run anywhere. Incidents are commits. Deploys are static files.

[![CI](https://github.com/limjonathan/probekeeper/actions/workflows/ci.yml/badge.svg)](https://github.com/limjonathan/probekeeper/actions/workflows/ci.yml)
[![Go](https://img.shields.io/badge/go-1.26-00ADD8?logo=go&logoColor=white)](https://go.dev)
[![Coverage](https://img.shields.io/badge/coverage-82%25-brightgreen)](#)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

</div>

---

## The idea

```
                        ┌──────────────────────────┐
   any cron runner ────►│  status repo  =  truth    │
   (Actions, VPS, k8s)  │                          │
        │               │  status.yaml   ← config  │
        │   commits     │  history/*.jsonl ← data  │
        └──────────────►│  incidents/*.yaml ← ops  │
                        └────────────┬─────────────┘
                                     │ probekeeper build
                                     ▼
                        static site → Pages / Netlify / nginx
```

No database. No server. No dashboard to keep alive.
The repo **is** the status page — every outage, recovery, and config change is an auditable commit.

| Concern | Mechanism |
|---|---|
| Configuration | `status.yaml` — probes, conditions, alert routing |
| Monitoring | Runners anywhere: GitHub Actions cron, VPS cron, k8s CronJob |
| Data | Append-only JSONL committed back to `history/` |
| Incidents | YAML files, auto-opened/resolved by threshold FSM — as commits |
| Alerts | Slack · Discord · generic webhook · external plugins |
| Deploys | Static `site/` → GitHub Pages, Netlify, nginx, S3 |

## Quick start

```sh
go install github.com/limjonathan/probekeeper/cmd/probekeeper@latest

probekeeper init my-status && cd my-status
probekeeper validate          # lint config against registries
probekeeper run --commit      # one probe cycle, results committed
probekeeper build             # generate static site into ./site
probekeeper serve             # preview at http://127.0.0.1:8080
```

Point cron at it and forget:

```
*/5 * * * *  cd ~/my-status && probekeeper run --commit --push
```

Or copy [`examples/github-actions/probe.yml`](examples/github-actions/probe.yml) into your status repo's `.github/workflows/`.

## Config

```yaml
site:
  title: My Status

probes:
  - name: api
    type: http                  # builtin: http, tcp — or your own plugin id
    target: ${API_HEALTH_URL}   # secrets are env refs only, never literals
    interval: 60s
    timeout: 10s
    retries: 2
    conditions:
      - "STATUS == 200"
      - "RESPONSE_TIME < 500"
      - 'JSON_PATH("$.healthy") == true'
    alerts: [slack-ops]
    manages_incidents: true     # this runner owns auto-incidents

alerts:
  - id: slack-ops
    type: slack                 # builtin: slack, discord, webhook
    webhook_env: SLACK_WEBHOOK

incident:
  failure_threshold: 3          # failures before auto-open
  recovery_threshold: 2         # successes before auto-resolve

plugins:
  probes:
    keyword: { path: ./plugins/keyword.sh }
```

Conditions compile at load time via [expr-lang](https://expr-lang.org) over `STATUS`, `RESPONSE_TIME`, `BODY`, `JSON_PATH()`. With no conditions set, any non-2xx/3xx HTTP response fails.

## Incidents as commits

```yaml
# incidents/2026-08-22-api-outage.yaml
title: API returning 503s
status: resolved              # investigating → identified → monitoring → resolved
affected: [api]
started_at: 2026-08-22T10:00:00Z
updates:
  - {at: ..., status: investigating, body: "Automatically opened after 3 consecutive failed checks."}
  - {at: ..., status: resolved, body: "Automatically resolved after 2 consecutive successful checks."}
```

The FSM opens after N consecutive failures and resolves after M consecutive successes — hysteresis keeps flapping from spamming you. Streaks survive restarts because they're reconstructed from committed history. Manage manually anytime:

```sh
probekeeper incident open   db-migration --title "Slow queries"
probekeeper incident update db-migration --status identified --body "Missing index"
probekeeper incident resolve db-migration --body "Index added"
```

Every transition lands as a commit — your incident log has blame.

## Multi-runner safe

Runners only append to their own history paths, so concurrent runners can't conflict by construction. Mark exactly one runner's probes with `manages_incidents: true` to elect the incident leader.

## Extending it

**Contributions are probe types and alert channels.** Two ways:

| Path | Effort |
|---|---|
| External executable — speak JSON on stdin/stdout | No Go required |
| In-tree Go — implement `Probe` / `Sender`, register via `init()` | One PR |

A working probe plugin is five lines of shell:

```sh
#!/bin/sh
read -r SPEC                     # {"target":"...","timeout_ms":5000}
echo '{"ok":true,"vars":{"STATUS":200}}'
```

See [`CONTRIBUTING.md`](CONTRIBUTING.md) for the full protocol and [`examples/plugins/`](examples/plugins/) for runnable scripts.

## What you get

```
site/
├── index.html          zero-JS page: status grid, 90-day uptime bars,
│                       latency percentiles, incident timelines
├── api/status.json     machine-readable state for other tooling
└── badges/*.svg        shields-compatible per-service + overall badges
```

## How it compares

| | probekeeper | Upptime | Gatus | Uptime Kuma |
|---|---|---|---|---|
| Config | YAML in git | YAML in git | YAML file | Web UI |
| Storage | Git commits | Git commits | SQLite/Postgres | SQLite |
| Incidents | Commits | GitHub Issues | DB | DB |
| Runner | Anywhere | GitHub-only | Server required | Server required |
| Plugins | Probe + alert executables | No | No | Notification types |

## Development

```sh
go build ./...
go test ./... -race -covermode=atomic   # coverage floor: 80%, CI-enforced
golangci-lint run
```

Layout guide lives in [`AGENTS.md`](AGENTS.md); construction plan in [`plans/`](plans/).

## License

MIT — see [LICENSE](LICENSE).
