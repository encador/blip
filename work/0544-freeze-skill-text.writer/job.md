---
agent: writer
mode: tests
files:
  - internal/cli/cli_test.go
---

## Why

Task 4 changes only the output of operational `skill install` and `skill remove`: human-readable text, with existing streams/exits, order, partial results, ownership and Claude detection preserved. On the baseline the real built CLI produced both destination outcomes in JSON even for the mixed failure and the skipped case; a regular file at `blip` is the deterministic filesystem-error fixture, a regular file at `.agents` yields a filesystem diagnostic containing a raw path value, and missing/empty/relative HOME all fail without touching paths. Both escape-containing paths were produced by actual filesystem operations. Help/guide and unknown-flag behavior were green on the baseline.

## Do

Tests mode only: adapt the existing package-boundary skill lifecycle, skip, missing-home and conflict/IO assertions in `internal/cli/cli_test.go`; retain all existing filesystem/ownership/mtime/sentinel checks. Require on clean exit two newline-terminated plain stdout lines, each associated with exact path, status and skip reason as applicable, in shared-then-Claude order, and empty stderr. Failure exits 2 with empty stdout and an operation diagnostic plus two ordered destination lines when paths resolve. Distinguish `conflict` and `filesystem error` per destination, include the existing failure reasons and other real outcome/skip, including the mixed cases; unresolved home has one readable reason line. Retain existing JSON syntax/dispatch errors and help/guide controls. Add a representative absolute HOME containing newline and ESC: check rendered path escapes and no injected lines/terminal controls while operations use the actual path; also pin escaping a dynamic filesystem diagnostic (a regular file at `.agents` yields `not a directory` and an embedded path) and invalid relative HOME if useful. The reporting convention will be status-first lines, Go-style double-quoted paths (printable Unicode kept, newline `\n`, ESC `\x1b`), and `skill <operation> failed` as the diagnostic. Pin contract facts, not incidental punctuation; test helpers must remain simple. Do not expand the scope or change implementation. Use disposable HOME/PATH and no network for new cases.

## Read

- `internal/cli/cli_test.go` — existing public CLI cases and fixture idioms.
- `internal/cli/skill.go` — baseline outcomes and reasons only.

## Done when

Run an uncached focused skill test invocation and report red cases for text-vs-JSON, and green syntax/help/guide controls. Check formatting. The runner will verify the red freeze against `task check` too. Leave the patch uncommitted and log results and test coverage.

## Stop if

A needed fixture cannot be exercised at the existing CLI boundary or the path allowlist prevents a necessary edit.
