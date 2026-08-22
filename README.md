# probekeeper

**Git-as-config status page.** Your whole status page is YAML in a repo; probes run anywhere; incidents are commits; deploys are static files.

```
status repo
├── status.yaml            ← everything configured here
├── history/<svc>/*.jsonl  ← probe results committed back (audit trail)
├── incidents/*.yaml       ← incident lifecycle = successive commits
└── site/                  ← generated static site (deploy anywhere)
```

## Quick start

```sh
go install github.com/saitama/probekeeper/cmd/probekeeper@latest

probekeeper init my-status && cd my-status
probekeeper validate          # lint config against registries
probekeeper run --commit      # probe once, write history, commit
probekeeper build             # generate static site into ./site
probekeeper serve             # preview at http://127.0.0.1:8080
```

## How it works

| Concern | Mechanism |
|---|---|
| Config | `status.yaml` — probes, conditions, alert routing |
| Monitoring | Runners anywhere: GitHub Actions cron, VPS cron, k8s CronJob |
| Data | Append-only JSONL committed back to `history/` |
| Incidents | YAML files; auto-opened/resolved by threshold FSM as commits |
| Alerts | Slack / Discord / generic webhook / external plugins |
| Deploys | Static `site/` → GitHub Pages, Netlify, nginx, S3 |

Incidents open after N consecutive failures (`failure_threshold`) and resolve after M consecutive successes (`recovery_threshold`) — with hysteresis so flapping doesn't spam you. Failure streaks survive runner restarts: they're reconstructed from committed history.

## Example config

```yaml
site:
  title: My Status
probes:
  - name: api
    type: http
    target: ${API_HEALTH_URL}
    interval: 60s
    conditions:
      - "STATUS == 200"
      - "RESPONSE_TIME < 500"
    alerts: [slack-ops]
    manages_incidents: true   # this runner opens/closes incidents
alerts:
  - id: slack-ops
    type: slack
    webhook_env: SLACK_WEBHOOK   # env var name — never a literal secret
incident:
  failure_threshold: 3
  recovery_threshold: 2
```

Condition variables per check: `STATUS`, `RESPONSE_TIME`, `BODY`, `JSON_PATH("$.field")`. Any [expr-lang](https://github.com/expr-lang/expr) boolean expression works.

## Multi-runner safety

Runners only ever append to their own history files and commit disjoint paths, so concurrent runners can't conflict. Set `manages_incidents: true` on exactly one runner's probes to make it the incident leader.

## Extending

Contributions are **probe types** and **alert channels**:

- In Go: implement `internal/probe.Probe` or `internal/alert.Sender`, register via `init()`.
- Without Go: drop an executable that speaks JSON on stdin/stdout — see [`CONTRIBUTING.md`](CONTRIBUTING.md) for the protocol and [`examples/plugins/`](examples/plugins/) for working shell scripts.

## CI setup

Copy [`examples/github-actions/probe.yml`](examples/github-actions/probe.yml) into your status repo's `.github/workflows/`, add a `GH_PAT` secret (repo scope) plus any alert webhook secrets, and cron does the rest every 5 minutes. Sub-minute intervals: run `probekeeper run` from your own scheduler instead.

## Comparison

| | probekeeper | Upptime | Gatus | Uptime Kuma |
|---|---|---|---|---|
| Config | YAML in git | YAML in git | YAML file | Web UI |
| Storage | Git commits | Git commits | SQLite/Postgres | SQLite |
| Incidents | Commits | GitHub Issues | In-memory/DB | DB |
| Runner | Anywhere | GitHub-only | Server required | Server required |
| Plugins | Probe+alert executables | No | No | Notification types |

## License

MIT.
