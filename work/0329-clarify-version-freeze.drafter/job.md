---
agent: drafter
files:
  - internal/cli/cli_test.go
---

## Why

The 21 argument assertions match their baseline, but two comments wrongly say help wins over a post-word version. The successful combination places both flags at top level. The new one-JSON-line check should not trim away spurious blank lines.

## Do

In TestVersionAfterCommandWordIsAnUnknownFlag, correct those comments and check raw stderr for precisely one newline-terminated JSON line. Remove the redundant `absent` diagnostic field/assertion (identifying `--version` already distinguishes the URL error). No new cases or changes to established outcomes.

## Read

- `internal/cli/cli_test.go` — the one named table and nearby idiom.

## Done when

Same 8 red and 13 green rows on the test-only base; gofmt clean; no commit.

## Stop if

Any baseline outcome changes.
