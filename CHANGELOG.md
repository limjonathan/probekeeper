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
