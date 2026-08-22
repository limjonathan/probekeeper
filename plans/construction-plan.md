# Blueprint: probekeeper — Git-as-Config Status Page

**Objective:** Go CLI where a status repo (`status.yaml` + committed JSONL history + incident YAMLs) is the entire product; runners execute anywhere and commit results back; static site generated for any host.
**Mode:** Greenfield at `~/Projects/system/probekeeper/`.
**Stack:** Go, cobra, gopkg.in/yaml.v3, expr-lang/expr, tidwall/gjson, go:embed templates. No go-git (shell out to `git`).

## Invariants (checked every step)

- `go build ./... && go vet ./... && golangci-lint run && go test ./... -cover` green
- No secrets in YAML literals — `${ENV_VAR}` refs only
- Immutable patterns throughout
- TDD: RED → GREEN → REFACTOR
- Coverage floor 80% repo-wide

## Dependency graph

```
S1 ─► S2 ─► S3 ─► S5 ─► S6 ─► S7
        └─► S4 ─┘│         ├─► S10
                 │         └─► S8
                 └─► S9    S3,S9 ─► S11 ─► S12
```

## Steps

- **S1 Scaffold & docs** — module, cobra skeleton, lint config, CI with coverage floor, AGENTS.md, CHANGELOG.md, this plan persisted.
- **S2 Config package** (strongest model) — typed schema, strict YAML decode, validators (unique IDs, env-ref-only secrets, duration parse), `${ENV}` interpolation resolver. Table-driven tests ≥80%.
- **S3 Probe core + HTTP/TCP builtins** — `Probe{ID(); Check(ctx,Spec)(Vars,error)}`, registry via init(), timeout/retry. httptest-based tests.
- **S4 Conditions engine** (∥ S3) — expr wrapper exposing STATUS/RESPONSE_TIME/BODY/JSON_PATH; compile-at-load.
- **S5 History store** — JSONL append/read, date-partitioned paths, uptime%/percentile aggregation. Golden tests.
- **S6 Run loop** — ticker scheduler honoring interval; run command executes full cycle into temp dir.
- **S7 Git commit-back** — stage history + incidents only; batched commits; push via subprocess; runner-scoped writes; two-runner concurrency test.
- **S8 Incident state machine** (strongest) — thresholds auto-open/update/resolve via commits; timestamp-slugged idempotent opens; manual CLI ops.
- **S9 Alert channels** — slack/discord/webhook; transition-only dedup; secrets env-only; security-reviewer gate.
- **S10 Site generation** — embedded templates: index w/ 90-day bars, service pages w/ SVG sparklines, incident timelines, api/status.json, SVG badges; serve preview; golden-file tests.
- **S11 Plugin protocol** (strongest) — external executable contract stdin JSON spec → stdout JSON result/payload; example shell plugin; CONTRIBUTING.md.
- **S12 Packaging & launch** — goreleaser, distroless Dockerfile, GitHub Actions example, README quickstart, final coverage gate.

## Rollback

Each step lands as its own commit series; revert = `git revert`. No data migrations (greenfield).
