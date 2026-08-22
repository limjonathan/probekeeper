# AGENTS.md — probekeeper

Git-as-config status page. A status repo (YAML + committed JSONL history + incident YAML files) is the entire product; probe runners execute anywhere and commit results back; a static site is generated for any host.

## Layout

```
cmd/probekeeper/       main entry
internal/cli/          cobra commands (init, validate, run, build, serve, incident)
internal/config/       status.yaml schema, validation, ${ENV} interpolation
internal/probe/        Probe interface, registry, builtin http/tcp
internal/cond/         condition expressions via expr-lang/expr
internal/history/      JSONL append/read, date partitioning, aggregation
internal/incident/     incident type + lifecycle state machine
internal/alert/        alert channel registry: slack, discord, webhook
internal/runner/       probe cycle orchestration
internal/sitegen/      go:embed templates -> static site, badges, api.json
internal/gitutil/      stage/commit/push via git subprocess
internal/repo/         status-repo root discovery (status.yaml walk-up)
pkg/plugin/            external executable plugin contract (stdin/stdout JSON)
examples/github-actions/  copy-paste runner workflow
examples/plugins/      example shell probe + alert plugins
plans/                 construction plan (blueprint)
```

## Commands

- Build: `go build ./...`
- Test: `go test ./... -race -coverprofile=coverage.out`
- Lint: `golangci-lint run`
- Run CLI locally: `go run ./cmd/probekeeper <cmd>`

## Conventions

- TDD mandatory: write failing test first, then implement.
- Coverage floor: 80% repo-wide (CI enforces).
- No comments in code unless the user asks.
- Immutable patterns; no mutation of shared structs — return new values.
- Files < 400 lines; extract when growing.
- Secrets NEVER appear as literals in YAML; only `${ENV_VAR}` references. `validate` rejects literal-looking tokens/webhooks.
- Errors are wrapped with context (`fmt.Errorf("loading config: %w", err)`).

## Domain notes

- Repo layout of a USER's status repo:
  - `status.yaml` — all config
  - `incidents/<date>-<slug>.yaml` — incident files; lifecycle = commits
  - `history/<service>/YYYY/MM/DD.jsonl` — append-only probe results
  - `site/` — generated output (deployed anywhere)
- Multi-runner safety: runners only write their own history paths; incident management restricted to `manages_incidents: true` probes/runners; incident slugs embed start timestamp for idempotent opens.

## Session-start workflow (every session)

1. Staleness check: `git log -1 --format=%ct` vs `repomix-output.xml` / `graphify-out/` mtimes.
2. Regenerate if stale or missing:
   ```bash
   npx repomix . --output repomix-output.xml
   graphify update . --no-cluster
   ```
3. Use those artifacts instead of file-by-file reads for deep work.

Both artifacts are gitignored — never commit them.
