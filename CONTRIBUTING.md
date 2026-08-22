# Contributing to probekeeper

Contributions = **probe types** and **alert channels**. Two paths: in-tree Go, or external executable plugins (no Go toolchain required).

## External plugins (no recompile)

Register in `status.yaml`:

```yaml
plugins:
  probes:
    keyword:
      path: ./plugins/keyword.sh
  alerts:
    pagerduty:
      path: ./plugins/pagerduty.sh
probes:
  - name: docs
    type: keyword          # your plugin id
    target: https://example.com/docs
alerts:
  - id: pd
    type: pagerduty
```

### Probe plugin contract

- Invoked with a JSON spec on **stdin**:
  `{"target":"...","timeout_ms":5000}`
- Responds with JSON on **stdout**:
  `{"ok":true,"vars":{"STATUS":200,"RESPONSE_TIME":42,"BODY":"..."}}`
  or `{"ok":false,"error":"why"}`
- Non-zero exit = transport failure (stderr becomes the error message).
- Numeric vars arrive as JSON numbers; well-known keys are coerced (`STATUS`→int, `RESPONSE_TIME`→ms int64). Unknown numeric keys become int64 when integral.
- A hard timeout kills the process at `timeout_ms`; keep scripts responsive.

Example probe script:

```sh
#!/bin/sh
read -r SPEC
echo '{"ok":true,"vars":{"STATUS":200}}'
```

### Alert channel plugin contract

- Receives JSON on **stdin**: `{"service","title","body","severity"}`.
- Exit 0 = delivered; non-zero = failure (stderr surfaced in logs).
- No webhook URL resolution applies to plugins.

## In-tree Go

1. Fork, create a branch.
2. TDD: write failing tests first (`httptest` receivers for network code).
3. Implement `internal/probe` (`Probe` interface, register via `init()`) or `internal/alert` (`Sender` interface; return `NeedsURL()` true if you need an env-resolved webhook URL).
4. Keep coverage ≥80% repo-wide; CI enforces.
5. Conventional commits (`feat:`, `fix:`, ...).

## Ground rules

- Secrets never appear as literals anywhere in YAML — `${ENV_VAR}` refs only; validators enforce it.
- No comments in code unless necessary for non-obvious invariants.
- Files <400 lines; small focused functions.
