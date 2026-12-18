---
agent: writer
mode: source
files:
  - internal/cli/skill.go
---

## Why

The two human-run skill changes must report plain text, not JSON, while doing exactly the same operations with the same exits and stream routing. Existing outcomes already record the required result for each destination, and existing text reasons cover conflicts and local errors. The tests are frozen and reviewed.

## Do

Source mode only: edit `internal/cli/skill.go`. Reuse `runSkillChange`, its collected destination outcomes and text reporting through `formatSkillResults` (or its simplified equivalent), rather than introducing a parallel reporting path. On success print exactly two status-first lines on stdout, shared then Claude, with Go-style double-quoted exact resolved paths and `claude not found on PATH` for `skipped`; empty stderr, exit 0. On resolved operational failure print a `skill <operation> failed` heading and the same two ordered destination lines on stderr, with `conflict` or `filesystem error` labels and each existing reason, preserving any other success or skip; empty stdout, exit 2. For unresolved HOME print one plain diagnostic naming the operation and existing reason, exit 2 with no stdout. Escape all nonprintable path and diagnostic data including invalid UTF-8 bytes; keep printable Unicode and make literal quote/backslash and escape-like data unambiguous. Avoid double-escaping already-quoted values where practical. All display escaping stays out of actual filesystem paths. Remove obsolete JSON outcome machinery and aggregate reporting. Ownership, wrapper bytes, skip/detection (without invoking Claude), no rollback, help/guide, syntax/dispatch JSON, search/read, and options/alias set remain unchanged. No compatibility mode, colors, TTY branch, dependencies, or network. Leave the frozen tests unchanged.

## Read

- `internal/cli/skill.go` — operation and output boundary.
- `internal/cli/cli_test.go` — frozen public `TestSkill` assertions.

## Done when

Run uncached focused skill tests and `task check` offline; log the results and leave changes uncommitted. The runner owns candidate build, smoke, and independent review/testing.

## Stop if

Required behavior or green tests cannot be achieved within the exact source scope without changing approved file operations or syntax behavior.
