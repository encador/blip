---
agent: writer
mode: tests
files:
  - internal/cli/cli_test.go
---

## Why

Test-freeze review found the dynamic lstat-path assertion can be satisfied by the separately displayed wrapper path (it contains the skill-directory path as a substring), and the resolved error heading was not required first despite the settled format. Tighten these assertions before source changes; retain measured fixtures, contract, and filesystem checks.

## Do

Tests-only. Simplify the failure-line helper to require the `skill <op> failed` heading first followed by two ordered destination lines. Test the escaped diagnostic value only in the reason portion (e.g. after `cannot inspect skill directory`), excluding the wrapper field. Strengthen the plain-output guard to reject nonprintables other than the LF delimiter, with quote/backslash and a representative C1 or Unicode line separator included in an existing escaped-home fixture on Linux; do not add new harnesses/case groups. Preserve existing assertions and the red-vs-green split. No source change, network, or writes to real HOME/PATH.

## Read

- `internal/cli/cli_test.go` — freeze and current helpers.
- `internal/cli/skill.go` — baseline existing failure reasons.

## Done when

Focused uncached skill tests still show only the intended text-vs-JSON reds and the help/guide/usage greens; formatting is clean; log observations and leave uncommitted.

## Stop if

An agreed fixture cannot be produced through the existing CLI boundary or the exact tests scope is insufficient.
