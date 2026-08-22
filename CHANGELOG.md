# Changelog

## 2026-08-22

- feat: project scaffold (S1) — Go module `github.com/saitama/probekeeper`, cobra CLI skeleton with init/validate/run/build/serve/incident commands, .golangci.yml, CI workflow with 80% coverage floor, AGENTS.md, construction plan persisted to plans/

## 2026-08-22 (S3-S9)

- feat: probe registry w/ self-registering http+tcp builtins (S3)
- feat: conditions engine via expr-lang/expr (S4)
- feat: history JSONL store w/ day partitioning + summaries (S5)
- feat: runner cycle orchestrating probes->conditions->history->incidents->alerts (S6)
- feat: gitutil commit-back incl. offline push test (S7)
- fix: incident FSM streaks now persist across CLI invocations by seeding from committed history

## 2026-08-22 (S10-S12)

- feat: site generation (S10) — embedded zero-JS templates (status grid, 90-day bars, incident timelines), shields-compatible SVG badges, api/status.json; build/serve/init commands
- feat: plugin protocol (S11) — external probe/alert executables over stdin/stdout JSON; NeedsURL capability on senders; config plugins section w/ path validation; example shell plugins; CONTRIBUTING.md
- feat: packaging (S12) — goreleaser config (linux/darwin/windows amd64+arm64), distroless Dockerfile, GitHub Actions runner workflow template, README with quickstart + comparison table
- fix: alert transition detection raced incident creation (captured pre-cycle down-state)
- fix: gjson JSONPath requires $-prefix stripping; expr numeric coercion for plugin vars (STATUS int, RESPONSE_TIME int64)
- chore: coverage floor raised to 82.2% total (CI enforces >=80%)

## 2026-08-22

- docs: beautified README — hero section with badges, architecture diagram, incident-as-commit showcase, comparison table
- chore: renamed Go module github.com/saitama/probekeeper -> github.com/limjonathan/probekeeper to match GitHub owner; added MIT LICENSE

## 2026-08-22 (lint hardening)

- fix: resolve all golangci-lint v2.13.1 findings — gosec file/dir permission tightening (0750/0600), errcheck coverage, unused symbols removed, http.Server with ReadHeaderTimeout, intentional subprocess nolints documented
- ci: pin golangci-lint v2.13.1 and install from source in CI so the linter matches the Go 1.26 toolchain

## 2026-08-22

- ci: fix lint findings surfaced by golangci-lint v2.13.1 (unused symbols, gosec file/dir permissions, G114 server timeouts, errcheck, staticcheck empty branches); tightened data-file perms to 0600/0750

## 2026-08-22 (publish)

- docs: beautified README (badges, architecture diagram, incident-as-commit showcase); added MIT LICENSE
- chore: renamed module to github.com/limjonathan/probekeeper; published to github.com/limjonathan/probekeeper
- fix: .gitignore bare "probekeeper" pattern silently excluded cmd/probekeeper from the repo — root-anchored it and committed the main package
- fix: CLI e2e test now resolves module root via runtime.Caller walk-up instead of ambient cwd
- ci: golangci-lint v2.13.1 pinned, installed from source to match Go 1.26 toolchain; zero lint findings
