---
agent: reviewer
files: []
---

## Why

Tests-only red-freeze refinement. The settled resolved operational error is `skill <op> failed` heading first, then two ordered status-first destination lines with exact Go-quoted resolved paths and failure/skip reasons; exit 2, no stdout. Success is two shared-then-Claude plain stdout lines, exit 0, no stderr. HOME errors have a single plain diagnostic; malformed syntax remains JSON and help/guide stay unchanged. Escaping covers path and dynamic diagnostic values; raw control characters may not appear (LF only as the line terminator). Review specifically whether the heading check and embedded lstat-path check now enforce those facts without relying on the wrapper field. Quote/backslash/U+2028 are folded into existing Linux fixture names. The runner verified a clean formatter/diff and an offline uncached focused skill run: seven intended reds from legacy JSON; all three help/guide/usage control groups green. Review only; no network or edits.

## Do

Review `52836e1223f311f35a81343034bfaaa766b357d6..f97b7ed858b1455cfacf79406525131a9426a2d0` against the settled rules in this job.

Acceptance (context only): `task check`


## Read

- `/tmp/pi-reviewer-0547-je2waboc/diff.patch` - patch
- `internal/cli/cli_test.go` - source at review head
- `internal/cli/skill.go` - source at review head


## Done when

Defects, material coverage gaps, optional coverage ideas, and any review limitations are logged.
