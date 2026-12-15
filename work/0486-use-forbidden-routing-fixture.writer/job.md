---
agent: writer
mode: tests
files:
  - internal/cli/read_test.go
---

## Why

`TestReadPoolEntryRoutingFields` tests metadata for an invocation that rotates, then succeeds, then encounters a terminal redirect refusal. The old /blocked fixture names a valid cross-site HTTP URL as Location. Read now legitimately follows it; the fixture's unmapped port yields unreachable. The expected redirect_blocked and metadata remain the contract for a genuinely forbidden hop.

## Do

Change only that test's Location to a genuinely forbidden, parseable non-HTTP(S) target. Keep the identical invocation/routing/status/stream requirements; do not loosen any assertion. Measure focused test then task check. No other edits or commits.

## Read

- `internal/cli/read_test.go` routing metadata test and existing non-HTTP fixture idioms.

## Done when

The obsolete fixture alone is corrected and project gate passes.

## Stop if

The original routing assertions require relaxation or unrelated product behavior fails.
